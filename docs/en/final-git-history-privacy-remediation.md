# QuorumKV — Git history privacy remediation

[Index](README.md) · [Italiano](../it/final-git-history-privacy-remediation.md)

**REV-015 — QUORUMKV — PROJECT COMPLETED, FINAL RELEASE VERIFIED.**

M01–M16 complete within approved scope. Following REV-013/REV-014 sections preserve historical BLOCKED results and preceding mandates; subsequent operational mandate authorized tools, commits and selective update of the same remote.

## Verified operational result

git-filter-repo **v2.47.0**, source `https://github.com/newren/git-filter-repo`, commit `6f79afc8c90c592a3052e6cc53c2ca8907515bca`, SHA-256 `67447413e273fc76809289111748870b6f6072f08b17efe94863a92d810b7d94`; isolated installation, no Go dependency added.

Rewrote and compared **53 commits**, preserving every parent, message, author, date and file mode. Seven authorized original blobs: removed six actual home references, 17 machine-temp paths and two unnecessary toolchain paths (**25 occurrences in original blobs**); three home references were negative-test constants replaced by `/workspace/quorumkv` without logic/assertion changes. Four Finder paths and all five historical versions removed. Final tree equals expected tree; no production code, codec, fixture, measurement or policy change.

Reproducible filter: [history-privacy-filter-v1.py](../../scripts/history-privacy-filter-v1.py), original-SHA whitelist; byte-verified against all seven actually applied payloads. Unauthorized files returned unchanged; no global substitution. Run only in private clone with git-filter-repo, --no-fetch, --prune-empty never, --prune-degenerate never, --replace-refs delete-no-add, --preserve-commit-hashes, four explicit --path arguments and --invert-paths. Fresh-clone guard honored through --no-local clone; no --force to bypass local guard. Full verified old→new map retained in private backup, digest in [final evidence](../measurements/final-history-verification-v1.json).

| Gate | Result | Duration |
|---|---|---|
| Go suite | PASS | 94.012s |
| Race runtime/Raft/snapshot/checker | PASS | 86.078s |
| Demo M16 D-01–D-09 | PASS | 15.180s |
| vet | PASS | 1.009s |
| build | PASS | 0.539s |
| gofmt | PASS | 0.059s |
| fixtures | PASS | 0.027s |
| m15_statistics | PASS | 0.024s |
| documentation | PASS | 0.093s |
| modules | PASS | 0.007s |

Complete suite without arbitrary exclusions, race with actual snapshot cases, M14 checker and real demo; no new benchmark. Unexercised model PREFIX remains INCONCLUSIVE with separate History PASS; historical namespace race90s remains TIMEOUT. No residual process. Apache 2.0 license byte-identical; fixtures and all original experimental values preserved. Exact commands, timings and results in evidence JSON.

Public GitHub repository, sole main branch, zero tags/PRs/forks and only owner collaborator; branch unprotected, no protection disabled. API and ls-remote checks before/after update. Push limited to refs/heads/main with --force-with-lease on exact old SHA; no other ref modified. Verified remote SHA before closing documentation commit: `1cc5d1a5cd2aea00af4723bcaf09fc1981902b48`. Subsequent documentation commit descends from same clean history, verified through fresh remote checkout before delivery.

No confirmed private path or Finder in checked published refs. Old clones, external forks and platform caches/internal objects are not claimed deleted: force-push is not universal erasure. No broad purge API used; historical-object observation recorded in evidence. Original backup and preceding checkout copy remain private, never republished.

Additional cost **€0**. No new milestone, feature, migration, retention or runtime GC. No production or physical certification.

**Observed platform limitation:** GitHub API still returns a legacy blob when requested by SHA. It is not reachable from verified published branches/tags/PRs. Ref remediation is verified; erasure of GitHub caches/internal storage is neither attested nor achieved by force-push. No private payload copied into reports.

## Retained historical record



**REV-014 — HISTORY REMEDIATION BLOCKED — EXACT ISSUE IDENTIFIED.**

