#!/usr/bin/env python3
"""Local offline M16 rehearsal; real managed processes and explicit test profiles.
No paid APIs, no product fault endpoint, no changes to persistent policy.
"""
import argparse, concurrent.futures, hashlib, http.client, http.server, importlib.util
import json, os, pathlib, shutil, socket, subprocess, sys, tempfile, threading, time
sys.dont_write_bytecode=True
ROOT=pathlib.Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location('m15',ROOT/'scripts/measure-m15.py')
m15=importlib.util.module_from_spec(spec);spec.loader.exec_module(m15)
ENV=dict(os.environ,GOCACHE='/tmp/quorumkv-go-cache',GOMAXPROCS='2',GOPROXY='off',GOSUMDB='off',GOTOOLCHAIN='local')
PROFILE=ROOT/'examples/m14/offline.sb'

def native(cluster, result, inspect):
    sequence=0;history=[]
    def call(i,kind,body,address=None,timeout=2):
        start=time.monotonic();c=http.client.HTTPConnection(address or cluster.configs[i]['client_addr'],timeout=timeout)
        try:
            h={'Content-Type':'application/json'}
            if kind!='get':h['X-QuorumKV-Application-Version']='2'
            c.request('POST','/v1/kv/'+kind,json.dumps(body),h);response=c.getresponse();data=json.loads(response.read());code=response.status
            history.append({'node':i,'operation':kind,'command':body,'response':data,'http_status':code,'invoke_monotonic':start,'return_monotonic':time.monotonic(),'latency_seconds':time.monotonic()-start})
            return data
        except (OSError,http.client.HTTPException) as e:
            row={'outcome':'unknown','transport_error':type(e).__name__};history.append({'node':i,'operation':kind,'command':body,'response':row,'invoke_monotonic':start,'return_monotonic':time.monotonic(),'latency_seconds':time.monotonic()-start});return row
        finally:c.close()
    def completed(r):
        if r.get('outcome')!='completed' or not r.get('index'):raise RuntimeError('missing confirmed outcome: '+str(r))
        return r
    def statuses():return [cluster.read(i,'/v1/status') for i in sorted(cluster.procs)]
    def aligned():
        end=time.monotonic()+3
        while time.monotonic()<end:
            rows=statuses()
            if len({s['last_applied'] for s in rows})==1 and all(s['commit_index']==s['last_applied'] for s in rows):return rows
            time.sleep(.025)
        raise RuntimeError('catch-up deadline')
    def stage(id,work):
        before=len(history);start=time.monotonic();detail=work();elapsed=time.monotonic()-start
        if elapsed>30 or len(history)-before>100:raise RuntimeError('demo experiment bound')
        row={'id':id,'profile':'three native managed v2 processes, product defaults, external network denied','seconds':elapsed,'history':history[before:],'status':statuses(),'resources':cluster.sample(),'detail':detail,'result':'PASS'}
        result['experiments'].append(row);print(id,'PASS',round(elapsed,3),'s',flush=True)
    leader=[None]
    def d1():
        for i in range(3):cluster.start(i)
        leader[0]=cluster.leader();return {'leader':leader[0],'configurations':cluster.configs,'incarnations':cluster.restart.copy()}
    stage('D-01',d1)
    def d2():
        completed(call(leader[0],'put',{'key':'config/theme','value_b64':'QQ==','client_id':'a'*32,'sequence':1}))
        r=completed(call(leader[0],'get',{'key':'config/theme'}));assert r['value_b64']=='QQ=='
        rejected=call((leader[0]+1)%3,'get',{'key':'config/theme'});assert rejected['outcome']=='not_admitted'
        rows=aligned();cluster.stop_all();proof=inspect()
        for i in range(3):cluster.start(i)
        leader[0]=cluster.leader()
        return {'aligned_before_stop':rows,'expected_value_b64':'QQ==','offline_canonical_state_and_session_proof':proof}
    stage('D-02',d2)
    def d3():
        follower=(leader[0]+1)%3;pid=cluster.procs[follower].pid;cluster.stop(follower)
        completed(call(leader[0],'put',{'key':'config/theme','value_b64':'Qg==','client_id':'a'*32,'sequence':2}))
        begin=time.monotonic();cluster.start(follower);rows=aligned();read=completed(call(leader[0],'get',{'key':'config/theme'}));assert read['value_b64']=='Qg==';aligned();return {'stopped_pid':pid,'follower':follower,'catchup_seconds':time.monotonic()-begin,'aligned':rows}
    stage('D-03',d3)
    held={};ready=threading.Event();release=threading.Event()
    class LostReply(http.server.BaseHTTPRequestHandler):
        def log_message(self,*a):pass
        def do_POST(self):
            body=self.rfile.read(int(self.headers['Content-Length']));c=http.client.HTTPConnection(cluster.configs[leader[0]]['client_addr'],timeout=2)
            try:
                c.request('POST',self.path,body,{'Content-Type':'application/json','X-QuorumKV-Application-Version':'2'});r=c.getresponse();held['backend_response']=json.loads(r.read());ready.set();release.wait(2)
            finally:c.close();self.close_connection=True
    proxy=http.server.ThreadingHTTPServer(('127.0.0.1',0),LostReply)
    thread=threading.Thread(target=proxy.serve_forever,daemon=True);thread.start()
    pending_body={'key':'config/theme','value_b64':'Qw==','client_id':'a'*32,'sequence':3}
    try:
        def d4():
            with concurrent.futures.ThreadPoolExecutor(max_workers=1) as pool:
                f=pool.submit(call,leader[0],'put',pending_body,f'127.0.0.1:{proxy.server_port}',.4)
                if not ready.wait(2):raise RuntimeError('lost-response gate not reached')
                assert held['backend_response']['outcome']=='completed'
                old=leader[0];pid=cluster.procs[old].pid;held['loss_monotonic']=time.monotonic();cluster.stop(old)
                r=f.result(timeout=2);assert r['outcome']=='unknown' and r['transport_error']=='TimeoutError'
            post=call(old,'get',{'key':'config/theme'});assert post['outcome']=='unknown'
            held.update(old_node=old,old_pid=pid)
            return {'old_node':old,'old_pid':pid,'backend_receipt_not_client_ack':held['backend_response'],'pending_timeout':r,'post_stop_transport':post,'fault':'test-only client proxy retains an actual completed backend reply across leader stop; no fabricated KV response'}
        stage('D-04',d4)
    finally:release.set();proxy.shutdown();proxy.server_close();thread.join(timeout=2)
    def d5():
        begin=time.monotonic();leader[0]=cluster.leader(exclude=held['old_node']);r=completed(call(leader[0],'put',pending_body));assert r['index']==held['backend_response']['index']
        elapsed=time.monotonic()-held['loss_monotonic'];assert elapsed<=3
        cluster.start(held['old_node']);return {'successor':leader[0],'resumption_seconds':elapsed,'original_retry_index':r['index'],'aligned':aligned()}
    stage('D-05',d5)
    def d7():
        completed(call(leader[0],'put',{'key':'stock/pen','value_b64':'MTI=','client_id':'a'*32,'sequence':4}))
        bodies=[{'key':'stock/pen','expected':{'exists':True,'value_b64':'MTI='},'new_value_b64':v,'client_id':id*32,'sequence':1} for id,v in [('b','MTE='),('c','MTA=')]]
        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rs=list(pool.map(lambda b:completed(call(leader[0],'cas',b)),bodies))
        assert sorted(r['code'] for r in rs)==['COMPARE_FAILED','OK']
        win=next(i for i,r in enumerate(rs) if r['code']=='OK');again=completed(call(leader[0],'cas',bodies[win]));assert again['index']==rs[win]['index'] and again['applied'] is True
        current=completed(call(leader[0],'get',{'key':'stock/pen'}));assert current['value_b64']==bodies[win]['new_value_b64']
        return {'exactly_one_applied':True,'original_retry_index':again['index'],'aligned':aligned()}
    stage('D-07',d7)
    cluster.stop_all();result['native_shutdown_verified']=True
    result['native_offline_diagnosis']=json.loads(cluster.admin('diagnose'))

