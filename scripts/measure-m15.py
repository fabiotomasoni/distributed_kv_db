#!/usr/bin/env python3
"""Bounded Darwin managed baseline. Standard library only, no automatic retries.
Preload is a separate <=1000-KV-operation preparation. Each trial restarts the
same supported managed cluster, then admits <=720 KV attempts in 12 seconds.
The offered load is deliberately capped at 60/s: never infer saturation.
"""
import argparse, base64, concurrent.futures, http.client, json, math, os
import pathlib, platform, signal, socket, subprocess, tempfile, threading, time

VALUE = base64.b64encode(b'A' * 128).decode()
ROOT = pathlib.Path(__file__).resolve().parents[1]

def command(args, **kw):
    return subprocess.check_output(args, text=True, timeout=kw.pop('timeout', 10), **kw).strip()

def disk(home):
    out = {'logical': 0, 'allocated': 0, 'wal': 0, 'snapshot': 0, 'nodes': {}}
    for node in sorted(home.glob('n?')):
        row = dict(logical=0, allocated=0, wal=0, snapshot=0)
        for p in node.rglob('*'):
            if p.is_file():
                st = p.stat(); row['logical'] += st.st_size; row['allocated'] += st.st_blocks * 512
                if p.name in ('wal', 'snapshot'): row[p.name] += st.st_size
        out['nodes'][node.name] = row
        for key in ('logical', 'allocated', 'wal', 'snapshot'): out[key] += row[key]
    return out

def cpu_seconds(v):
    parts = v.replace('-', ':').split(':')
    value = 0.0
    for p in parts: value = value * 60 + float(p)
    return value

class Cluster:
    def __init__(self, binary, work):
        self.binary, self.work, self.home = binary, work, work / 'cluster'
        self.procs, self.configs, self.restart = {}, [], []
        held = [socket.socket() for _ in range(6)]
        for s in held: s.bind(('127.0.0.1', 0))
        members = [{'id': f'n{i+1}', 'client': f'127.0.0.1:{held[2*i].getsockname()[1]}',
                    'peer': f'127.0.0.1:{held[2*i+1].getsockname()[1]}'} for i in range(3)]
        template = json.loads((ROOT / 'examples/m11/n1.json').read_text())
        for i, member in enumerate(members):
            c = dict(template, members=members, node_id=member['id'], client_addr=member['client'],
                     peer_addr=member['peer'], data_dir=str(self.home / member['id']))
            p = work / f'n{i+1}.json'; p.write_text(json.dumps(c)); p.chmod(0o600); self.configs.append(c)
        for s in held: s.close()
        self.auth = json.loads(self.admin('init', '-configs', ','.join(str(work / f'n{i+1}.json') for i in range(3))))['authorization']
    def admin(self, op, *args):
        return command([self.binary, 'managed', op, '-home', str(self.home), *args])
    def start(self, i):
        start = time.monotonic()
        log = open(self.work / f'node{i}.log', 'ab', buffering=0)
        p = subprocess.Popen(['/usr/bin/sandbox-exec', '-f', str(ROOT/'examples/m14/offline.sb'), self.binary, 'managed', 'node', '-home', str(self.home), '-node', f'n{i+1}', '-authorization', self.auth],
                             stdout=log, stderr=log, env=dict(os.environ, GOMAXPROCS='2', GOMEMLIMIT='192MiB'))
        log.close(); self.procs[i] = p
        deadline = start + 5
        while time.monotonic() < deadline:
            if p.poll() is not None: raise RuntimeError(f'node {i} exited {p.returncode}')
            try:
                self.read(i, '/v1/status'); self.restart.append({'node': i, 'pid': p.pid, 'startup_replay_seconds': time.monotonic()-start}); return
            except (OSError, ValueError, http.client.HTTPException): time.sleep(.025)
        raise RuntimeError('startup deadline')
    def stop(self, i):
        p = self.procs.pop(i, None)
        if p:
            p.send_signal(signal.SIGTERM)
            try: rc = p.wait(timeout=5)
            except subprocess.TimeoutExpired:
                p.kill(); p.wait(); raise RuntimeError('controlled shutdown exceeded 5s')
            if rc: raise RuntimeError(f'node exit {rc}')
    def stop_all(self):
        for i in list(self.procs): self.stop(i)
    def read(self, i, path):
        c = http.client.HTTPConnection(self.configs[i]['client_addr'], timeout=2)
        try: c.request('GET', path); r=c.getresponse(); return json.loads(r.read())
        finally: c.close()
    def leader(self, exclude=None):
        deadline = time.monotonic() + 3
        while time.monotonic() < deadline:
            for i in list(self.procs):
                if i == exclude: continue
                s=self.read(i, '/v1/status')
                if s['role']=='leader' and int(s['commit_index'])>0 and s['commit_index']==s['last_applied']: return i
            time.sleep(.025)
        raise RuntimeError('leader resumption exceeded conditional local 3s')
    def sample(self):
        pids=[p.pid for p in self.procs.values()]
        rows=command(['/bin/ps','-o','pid=,rss=,%cpu=,time=','-p',','.join(map(str,pids))]).splitlines()
        resource=[]
        for line in rows:
            pid,rss,cpu,seconds=line.split(); resource.append({'pid':int(pid),'rss_bytes':int(rss)*1024,'ps_lifetime_cpu_percent':float(cpu),'cpu_seconds':cpu_seconds(seconds)})
        d=disk(self.home)
        if len(resource)!=len(pids) or sum(r['rss_bytes'] for r in resource)>=1000000000 or any(v['logical']>32*1024**2 for v in d['nodes'].values()): raise RuntimeError('resource stop bound reached')
        return {'at':time.monotonic(),'processes':resource,'disk':d,'metrics':[self.read(i,'/v1/metrics') for i in self.procs]}