`git-filter-repo` unavailable through Git, PATH or Python module; no usable offline package found in accessible searched locations. Mandate forbids external contacts: no download/online install. Thus no rewritten history or validated old→new map; cannot declare PREPARED or approve remote update. Verified backup and exact inventory completed. No commit, push or force-push.

## Baseline and remote

Branch `main`; HEAD `483b57953da10189a0f8c2198437b713ff51149b`. Initial state: **210 paths** already changed by preceding cleanup, including four `.DS_Store` index removals and three new files. All preserved; no reset, clean, stash or hidden commit. Configured remote `origin`, credential-free URL `https://github.com/fabiotomasoni/distributed_kv_db.git`. Cached `origin/main` equals HEAD and its reflog records `update by push`: local evidence of prior push, not server interrogation.

| Information | Verifiable state |
|---|---|
| Cached branch/remote | main / origin/main, same hash above |
| Local tags / cached PR refs | 0 / 0; does not prove absence on server |
| Public/private visibility | UNKNOWN |
| Current server branches/tags | UNKNOWN; only main known from cache |
| Server protections, forks, collaborators, PRs | UNKNOWN; no service contacted |
| Private local refs | Two tree-valued refs/codex, excluded from push scope; retained in backup |

External-contact prohibition includes git ls-remote/API/browser. Remote commands below are only for owner execution in a later explicitly authorized phase. New history-free repository proposal is cancelled: plan keeps the same origin and rewrites only approved refs of existing repository.

## Data inventory and classification correction

Confirmed three report home references and 17 temporary paths. Additionally identified **three occurrences of actual project path in a negative test**: previous generic-synthetic-home classification was incorrect. Not credentials, but actual local data. No private value reproduced here. Public module namespace and deliberate author attribution are not changed.

| Location / type | Occurrences | Commits containing blob | First introduction | Minimum remediation |
|---|---|---|---|---|
| `internal/raft/live_switch_test.go` | 3 home | 26 | `6ccf643a370d` | Only three constants on line 380; same neutral absolute non-temporary input, no algorithm/assertion change. |
| `docs/en/milestone-m14-final-acceptance.md` | 1 machine_temporary | 5 | `3d5e8e0a765e` | Descriptive path, line 82. |
| `docs/it/milestone-m14-final-acceptance.md` | 1 machine_temporary | 5 | `3d5e8e0a765e` | Descriptive path, line 82. |
| `docs/measurements/final-project-organization-v1.json` | 1 home, 2 machine_temporary | 2 | `0917e0eaaceb` | Clone metadata, lines 53/64/65. |
| `docs/measurements/m15-baseline-v1.json` | 4 machine_temporary | 4 | `a06fa227d2d5` | Four path metadata in single-line JSON; measurements unchanged. |
| `docs/measurements/m16-delivery-inventory-v1.json` | 2 home | 3 | `56b3dd738c36` | Dir/GoMod, lines 10/11. |
| `docs/measurements/m16-demo-v1.json` | 9 machine_temporary | 3 | `56b3dd738c36` | Nine configuration paths in selected reports; seeds/results/historical digests retained. |
| `.DS_Store` | Finder | 52 | `ded0071a5d99` | Exclude exactly this path throughout isolated history; do not delete physical original. |
| `docs/.DS_Store` | Finder | 52 | `ded0071a5d99` | Exclude exactly this path throughout isolated history; do not delete physical original. |
| `docs/it/.DS_Store` | Finder | 52 | `ded0071a5d99` | Exclude exactly this path throughout isolated history; do not delete physical original. |
| `internal/.DS_Store` | Finder | 47 | `d4a3f673c91b` | Exclude exactly this path throughout isolated history; do not delete physical original. |

Five unique Finder versions. Two standard toolchain paths previously noted as environment metadata remain distinct from personal data; not added to minimum rewrite without need. No new real secret/private Git message detected; no mandatory credential rotation identified. One deliberate author, no device-derived email or password-bearing remote URL; no name/email/Git-date change planned.

Full hashes and per-blob/path affected commit lists are in [redacted evidence](../measurements/git-history-privacy-remediation-v1.json). Inspected 52 commits and all local reachable objects including private trees; current inventory includes 464 trees and 1630 blobs. Reflogs/unreachable objects preserved in backup, not certified as publishable refs. External copies unobserved.

