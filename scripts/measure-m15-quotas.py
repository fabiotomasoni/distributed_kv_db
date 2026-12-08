#!/usr/bin/env python3
"""Measure existing deterministic quota cases; no real disk filling."""
import argparse,json,os,pathlib,re,subprocess,tempfile,time
root=pathlib.Path(__file__).resolve().parents[1]
ap=argparse.ArgumentParser();ap.add_argument('--output',required=True);a=ap.parse_args()
if pathlib.Path(a.output).exists():raise RuntimeError('output already exists')
env=dict(os.environ,GOCACHE='/tmp/quorumkv-go-cache',GOMAXPROCS='2',GOPROXY='off',GOSUMDB='off')
cases=[('statemachine','TestT009(KeyQuota|LogicalByteQuota)$','RESOURCE_LIMIT: exact 10000-key and 4MiB logical bounds'),
 ('applier','TestT008QueueFullAndBlockingBackpressure$','ErrFull: bounded real worker queue'),
 ('wal','Test(DirectoryQuotaAndInspectionFailure|CompactionAdmissionQuotaAndUnknownInventoryRefuseWithoutRepair)$','ErrLimit: simulated directory/control-reserve admission, unchanged files')]
rows=[]
with tempfile.TemporaryDirectory(prefix='quorumkv-m15-quota-') as td:
 for package,pattern,expected in cases:
  binary=str(pathlib.Path(td)/package)
  subprocess.run(['go','test','-c','-o',binary,'./internal/'+package],cwd=root,env=env,check=True,timeout=30,capture_output=True)
  start=time.monotonic();p=subprocess.run(['/usr/bin/time','-lp',binary,'-test.v','-test.run','^'+pattern,'-test.timeout=10s'],cwd=root/'internal'/package,env=env,text=True,capture_output=True,timeout=15)
  if p.returncode:raise RuntimeError(p.stdout+p.stderr)
  def metric(name):
   m=re.search(r'^\s*([0-9.]+)\s+'+re.escape(name)+r'\s*$',p.stderr,re.M)
   if m:return float(m[1])
   m=re.search(r'^'+re.escape(name)+r'\s+([0-9.]+)\s*$',p.stderr,re.M)
   return float(m[1]) if m else None
  assert '--- PASS:' in p.stdout and metric('maximum resident set size') is not None
  rows.append({'test':'T026-'+package,'scope':'one compiled native component test process, build excluded; no node attribution','pattern':pattern,'expected_errors_asserted_by_original_tests':expected,'wall_seconds':time.monotonic()-start,'rss_lifetime_peak_bytes':int(metric('maximum resident set size')),'user_seconds':metric('user'),'system_seconds':metric('sys'),'time_raw':p.stderr,'tests_raw':p.stdout,'status':'PASS'})
with open(a.output,'x') as f:json.dump({'version':1,'git':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'cases':rows,'status':'PASS'},f,indent=2)
os.chmod(a.output,0o600)
print(json.dumps(rows,indent=2))