def request(conn, kind, body):
    raw=json.dumps(body).encode(); headers={'Content-Type':'application/json'}
    if kind!='get': headers['X-QuorumKV-Application-Version']='2'
    conn.request('POST','/v1/kv/'+kind,raw,headers); r=conn.getresponse(); data=json.loads(r.read())
    if data.get('outcome')!='completed' or data.get('code')!='OK' or r.status!=200: raise RuntimeError(f'non-success {r.status} {data}')
    if kind=='get' and data.get('value_b64')!=VALUE: raise RuntimeError('confirmed value differs')
    return data

def trial(cluster, concurrency, mix, number):
    for i in range(3): cluster.start(i)
    leader=cluster.leader(); idle_before=cluster.sample(); time.sleep(1); idle_after=cluster.sample(); before=idle_after; samples=[]; measurements=[]
    start=time.monotonic()+.15
    def worker(client):
        conn=http.client.HTTPConnection(cluster.configs[leader]['client_addr'],timeout=3)
        seq=0; local=[]
        try:
            for ordinal in range(client,720,concurrency):
                scheduled=start+ordinal//concurrency*concurrency/60
                delay=scheduled-time.monotonic()
                if delay>0: time.sleep(delay)
                if time.monotonic()>=start+12: break
                kind='get' if mix=='get' or mix=='mixed' and ordinal%5!=0 else 'put'
                body={'key':f'k{(ordinal*37+14)%1000:04d}'}
                if kind=='put':
                    seq+=1; body.update(value_b64=VALUE,client_id=f'{number*8+client+2:032x}',sequence=seq)
                begin=time.monotonic(); result=request(conn,kind,body); end=time.monotonic()
                local.append([round(begin-start,6),round((end-begin)*1e6),kind,result['outcome'],result['code'],result['index']])
            return local
        finally: conn.close()
    with concurrent.futures.ThreadPoolExecutor(max_workers=concurrency) as pool:
        tasks=[pool.submit(worker,i) for i in range(concurrency)]
        while not all(t.done() for t in tasks):
            samples.append(cluster.sample()); time.sleep(1)
        for t in tasks: measurements.extend(t.result())
    end=time.monotonic(); after=cluster.sample()
    if end-start>15: raise RuntimeError('15s trial budget exceeded')
    timed=[r for r in measurements if 2<=r[0]+r[1]/1e6<12]
    latency=sorted(r[1] for r in timed)
    cpu=sum(r['cpu_seconds'] for r in after['processes'])-sum(r['cpu_seconds'] for r in before['processes'])
    result={'id':f'T025-{mix}-c{concurrency}','concurrency':concurrency,'mix':mix,'warmup_seconds':2,'measurement_seconds':10,
            'elapsed_seconds':end-start,'attempt_cap':720,'offered_per_second':60,'attempts':len(measurements),'n':len(timed),'errors':0,'unknown':0,
            'completed_per_second':len(timed)/10,'mean_us':sum(latency)/len(latency),'p95_us':latency[math.ceil(.95*len(latency))-1],
            'p99_us':latency[math.ceil(.99*len(latency))-1],'cpu_seconds_including_warmup_and_sampling':cpu,
            'cpu_one_core_percent_including_warmup':100*cpu/(after['at']-before['at']),
            'rss_sampled_peak_bytes':max(sum(r['rss_bytes'] for r in s['processes']) for s in samples+[before,after]),
            'idle_before':idle_before,'idle_after':idle_after,'before':before,'samples':samples,'after':after,'raw':sorted(measurements)}
    cluster.stop_all(); return result