## Backup and isolated copies

Private backup outside project/publication, locally identified as `<PRIVATE_BACKUP>`. Full `.git` + working tree copy: **1155 files**, digests/content compared; HEAD, all refs, index and 210 changes retained; `git fsck --full --no-reflogs` exit0, no external object alternate. Directories/executables 0700, ordinary files 0600; private manifest records original hashes/modes. No private backup location in publishable reports.

`trial-unrewritten` is a local clone without hardlinks, clean at old HEAD, never rewritten. `expected-working-tree-private` retains current uncommitted files and proposes only exact replacement of three test constants with `/workspace/quorumkv`; not remediated history and not push-ready. Full backup and sensitive transformation payloads stay private outside Git. Active repository and index not rewritten.

## Minimum method and verification state

Global --replace-text was rejected at preflight: actual report home value also occurs in three Go strings. Replacement payloads prepared bound to **seven exact original blobs** and authorized paths only; no indiscriminate Go/fixture/protocol substitution. Test exception concerns private data, not logic, and must be explicitly reviewed in patch. Projected copy passes original negative test.

When tool becomes available, validate its callback interface and apply payloads only in clone, removing four Finder paths. No unverified callback invented/executed as replacement for git-filter-repo. Preserve nonsensitive commits/parents/messages/attribution/dates; verify commit-map and protected-tree correspondence. Finder removal starts at first commit: all 52 current publishable commit IDs may change even without code changes. **No new hash generated now.** Zero signed commits and zero local tags; possible remote tags/signatures UNKNOWN. Private refs/codex must not be published.

| Check | Result / limit |
|---|---|
| Backup/digest/fsck | PASS; original and changes retained. |
| Inventario/collisione | PASS: global source substitution collision detected/prevented. |
| Test proiezione | PASS 2.130s: TestLiveSwitchGuardAndDefaultDisabled; private copy only, not history evidence. |
| git-filter-repo | BLOCKED: tool unavailable offline. |
| Riscrittura / commit-map / scan nuova history | NOT RUN / NOT GENERATED. |
| Build, suite completa, vet, race, fixture nella history riscritta | NOT RUN: no rewritten copy exists. Previous PASS results not substituted for this gate. |
| Licenza/implementazione originale | Unchanged; Apache 2.0 and M01–M16 retained. |
| Documentazione corrente | Parallel new reports and IT/EN verification executed; no clean-remote claim. |

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2 go test -p=1 ./internal/raft -run '^TestLiveSwitchGuardAndDefaultDisabled$' -count=1 -v -timeout=30s
```

Before any push, actual rewritten copy requires full official suite timeout120s, vet, darwin/arm64 build, targeted race, fixtures, license, README/demo and bilingual checks; rescan all new publishable commits/trees/blobs/tags/refs for absence of every known private value and Finder version. Compare production code/fixtures/experimental values and only three authorized test strings against expected tree. Historical namespace90s TIMEOUT retained; no massive enumeration added.

## Subsequent completion: commands NOT executed

**Blocking prerequisite:** provide verified git-filter-repo from trusted offline artifact, or separately authorize acquisition. Nothing installed. Then complete isolated trial, commit map and all gates above. Replace following placeholders with private local paths; never copy backup/payloads into Git.

1. In active repository, only after package review: manually record documents. If a new commit is created, refresh trial backup/input and regenerate commit-map: do not apply previous map to new HEAD.

```sh
git status --short
git diff --stat
git diff --cached --stat
# Only after review of the exact final package / Solo dopo revisione del pacchetto esatto
git add -u -- .
git add -- docs/it/final-release-security-and-closure.md docs/en/final-release-security-and-closure.md docs/measurements/final-release-check-v1.json docs/it/final-git-history-privacy-remediation.md docs/en/final-git-history-privacy-remediation.md docs/measurements/git-history-privacy-remediation-v1.json
git diff --cached --check
git diff --cached --stat
git commit -m "docs(privacy): record final closure and history remediation review"
```

2. In validated rewritten copy, with owner-authorized networking: verify same remote and absence of new refs. Guard refuses any advancement, uninventoried branch or tag; never disable protections. PR refs require separate review, not force push.

```sh
QKV_CLEAN_REPO='<VALIDATED_REWRITTEN_COPY>'
QKV_REVIEW_DIR='<PRIVATE_REVIEW_DIRECTORY>'
QKV_EXPECTED_OLD='483b57953da10189a0f8c2198437b713ff51149b'
cd "$QKV_CLEAN_REPO"
# Restore this exact remote locally if filter-repo removed it; no network here.
if git remote get-url origin >/dev/null 2>&1; then
  git remote set-url origin https://github.com/fabiotomasoni/distributed_kv_db.git
