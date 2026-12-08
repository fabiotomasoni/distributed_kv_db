#!/usr/bin/env python3
"""T-032 local delivery/dependency inventory; private host paths omitted."""
import argparse,hashlib,json,os,pathlib,subprocess,sys,sysconfig
ROOT=pathlib.Path(__file__).resolve().parents[1]
ENV=dict(os.environ,GOPROXY='off',GOSUMDB='off',GOTOOLCHAIN='local',GOCACHE='/tmp/quorumkv-go-cache',GOMODCACHE='/tmp/quorumkv-inventory-modcache',GOMAXPROCS='2')
def run(args):return subprocess.check_output(args,cwd=ROOT,env=ENV,text=True,timeout=30).strip()
def build(output):
    modules=[] # decode the standard go-list JSON stream without dependencies
    decoder=json.JSONDecoder();raw=run(['go','list','-m','-json','all']);pos=0
    while pos<len(raw):
        value,end=decoder.raw_decode(raw,pos);modules.append(value);pos=end
        while pos<len(raw) and raw[pos].isspace():pos+=1
    # Go exposes host-specific module paths: publish checkout-relative metadata.
    for module in modules:
        for key in ('Dir','GoMod'):
            if key in module:
                value=pathlib.Path(module[key])
                try:module[key]=value.relative_to(ROOT).as_posix() or '.'
                except ValueError:module[key]='<MODULE_CACHE>'
    external=[m for m in modules if not m.get('Main')]
    if external:raise RuntimeError('new dependencies need review; no automatic approval')
    files=set(run(['git','ls-files']).splitlines()+run(['git','ls-files','--others','--exclude-standard']).splitlines())
    relative=output.resolve().relative_to(ROOT).as_posix();files.add(relative)
    entries=[]
    for name in sorted(files):
        p=ROOT/name
        if name==relative:entries.append({'path':name,'sha256':None,'bytes':None,'note':'inventory self-entry excluded from self-referential digest'});continue
        if not p.is_file():raise RuntimeError('missing inventory item '+name)
        raw=p.read_bytes();entries.append({'path':name,'bytes':len(raw),'sha256':hashlib.sha256(raw).hexdigest()})
    goroot=pathlib.Path(run(['go','env','GOROOT']));licensepath=next((p for p in (goroot/'LICENSE',goroot.parent/'LICENSE') if p.is_file()),None)
    if licensepath is None:raise RuntimeError('local Go license not located; review required')
    pylicense=[p for p in [pathlib.Path(sys.base_prefix)/'LICENSE',pathlib.Path(sys.base_prefix)/'LICENSE.txt',pathlib.Path(sysconfig.get_path('stdlib'))/'LICENSE.txt'] if p.exists()]
    project_license=ROOT/'LICENSE'
    apache=project_license.is_file() and 'Apache License' in project_license.read_text() and 'Version 2.0, January 2004' in project_license.read_text()
    return {'version':1,'test':'T-032','git':run(['git','rev-parse','HEAD']),'dirty':bool(run(['git','status','--porcelain'])),'module':modules,'external_go_modules':external,'go_version':run(['go','version']),
      'runtime':['Go executable','Go standard library','owned APFS filesystem','loopback networking'],'delivery_tools':['already installed Go toolchain/race detector','Python standard library','Git for provenance only','macOS shell/ps/time/sandbox-exec'],
      'project_license':{'state':'Apache-2.0' if apache else 'REVIEW REQUIRED','evidence':'LICENSE' if apache else 'license not recognized; owner review required','public_distribution':'not performed'},
      'toolchain_license':{'go':'BSD 3-Clause; bundled notices remain with locally installed toolchain','local_file':'<GO_TOOLCHAIN>/LICENSE','sha256':hashlib.sha256(licensepath.read_bytes()).hexdigest(),'python':'PSF license; standard-library/tool-only usage','python_license_files':['<PYTHON_TOOLCHAIN>/'+p.name for p in pylicense]},
      'cost':{'additional_euros':0,'paid_accounts_required':False,'cloud_required':False,'containers_required':False,'network_after_tool_bootstrap':'not required; Go proxy/sumdb/toolchain downloads disabled; actual demo nodes deny external network'},
      'file_count':len(entries),'files':entries,'result':'PASS','limits':'Inventory and local delivery, not publication approval, license selection or a vulnerability certification; toolchain binaries/licenses are not redistributed.'}
if __name__=='__main__':
    ap=argparse.ArgumentParser();ap.add_argument('--output',default='docs/measurements/m16-delivery-inventory-v1.json');a=ap.parse_args();p=ROOT/a.output;r=build(p);p.write_text(json.dumps(r,indent=2)+'\n');print(json.dumps({k:r[k] for k in ('test','git','file_count','external_go_modules','project_license','cost','result')},indent=2))