def main():
    ap=argparse.ArgumentParser();ap.add_argument('--binary',required=True);ap.add_argument('--output',required=True);args=ap.parse_args()
    if platform.system()!='Darwin' or platform.machine()!='arm64': raise RuntimeError('requires darwin/arm64')
    work=pathlib.Path(tempfile.mkdtemp(prefix='quorumkv-m15-')).resolve()
    output=pathlib.Path(args.output)
    if output.exists(): raise RuntimeError('output already exists')
    environment={'git':command(['git','rev-parse','HEAD'],cwd=ROOT),'dirty':bool(command(['git','status','--porcelain'],cwd=ROOT)),
                 'go':command(['go','version']),'macos':command(['sw_vers']), 'architecture':platform.machine(),'hardware_declared':'MacBook Pro M5 / 32GB',
                 'power':command(['pmset','-g','batt']),'thermal':command(['pmset','-g','therm']),'swap_before':command(['sysctl','vm.swapusage']),
                 'seed':14,'diagnostic_observer':False,'GOMAXPROCS_per_node':2,'GOMEMLIMIT':'192MiB','dataset_keys':1000,'value_bytes':128,
                 'persistent_profile':'managed v2 sessions; product compaction defaults; warm OS cache; no cache flush','work_directory':str(work)}
    # Prove process-local external-network denial; never alter host settings.
    probe="import socket\ntry:\n socket.create_connection(('192.0.2.1',9),.1)\nexcept PermissionError:\n print('DENIED')\n"
    denied=command(['/usr/bin/sandbox-exec','-f',str(ROOT/'examples/m14/offline.sb'),os.sys.executable,'-c',probe])
    if denied!='DENIED': raise RuntimeError('external network denial not proven')
    environment['external_network_denied']=True
    cluster=None; result={'version':1,'environment':environment,'trials':[],'status':'INCOMPLETE'}
    try:
        cluster=Cluster(str(pathlib.Path(args.binary).resolve()),work)
        result['configurations']=cluster.configs
        for i in range(3): cluster.start(i)
        leader=cluster.leader();c=http.client.HTTPConnection(cluster.configs[leader]['client_addr'],timeout=3)
        start=time.monotonic()
        for i in range(1000):
            if time.monotonic()-start>30: raise RuntimeError('preload budget exceeded')
            request(c,'put',{'key':f'k{i:04d}','value_b64':VALUE,'client_id':f'{1:032x}','sequence':i+1})
        c.close();result['preload']={'requests':1000,'seconds':time.monotonic()-start,'disk':disk(cluster.home)}
        cluster.stop_all()
        for concurrency in (1,4,8):
            for mix in ('get','put','mixed'):
                row=trial(cluster,concurrency,mix,len(result['trials'])+1);result['trials'].append(row)
                print(json.dumps({k:row[k] for k in ('id','n','completed_per_second','mean_us','p95_us','p99_us','rss_sampled_peak_bytes')}),flush=True)
                if command(['sysctl','vm.swapusage'])!=environment['swap_before']: raise RuntimeError('swap changed; stop before escalating workload')
        result['restart']=cluster.restart;result['disk_final']=disk(cluster.home);result['status']='PASS'
    finally:
        if cluster: cluster.stop_all()
        result['environment']['swap_after']=command(['sysctl','vm.swapusage'])
        with open(output,'x') as f: json.dump(result,f,separators=(',',':'))
        output.chmod(0o600)
        print('M15_RESULT',output,'status',result['status'],flush=True)
    if result['status']!='PASS': raise RuntimeError('incomplete measurement')
if __name__=='__main__': main()