else
  git remote add origin https://github.com/fabiotomasoni/distributed_kv_db.git
fi
git ls-remote --heads --tags origin > "$QKV_REVIEW_DIR/remote-refs.before"
git ls-remote origin 'refs/pull/*' > "$QKV_REVIEW_DIR/pull-refs.before"
python3 - "$QKV_REVIEW_DIR/remote-refs.before" "$QKV_EXPECTED_OLD" <<'CHECK'
import pathlib, sys
rows=pathlib.Path(sys.argv[1]).read_text().splitlines()
assert rows == [sys.argv[2]+'\trefs/heads/main'], 'STOP: remote changed or additional branches/tags require inventory'
CHECK
git for-each-ref --format='%(refname) %(objectname) %(objecttype)' refs/heads/ refs/tags/
git fsck --full
```

3. **Only after explicit human approval** of old→new map, new main SHA, tests and platform privacy plan. One ref, lease on exact old SHA: no --force --mirror, no --all, no uninventoried tags. If remote changes, stop and reinventory; never blindly replace expected value.

```sh
# HUMAN APPROVAL REQUIRED. NOT EXECUTED BY THIS AUDIT.
QKV_NEW_MAIN=$(git rev-parse refs/heads/main)
printf '%s\n' "$QKV_NEW_MAIN"
# Review commit-map, scans, tests, branch protection and PR/cache/fork exposure first.
git push --force-with-lease="refs/heads/main:$QKV_EXPECTED_OLD" origin "$QKV_NEW_MAIN:refs/heads/main"
git ls-remote --heads origin refs/heads/main > "$QKV_REVIEW_DIR/remote-main.after"
python3 - "$QKV_REVIEW_DIR/remote-main.after" "$QKV_NEW_MAIN" <<'CHECK'
import pathlib, sys
assert pathlib.Path(sys.argv[1]).read_text().splitlines() == [sys.argv[2]+'\trefs/heads/main']
CHECK
```

4. Verify server in new clone; repeat scan and gates. Updated SHA alone does not demonstrate old platform objects removed.

```sh
QKV_VERIFY_DIR='<NEW_REMOTE_VERIFICATION_CHECKOUT>'
git clone --no-tags --single-branch --branch main https://github.com/fabiotomasoni/distributed_kv_db.git "$QKV_VERIFY_DIR"
git -C "$QKV_VERIFY_DIR" fsck --full
# Repeat all-object privacy scan and the documented regression gates in this clone.
```

Open/closed PRs, caches, SHA-addressable objects, releases/tags/forks and clones may retain data. Owner must verify platform treatment of remaining refs/caches and fork/clone holders’ copies; no agent contact performed. Notify collaborators only through authorized human action: reclone, never merge/rebase/push old branches/tags. Retain private backup as contaminated copy, never republish it as remote; prevent automated workflows reintroducing old objects. No external deletion claimed.

## Remaining actions and verdict

1. Tool available and verified; no implicit download.
2. Isolated git-filter-repo trial with exact transformations, three test-string correction, SHA map, scan and complete regressions.
3. Authorized remote verification and human approval before sole main update; any other ref requires explicit plan extension.

Original preserved and not rewritten; preceding changes intact, only this dossier/evidence added. No commit, push, force-push, tag, publication or global configuration change. Additional cost **€0**.

**HISTORY REMEDIATION BLOCKED — EXACT ISSUE IDENTIFIED:** usable offline git-filter-repo missing; rewrite, new hashes and new-history validation not executed. Remote not declared remediated.
