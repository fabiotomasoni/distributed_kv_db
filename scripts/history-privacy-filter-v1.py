#!/usr/bin/env python3
"""REV-015: deterministic history privacy transform, exact original blobs only.
Used only with git-filter-repo in a backed-up isolated clone; not a runtime tool.
"""
import re
AUTHORIZED_BLOBS = {'be5a4efde0de29d5262d5510b1ecdbec44050727': 'internal/raft/live_switch_test.go', 'acd02cc302a891001ca28392c72a7e6759ffe57f': 'docs/en/milestone-m14-final-acceptance.md', 'b5d7e9d82f3c7ec9b655440fa0c122f620792edb': 'docs/it/milestone-m14-final-acceptance.md', '92a6c7d81567b3e79fb13a995b3a78e0b0eb6670': 'docs/measurements/final-project-organization-v1.json', '885c6caadded6ddbd5756a6483d13d7659ef71d2': 'docs/measurements/m15-baseline-v1.json', '1729f63180de04987f0d0ac8703d892ebd263ffa': 'docs/measurements/m16-delivery-inventory-v1.json', 'eb789ab86e3fd7daad73c7f9947d37ae76d36c22': 'docs/measurements/m16-demo-v1.json'}
FINDER_PATHS = ('.DS_Store', 'docs/.DS_Store', 'docs/it/.DS_Store', 'internal/.DS_Store')

def transform(original_id, data):
    key = original_id.decode('ascii') if isinstance(original_id, bytes) else original_id
    path = AUTHORIZED_BLOBS.get(key)
    if path is None:
        return data
    home = b'/' + b'Users/'
    if path == 'internal/raft/live_switch_test.go':
        matches = re.findall(b'"' + home + rb'[^"\n]+"', data)
        assert len(matches) == 3 and len(set(matches)) == 1
        return data.replace(matches[0], b'"/workspace/quorumkv"')
    def home_replace(match):
        return b'<PROJECT_ROOT>/go.mod' if match.group().endswith(b'/go.mod') else b'<PROJECT_ROOT>'
    data = re.sub(home + rb'[^\s"`<>\\)]+', home_replace, data)
    def temp_replace(match):
        name = match.group().rsplit(b'/', 1)[-1]
        return b'<TEMP_DIR>/' + name if name in (b'n1', b'n2', b'n3', b'trace.json', b'checkout') else b'<TEMP_DIR>'
    data = re.sub(rb'/(?:private/)?var/folders/[^\s"`<>\\)]+', temp_replace, data)
    return re.sub(rb'/opt/homebrew/(?:Cellar|opt)/[^\s"`<>\\)]+', b'<TOOLCHAIN_ROOT>', data)
