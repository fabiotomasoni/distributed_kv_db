#!/usr/bin/env python3
"""Independently recompute the bounded M15 statistics from saved raw samples."""
import json, math, sys
r=json.load(open(sys.argv[1]))
assert r['version']==1 and r['status']=='PASS'
assert r['environment']['external_network_denied'] is True
assert r['environment']['dataset_keys']==1000 and r['environment']['value_bytes']==128
assert r['preload']['requests']==1000
assert {(t['concurrency'],t['mix']) for t in r['trials']}=={(c,m) for c in (1,4,8) for m in ('get','put','mixed')}
for t in r['trials']:
 raw=t['raw']; assert 0<len(raw)<=720 and t['attempts']==len(raw)
 assert all(v[1]>=0 and v[3:5]==['completed','OK'] and int(v[5])>0 for v in raw)
 selected=[v for v in raw if 2<=v[0]+v[1]/1e6<12]
 values=sorted(v[1] for v in selected);n=len(values)
 assert t['n']==n and t['completed_per_second']==n/10
 assert t['mean_us']==sum(values)/n
 assert t['p95_us']==values[math.ceil(.95*n)-1] and t['p99_us']==values[math.ceil(.99*n)-1]
 assert t['errors']==t['unknown']==0 and t['elapsed_seconds']<=15
 assert t['rss_sampled_peak_bytes']<1000000000
 for s in t['samples']+[t['before'],t['after']]:
  assert len(s['processes'])==3 and all(d['logical']<=32*1024**2 for d in s['disk']['nodes'].values())
  assert s['disk']['logical']<=96*1024**2
 print(t['id'],'n',n,'ops/s',t['completed_per_second'],'mean/p95/p99_us',round(t['mean_us'],2),t['p95_us'],t['p99_us'])
print('PASS: nine actual managed windows, raw statistics and declared resource guards; no throughput/latency SLO inferred')