def main():
    ap=argparse.ArgumentParser();ap.add_argument('--output',required=True);a=ap.parse_args();os.umask(0o077)
    out=pathlib.Path(a.output).resolve();out.mkdir(mode=0o700)
    work=out/'managed';work.mkdir(mode=0o700)
    result={'version':1,'git':m15.command(['git','rev-parse','HEAD'],cwd=ROOT),'seed':7,'toolchain':m15.command(['go','version']),'macos':m15.command(['sw_vers']),'experiments':[],'result':'INCOMPLETE'}
    cluster=None;start=time.monotonic()
    try:
        with tempfile.TemporaryDirectory(prefix='quorumkv-m16-build-') as build:
            build=pathlib.Path(build)
            for name,args in [('quorumkv',['go','build','-p=1','-o',str(build/'quorumkv'),'./cmd/quorumkv']),('quorumkv-check',['go','build','-p=1','-o',str(build/'quorumkv-check'),'./cmd/quorumkv-check']),('node.test',['go','test','-c','-p=1','-o',str(build/'node.test'),'./internal/node']),('safetycheck.test',['go','test','-c','-p=1','-o',str(build/'safetycheck.test'),'./internal/safetycheck'])]:
                subprocess.run(args,cwd=ROOT,env=ENV,check=True,capture_output=True,timeout=45)
            probe="import socket\ntry:\n socket.create_connection(('192.0.2.1',9),.1)\nexcept PermissionError:\n print('DENIED')\n"
            assert m15.command(['/usr/bin/sandbox-exec','-f',str(PROFILE),sys.executable,'-c',probe])=='DENIED'
            result['external_network_denial_verified']=True
            cluster=m15.Cluster(str(build/'quorumkv'),work)
            def inspect():
                p=subprocess.run(['/usr/bin/sandbox-exec','-f',str(PROFILE),str(build/'node.test'),'-test.run','^TestM16InspectNativePresentation$','-test.v','-test.timeout=10s'],cwd=ROOT/'internal/node',env=dict(ENV,QUORUMKV_M16_HOME=str(cluster.home),QUORUMKV_M16_AUTH=cluster.auth,QUORUMKV_M16_OUT=str(out)),capture_output=True,text=True,timeout=15)
                (out/'D-02-inspection.log').write_text(p.stdout+p.stderr)
                if p.returncode:raise RuntimeError('replica inspection failed '+p.stdout[-1500:])
                return json.loads((out/'replicas.json').read_text())
            native(cluster,result,inspect)
            for name,package,test in [('D-06','node','TestM16PartitionPresentation'),('D-08','node','TestM16SnapshotPresentation'),('D-09','safetycheck','TestM16HistoryPresentation')]:
                begin=time.monotonic();p=subprocess.run(['/usr/bin/time','-lp','/usr/bin/sandbox-exec','-f',str(PROFILE),str(build/(package+'.test')),'-test.run','^'+test+'$','-test.v','-test.count=1','-test.timeout=30s'],cwd=ROOT/'internal'/package,env=dict(ENV,QUORUMKV_M16_OUT=str(out)),capture_output=True,text=True,timeout=35)
                (out/(name+'.log')).write_text(p.stdout+p.stderr)
                if p.returncode:raise RuntimeError(name+' failed: '+p.stdout[-2000:]+p.stderr[-1000:])
                row={'id':name,'profile':{'D-06':'real socket/WAL/API fault adapter; three services in one native test process','D-08':'three owned native snapshot-recovery processes; actual crash/restart','D-09':'deterministic real-core M12 model and independent history checker'}[name],'test':test,'seconds':time.monotonic()-begin,'resource_observation':p.stderr,'result':'PASS'}
                evidence=out/{'D-06':'partition.json','D-08':'snapshot.json','D-09':'history.json'}[name]
                payload=json.loads(evidence.read_text());assert payload['experiment']==name and payload['status']=='PASS'
                row['evidence_sha256']=hashlib.sha256(evidence.read_bytes()).hexdigest()
                if name=='D-09':assert payload['legal']['Status']=='PASS' and payload['impossible']['Status']=='FAIL' and payload['incomplete']['Status']=='INCONCLUSIVE'
                result['experiments'].append(row);print(name,'PASS',round(row['seconds'],3),'s',flush=True)
            check=subprocess.run([str(build/'quorumkv-check'),'-replay',str(out/'history-manifest.json'),'-detailed'],cwd=ROOT,env=ENV,capture_output=True,text=True,timeout=10)
            report=json.loads(check.stdout)
            if check.returncode!=3 or report['Status']!='INCONCLUSIVE' or report['History']['Status']!='PASS':raise RuntimeError('full model replay/scoped history evidence failed')
            (out/'history-core-replay.json').write_text(check.stdout)
            result['history_core_replay']={'exit_code':check.returncode,'overall':report['Status'],'history':report['History']['Status'],'reason':'compacted prefix unexercised; independent history/core subchecks retain their own status'}
            # Current managed snapshot/ack checker remains a complementary proof;
            # not a replacement for the visible native D-01..D-09 experiments.
            p=subprocess.run(['/usr/bin/sandbox-exec','-f',str(PROFILE),str(build/'node.test'),'-test.run','^TestM14ManagedFinalClosure$','-test.v','-test.count=1','-test.timeout=30s'],cwd=ROOT/'internal/node',env=ENV,capture_output=True,text=True,timeout=35)
            (out/'managed-checker.log').write_text(p.stdout+p.stderr)
            if p.returncode:raise RuntimeError('managed checker failed')
            result['managed_checker']='PASS';result['result']='PASS'
    finally:
        if cluster:cluster.stop_all()
        result['wall_seconds_including_build']=time.monotonic()-start
        if result['wall_seconds_including_build']>600:result['result']='INCOMPLETE'
        size=sum(p.stat().st_size for p in out.rglob('*') if p.is_file())
        if size>10*1024**2:result['result']='INCOMPLETE'
        result['retained_bytes_before_manifest']=size
        (out/'demo.json').write_text(json.dumps(result,indent=2));(out/'demo.json').chmod(0o600)
        print('M16_DEMO',out,result['result'],flush=True)
    if result['result']!='PASS':raise RuntimeError('incomplete demo')
if __name__=='__main__':main()
