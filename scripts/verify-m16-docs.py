#!/usr/bin/env python3
"""T-027: deterministic file/ID/link/fence/technical-example review, no network.
Mermaid labels are translated; rendering/semantic review remain manual.
"""
import argparse,json,pathlib,re,sys

def inspect(root):
    root=pathlib.Path(root);it=root/'docs/it';en=root/'docs/en'
    left={p.relative_to(it).as_posix() for p in it.rglob('*.md')};right={p.relative_to(en).as_posix() for p in en.rglob('*.md')}
    errors=[];notes=[];links=0;blocks=0;diagrams=0
    if not left or left!=right:errors.append({'kind':'language-files','only_it':sorted(left-right),'only_en':sorted(right-left)})
    ids=lambda s:set(re.findall(r'\b(?:FR|NFR|AC|T|D|ADR|INV|MNS)-\d+\b',s))
    def fenced(s):return re.findall(r'```([^\n]*)\n(.*?)```',s,re.S)
    for name in sorted(left&right):
        a=(it/name).read_text();b=(en/name).read_text()
        if ids(a)!=ids(b):errors.append({'kind':'identifier-parity','file':name,'difference':sorted(ids(a)^ids(b))})
        aa=fenced(a);bb=fenced(b)
        if len(aa)!=len(bb):errors.append({'kind':'fence-count','file':name});continue
        for i,((la,ba),(lb,bb)) in enumerate(zip(aa,bb)):
            if la!=lb:errors.append({'kind':'block-language','file':name,'block':i});continue
            if la.strip()=='mermaid':
                diagrams+=1
                arrows=lambda s:sorted(re.findall(r'-->|---|==>|-.->|<-->|<--',s))
                if arrows(ba)!=arrows(bb):errors.append({'kind':'diagram-edge-structure','file':name,'block':i})
                continue
            blocks+=1
            if ba!=bb:
                # Explicit inherited equivalents, never generalized to new code.
                normalize=lambda s:s.replace('/percorso/','/path/').replace('ID_DALLA_DIAGNOSI','ID_FROM_DIAGNOSIS')
                if name=='milestone-m13-operational-closure.md' and normalize(ba)==normalize(bb):notes.append({'file':name,'block':i,'reason':'translated illustrative path/session placeholders only; source unchanged'})
                else:errors.append({'kind':'technical-block','file':name,'block':i})
    for p in sorted((root/'docs').rglob('*.md'))+[root/'README.md']:
        if not p.exists():continue
        s=p.read_text()
        if s.count('```')%2:errors.append({'kind':'unclosed-fence','file':str(p.relative_to(root))})
        for url in re.findall(r'\]\(([^\s)]+)(?:\s+"[^"]*")?\)',s):
            if re.match(r'^[a-zA-Z][a-zA-Z0-9+.-]*:',url)or url.startswith('#'):continue
            path=url.split('#')[0];links+=1
            if not (p.parent/path).exists():errors.append({'kind':'relative-link','file':str(p.relative_to(root)),'target':url})
    return {'version':1,'test':'T-027','language_pairs':len(left&right),'relative_links':links,'non_mermaid_block_pairs':blocks,'diagram_pairs_structural_only':diagrams,'historical_placeholder_equivalences':notes,'errors':errors,'result':'PASS' if not errors else 'FAIL','limits':'Source/identifier/link/technical-example/edge checks; no external translation certification or Mermaid rendering. Narrative semantics reviewed separately.'}

if __name__=='__main__':
    ap=argparse.ArgumentParser();ap.add_argument('--root',default=str(pathlib.Path(__file__).resolve().parents[1]));ap.add_argument('--output');a=ap.parse_args();r=inspect(a.root);raw=json.dumps(r,indent=2)
    if a.output:pathlib.Path(a.output).write_text(raw+'\n')
    print(raw);sys.exit(0 if r['result']=='PASS' else 1)
