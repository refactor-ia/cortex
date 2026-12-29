# Verification and release evidence

This page carries the audit material referenced from the [root README](../README.md): how to verify a downloaded archive, what runtime admission was tested with what evidence, and how to report results. It records what was tested; it does not gate what you may install.

## Verify an archive

Each alpha20 archive contains `cortex`, `LICENSE`, `LICENSE-CONTENT.md`, `BUILDINFO.json` (source commit, tree, Go version, target, and binary SHA-256), and the matching `catalog/` tree. The release also provides two standalone BUILDINFO files and `SHA256SUMS`.

Run this Bash block in a new, empty directory. On Linux AMD64, change `PLATFORM` to `linux_amd64`. The subshell stops on failure; exactly one matching checksum entry is required before extraction. Checksums verify integrity against the downloaded manifest, not independent publisher authentication.

```bash
(
  set -eu
  VERSION=v0.1.0-alpha.20
  PLATFORM=darwin_arm64
  archive="cortex-$VERSION-$PLATFORM.tar.gz"
  base="https://github.com/refactor-ia/cortex/releases/download/$VERSION"
  curl -fL --output "$archive" "$base/$archive"
  curl -fL --output SHA256SUMS "$base/SHA256SUMS"
  awk -v archive="$archive" '$2 == archive { print; n++ } END { if (n != 1) exit 1 }' \
    SHA256SUMS > archive.sha256
  case "$PLATFORM" in
    darwin_arm64) shasum -a 256 -c archive.sha256 ;;
    linux_amd64) sha256sum -c archive.sha256 ;;
    *) printf 'Unsupported platform: %s\n' "$PLATFORM" >&2; exit 1 ;;
  esac
  tar xzf "$archive"
  ./cortex --version
)
```

Expected identity: `version=v0.1.0-alpha.20`, revision `d00bc17a305232d5fed9ed15407b372d902587c2`, `build_dirty=false`, and the catalog ID below. macOS ARM64 and Linux AMD64 are the published targets; Windows is not supported and does not currently build.

### Building from source

```bash
git clone https://github.com/refactor-ia/cortex.git
cd cortex
go build -o cortex ./cmd/cortex
```

For a release-style source build, inject both identity fields into the binary (substitute the intended version and build commit):

```bash
go build -ldflags="-X github.com/refactor-ia/cortex/internal/cli.buildVersion=v0.1.0-alpha.20 -X github.com/refactor-ia/cortex/internal/cli.buildRevision=0123456789abcdef" -o cortex ./cmd/cortex
./cortex --version
```

`--version` reports `version`, `revision`, `build_dirty`, and `embedded_catalog` from the **running binary**. Each injected field overrides only its corresponding Go build-info field; without injection, Go module version and `vcs.revision` are used when embedded. Missing fields and the Go `(devel)` version report `unavailable`. `build_dirty` reflects Go's embedded `vcs.modified` setting (`true`, `false`, or `unavailable`), even with explicit release fields; it does not certify the injected revision. The catalog ID is resolved from the admitted embedded snapshot. A catalog in a source cache, checkout, or adjacent directory is not evidence about the active binary, and `--version` never reads one.

## Alpha20 delivered evidence

[v0.1.0-alpha.20](https://github.com/refactor-ia/cortex/releases/tag/v0.1.0-alpha.20) is an **uncertified evaluation prerelease**, built from commit `d00bc17a305232d5fed9ed15407b372d902587c2`, tree `199642d0813a1158c6442019b0e75ad4cce73dc5`, with Go 1.27.1 and CGO disabled. The embedded catalog is `catalog.1.cb6c8289cc0d4d3fd043328550bd7a2ae2b363445a7a203bce96e46c033ed432`: twelve capabilities across reasoning, quality assurance and documentation.

| Evidence | Observed scope |
| --- | --- |
| Source CI | Postmerge vet, full tests, race and repository policy checks passed at the release source. |
| Release artifacts | Both archives' safe paths/types, binary hashes, BUILDINFO, licenses and 47 catalog files checked against clean source; independent read-only artifact review passed. All five published assets downloaded and compared byte-for-byte; tag resolves to the source commit. |
| Packaged native lifecycle | Extracted macOS binary installed, previewed/applied updates, read back twelve skills and uninstalled in disposable state. Preview wrote nothing; a foreign sentinel survived cleanup. Published alpha19 to alpha20 upgrade increased ten skills to twelve. |
| Real deployments after publication | Alpha20 binaries executed on macOS ARM64 and Linux AMD64. Two Linux deployments updated Pi, OpenCode and Claude Code, with twelve skills and all three maintainer sources read back per runtime. The macOS deployment updated OpenCode and Claude Code; Pi refused unverified external guidance and remained unchanged. |
| Evidence boundary | Deployment execution was operator-observed; independent review inspected supplied remote results, not independent remote execution. Binary backups and Cortex transaction backups were recorded. These observations do not establish preservation of every unrelated filesystem byte. |

The release initially carried Linux cross-build/header evidence only; Linux execution above was observed during subsequent deployment, not retroactively part of the prerelease audit. Packaging uses normalized archive metadata, but no independent reproducible rebuild was demonstrated.

Two isolated local QA/update tests previously failed with the same errors on pristine main and both integration heads. That accepted baseline gap is not reported as a local full-suite pass; source CI passed. A deployment verifier also initially failed after a successful Pi update because an unrelated bare skill and the Cortex-prefixed skill coexisted. Recovery selected the ownership manifest's path and hash, continued without reapplying Pi, and verified the foreign skill unchanged during recovery. This was not a Cortex update failure.

**Still unproven:** a complete live-model QA showcase from the published binary, the external review/triage pilot, full runtime-family parity and release certification. Installation, `doctor` exit 0, model-availability probes and source tests are not substitutes for real capability invocations. Beta requires the [bounded exit criteria](../ROADMAP.md#beta1-exit-criteria); full parity still requires the architecture's evidence below.

## Evaluation-alpha evidence scope

The [architecture release contract](architecture/overview.md#build-parity-and-release-gates) permits an uncertified evaluation-alpha prerelease with a declared, bounded verification matrix. It does not certify the full eleven-family by three-runtime target. This section defines how to record that evidence; it does not assert that a new alpha has passed or been published, and it does not retroactively add evidence to alpha20.

Declare the matrix before verification. For every claimed supported platform/runtime-version/capability combination, record structural conformance, isolated install and readback, and at least one real capability invocation. Bind each result to the source revision and archive/binary identity, with its command, exit status and bounded redacted outcome. Keep credentials, private prompts, user configuration and host-identifying paths out of the evidence.

List other combinations explicitly as experimental or excluded, including empty families, and record absent-runtime, unknown-version and known-incompatible-adapter results. Unknown versions remain no-write; incompatibility skips only the affected adapter. Missing or failed required evidence blocks publication for the declared matrix. Preserve failures if the matrix is revised, declare the revised scope, and complete its gates before publication.

The existing full-matrix smoke planner remains a certification planner, not an executor for this bounded matrix. Installation, availability probes and source tests do not replace real capability invocations. Release notes must distinguish verified evaluation scope from excluded scope and must not describe either as full parity or certification.

## Beta1 declared matrix

Declared on 2026-11-12 for [v0.1.0-beta.1](../ROADMAP.md#beta1-exit-criteria) (#426), before any beta1 verification result is recorded. Lifecycle evidence is recorded [below](#beta1-lifecycle-evidence-candidate-rc2); capability-invocation and QA journey evidence follow it.

| Dimension | Supported | Experimental | Excluded |
| --- | --- | --- | --- |
| Platforms | macOS ARM64, Linux AMD64 | | Windows; any architecture without a published archive |
| Runtimes | Claude Code | Pi, OpenCode | Hermes, PowerShell |
| Capabilities | All twelve in the current catalog | | Any capability added after the beta1 freeze |

- **Supported scope:** 2 platforms by 1 runtime by 12 capabilities, 24 combinations. Each records structural checks, isolated install and readback, and one real capability invocation, with command, exit status and bounded redacted output, bound to the archive identity.
- **Pi is experimental** because it refused unverified external guidance on macOS in the [alpha20 deployment](#alpha20-delivered-evidence), and that refusal has not been re-verified. Pi retry recovery (#396) is fixed. If the guidance refusal is resolved and verified before beta1, Pi moves to supported without changing the rest of the matrix.
- **OpenCode is experimental** (revised 2026-11-16) because it has no public isolated install-root override, so isolated install and readback cannot be recorded for it; alpha21 excluded it for the same reason. If isolated installation is supported and verified before beta1, OpenCode moves to supported without changing the rest of the matrix.
- **Runtime versions** are pinned when verification runs and recorded with each result.
- **Model routes are user-owned** and outside the supported matrix. Cortex does not certify any provider or model. Each result records the backend, provider and model it ran with, as context for that result only.
- Beta1 does not certify the full eleven-family by three-runtime target.

### Beta1 lifecycle evidence (candidate rc.2)

Recorded 2026-12-03 for #478, replacing the rc.1 run of 2026-12-02 (commit `ff1e03d`), whose only failure was #479. The candidate is unpublished: version `v0.1.0-beta.1-rc.2`, commit `b484760f6bb0fd456e722922f8188e2d0c99ba0b`, tree `669f84047f99beba098e8eb9b56163e763e1beb9`, Go 1.27.1, CGO disabled, `build_dirty=false`, catalog `catalog.1.cb6c8289cc0d4d3fd043328550bd7a2ae2b363445a7a203bce96e46c033ed432`. Every check ran the extracted binary under a fresh temporary `HOME`; the update origins were the published `v0.1.0-alpha.20` and `v0.1.0-alpha.19` archives, checksum-verified. This covers lifecycle only: capability invocations and the QA journey are not part of it.

| Platform | Archive SHA-256 | Claude Code |
| --- | --- | --- |
| macOS ARM64 | `2ebd8b180db4c868b73901a4dc4ff59fe5f86202e5470c108cb7443e2c0e3e99` | 2.1.335 (`uncertified_admission`) |
| Linux AMD64 | `9129bd6b2adf92e8ac50d27c61e1c59a7c103d9d74441ac9996570bc306b67b9` | 2.1.316 (`uncertified_admission`) |

Both platforms produced the same results:

| Check | Command and observed result |
| --- | --- |
| Checksum before extraction | A copy with one flipped byte failed the `SHA256SUMS` check and nothing was extracted; the real archive matched and its binary matched `BUILDINFO.json`. |
| Isolated install and readback | `cortex install` exit 0, `status=completed`; `cortex install --target-dir <dir>` exit 0. Each root holds 12 skills whose files match the install-state hashes. |
| Update from alpha20 | `cortex update --runtime claude-code --catalog ./catalog` exit 0 with no file changes; with `--apply` exit 0, `status=applied`, 12 skills read back. |
| Safe refusal | Update over a locally edited owned skill: exit 3, no change. Install over a user file at an owned path: exit 3, `ownership_conflict`, no change. Install without `claude` on `PATH`: exit 2, `status=not_applied`, nothing written. |
| Backup | Install leaves a `$HOME/.cortex-backup-<id>` directory but does not print its ID. Update from alpha19 (catalog changes) exits 0, prints `backup=install-<id>`, and that directory exists under `~/.claude/.cortex`; update from alpha20 (same catalog, nothing applied) prints no `backup=` line (#479). No public command restores a backup; recovery is the automatic rollback of a failed transaction. |
| Partial failure | `install --target-dir` with one unwritable destination directory: exit 4 and the target is byte-identical to its state before the command. |
| Uninstall | `cortex uninstall --target-dir <dir>` and `cortex uninstall`: exit 0, every owned skill and the install state removed, a user file in the skills directory kept. |

Pi guidance refusal and OpenCode stay experimental and were not rechecked here.

Disposition of the alpha20 baseline gap for beta1: the two isolated local QA/update tests named in the alpha20 section were not re-run in isolation against the beta1 candidate, and this record does not claim they pass. What is on record is that the source CI, which runs the whole suite, passed on every commit of the candidate chain and on the published release commit. If one of those two tests fails again in an isolated local run, report its output with the host details instead of retrying or treating a passing CI run as covering it.

### Beta1 capability invocation evidence (candidate rc.2)

Recorded 2026-12-04 on the same rc.2 archives; every statement below is operator-reported. One real Claude Code invocation per capability and platform ran: 24 of 24 combinations passed.

**This record is aggregate only, so it does not close the per-combination requirement.** It holds no per-combination prompt, command, exit status or bounded output, and no per-combination record for rc.2 exists elsewhere on this page. The [declared matrix](#beta1-declared-matrix) requirement — one real capability invocation per supported combination, "with command, exit status and bounded redacted output" (#426) — therefore cannot be audited from this page and is not satisfied by this section. Closing it needs a re-run of the 24 combinations that keeps, for each one, the capability prompt, the exact command, the exit status and the bounded redacted output.

- **Setup:** fresh empty project, archive checksum-verified before extraction, `cortex install --target-dir <project>/.claude` (12 skills), then `claude -p "<prompt>" --setting-sources project --output-format stream-json --verbose` from the project. With `--setting-sources project`, an empty project lists no Cortex skill, so user-scope skills on the hosts cannot stand in for the candidate. The `<prompt>` placeholder stands for the twelve per-capability inputs, which this record does not carry.
- **Runtimes and route:** Claude Code 2.1.336 (macOS ARM64) and 2.1.316 (Linux AMD64); the user's default model, `claude-opus-5`, on both. The route is user-owned context, not a certified pairing.
- **Pass criterion:** exit 0, the skill listed at session start, a `Skill` tool call naming `cortex-<name>`, a final result with `is_error=false`, and a non-empty answer on the given input. Every capability received a small read-only input. The operator reported no retried call; no per-run log on this page records that either.
- **Operator-reported outcome:** all twelve capabilities pass on both platforms. On macOS, `cortex-guide-writing` attempted a file write that headless Claude Code denied; it answered in text and the criterion held.

### Beta1 QA journey evidence (candidate rc.2)

Recorded 2026-12-04 on macOS ARM64 with the rc.2 archive, checksum-verified before extraction.

| Step | Command and observed result |
| --- | --- |
| Route | `cortex qa setup --catalog <catalog> --backend claude --provider anthropic --model claude-opus-5`: exit 0, six roles routed to `anthropic/claude-opus-5`, effort `high`. |
| Real artifact | The `internal/cli/update.go` diff of merged PR #481, blockquoted with `>`, plus its stated rule, in a 2,093-byte request; one evidence record (`go test -count=1 ./internal/cli/...`, exit 0). |
| Run | `cortex qa run --role requirements-analyst --request request.txt --catalog <catalog> --backend claude --evidence evidence.json`: exit 0, empty stderr, 6,087-byte bounded report with ambiguity, completeness, consistency, testability and provenance sections. The report rated compliance unknown and named untested readings of "captured", rather than approving the change. |

The first attempt used a catalog path through macOS's `/var` symlink: `qa setup` exited 70 with `catalog_reason=unusable` although `catalog.json` was present (#485). The physical path (`pwd -P`) works. The candidate is unpublished, so this journey does not yet start from a published archive.

### Beta1 published release

[v0.1.0-beta.1](https://github.com/refactor-ia/cortex/releases/tag/v0.1.0-beta.1) was published on 2026-12-04 as an uncertified prerelease from commit `6672c66d1a214eee868ab5289f8ad2bf36895121`. It differs from rc.2 only in verification documentation; the embedded catalog is unchanged. That equivalence is checkable in the repository: `git diff --name-only b484760 6672c66` lists only `docs/verification.md` (27 insertions, 6 deletions), so no capability or catalog content changed; the [beta2 record](#beta2-published-release) below states the beta1 build carries catalog fingerprint `cb6c8289`, the same one rc.2 records. Archive SHA-256: darwin_arm64 `c0a654e959b5bb0c228289e0b546b6ad07222aa9c9bffa37ba72dc634c5191cc`, linux_amd64 `093db983695c6c45668c288d956b8416dac1d48f940b83ec5545bccdf2ad643f`.

- The tag resolves to that commit; the five downloaded assets pass `SHA256SUMS` and are byte-identical to the built ones.
- The lifecycle check on this build passes 15/15 on macOS ARM64.
- QA journey from the downloaded macOS archive: `cortex --version` reports `v0.1.0-beta.1`, `build_dirty=false`; `qa setup` with the `claude` backend and `anthropic/claude-opus-5` exits 0; the same `qa run --role requirements-analyst` request exits 0 with empty stderr and a 6,722-byte bounded report.

### Beta2 published release

[v0.1.0-beta.2](https://github.com/refactor-ia/cortex/releases/tag/v0.1.0-beta.2) was published on 2026-12-09 as an uncertified prerelease from commit `d1526f4b4156dcc5091607533aec85c1c09289bb`. It adds the Hermes Agent runtime target (#497, issue #303; certified Hermes version 0.4.2, `--hermes-profile` flag) and the fixes #445, #446, #492, #493 and #495. The embedded catalog is unchanged from beta1 (`cb6c8289`, twelve capabilities). Archive SHA-256: darwin_arm64 `937c801720e032157da32e73b6df2a7b4acec98295dd204e8139d3049383a27d`, linux_amd64 `4dffeb459b9c63f4597971c94b350dc50b38165a1bb84ebaa28b8e89a8ad2b48`.

- The tag resolves to that commit; the five downloaded assets pass `SHA256SUMS` and are byte-identical to the built ones.
- The lifecycle check on this build passes 15/15 on macOS ARM64 and Linux AMD64 (fresh HOME, alpha20 and alpha19 baselines).
- Hermes projection end-to-end on macOS: with a hermes runtime reporting version 0.4.2 (version-probe stub; the projection writes are real), `install --hermes-profile fleet` projects 12 skills under `~/.hermes/profiles/fleet` with `compatibility=compatible`.
- Fleet deployment: Mac, agent-dev, agent-gentle, nan and tars verified at this revision.
- No new real-model invocations were run for this release; the beta1 capability-invocation and QA-journey evidence above covers the unchanged twelve capabilities.

### Beta3 published release

[v0.1.0-beta.3](https://github.com/refactor-ia/cortex/releases/tag/v0.1.0-beta.3) was published on 2026-12-09 as an uncertified prerelease from commit `745f08ffd2a1739710ca8fec6624a98c0cb9ceae`. It delivers the project constitution block: the v1 reader (#448, PR #499), the single-source runtime guidance projection (#449, PR #500) and lifecycle reporting, uninstall protection and amendment documentation (#450, PR #501). The embedded catalog grows to thirteen capabilities (fingerprint `3323d2e77cc495435467402e5b61fa1e6e8c6efaf478160fdee775a6ca7f4b57`). Archive SHA-256: darwin_arm64 `deb2b965c96cc36e76091d2228149466a2a873346a6d321979b4b21b7b948ec2`, linux_amd64 `2e78b2267dd839c72c99a10cbb216ad1fbcbcfa6aa293aed7438591bfccca45b`.

- The tag resolves to that commit; the five downloaded assets pass `SHA256SUMS` and are byte-identical to the built ones.
- The lifecycle check on this build passes 15/15 on macOS ARM64 and Linux AMD64. The alpha20 → beta.3 update is a real catalog change (12 → 13 skills) and captures a backup on both platforms.
- Doctor constitution reporting verified end-to-end on the final macOS binary: a valid v1 `constitution.md` in the working directory reports `constitution=read mandatory=1`.
- Fleet deployment: Mac, agent-dev, agent-gentle, nan and tars verified at this revision; each host's `~/cortex/catalog` directory was refreshed to the beta3 catalog with the user-owned `catalog/cortex` configuration preserved, and every runtime update plan reports all artifacts unchanged.
- The new constitution capability's projection is verified structurally (destination lists, readback, lifecycle); no real-model invocation of it has been recorded yet.

### Beta4 published release

[v0.1.0-beta.4](https://github.com/refactor-ia/cortex/releases/tag/v0.1.0-beta.4) was published on 2026-12-11 as an uncertified prerelease from commit `dca8c9367a3908ff12971fa5be96dc4d43582182`. It delivers the remaining repository stages of the QA epic (caller-first hybrid evaluation criteria, and finding identities with exact deduplication and minority-preserving aggregation), a dedicated `route_invalid` refusal for unsafe routes, the `pr-description` skill, and documentation and test follow-ups. The embedded catalog grows to fourteen capabilities (fingerprint `dbcb8a38a2ef55eae77062007a2543fce19344a42509eb72f4f7bf2bf9520922`). Archive SHA-256: darwin_arm64 `0f24483d857b9ef6092b821673e819217c8317eba41459dd595179239bf36d24`, linux_amd64 `125bbaa451f578fef63053e783b82da86dea68400c51ed507e91d487b54abd59`.

- The tag resolves to that commit; the five downloaded assets pass `SHA256SUMS` and are byte-identical to the built ones.
- The lifecycle check on this build passes 15/15 on macOS ARM64 and Linux AMD64 (fresh HOME, alpha20 and alpha19 baselines), with a backup captured on the real-change update.
- An independent review of the four merged changes that carry no other reviewer (the `route_invalid` refusal, this record's boundary correction, the criteria resolution package and the `pr-description` skill) found no blocker; its two advisories were closed by tests and a message correction before this release.
- Fleet deployment: Mac, agent-dev, agent-gentle, nan and tars verified at this revision, with each host's catalog directory refreshed and the user-owned catalog configuration preserved; every runtime update plan reports all artifacts unchanged.

Limits: no real-model invocation was run for release certification; the capability invocation evidence below records one real Claude Code invocation per capability and platform on the published beta4 archives. The per-combination beta1 evidence, the per-host bridge parity matrix (E11) and any use of the finding aggregation from a command remain open. One merged pull request in this release exceeds the 400-line review budget (453 added lines, 297 of them tests); the maintainer approved the exception on 2026-12-11.

### Beta4 capability invocation evidence

Recorded 2026-12-11 on the published beta4 archives (checksum verified before extraction), one real Claude Code invocation per capability and platform, in a disposable project with `cortex install --target-dir <project>/.claude` and `claude -p <prompt> --setting-sources project --output-format stream-json --verbose`. Each combination passes only when Claude Code exits 0, its init event lists the skill, a `Skill` tool use invokes exactly that skill, the result carries no error, and the answer is non-empty.

- Platforms: macOS ARM64 (Claude Code 2.1.340) and Linux AMD64 (Claude Code 2.1.316); model `claude-opus-5`.
- Isolation: an empty project under the same settings lists no Cortex skill, on both platforms.
- Result: **28 of 28 combinations pass.** Cost: US$ 3.90 on macOS ARM64 and US$ 3.71 on Linux AMD64, for the 28 invocations; the two isolation preflights are not included.
- Each invocation used one prompt built from a fixture file next to the project: a request to read `fixtures/<name>.md`, use the named skill for a bounded task, stay read-only and answer in under 200 words (250 for `cortex-pr-description`). Nothing was retried.

| Capability | Platform | Model | Exit | Turns | Cost (USD) | Pass |
| --- | --- | --- | --- | --- | --- | --- |
| `cortex-adversarial-tester` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.29 | yes |
| `cortex-evidence-auditor` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-exploratory-tester` | darwin_arm64 | claude-opus-5 | 0 | 6 | 0.33 | yes |
| `cortex-guide-writing` | darwin_arm64 | claude-opus-5 | 0 | 5 | 0.28 | yes |
| `cortex-maintainer-delivery` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.30 | yes |
| `cortex-maintainer-review` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.27 | yes |
| `cortex-maintainer-triage` | darwin_arm64 | claude-opus-5 | 0 | 7 | 0.37 | yes |
| `cortex-odd-roadmap` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-qa-no-ci` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.26 | yes |
| `cortex-requirements-analyst` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-test-designer` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-test-runner` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-constitution` | darwin_arm64 | claude-opus-5 | 0 | 5 | 0.29 | yes |
| `cortex-pr-description` | darwin_arm64 | claude-opus-5 | 0 | 4 | 0.26 | yes |
| `cortex-adversarial-tester` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.28 | yes |
| `cortex-evidence-auditor` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-exploratory-tester` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.27 | yes |
| `cortex-guide-writing` | linux_amd64 | claude-opus-5 | 0 | 5 | 0.27 | yes |
| `cortex-maintainer-delivery` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.29 | yes |
| `cortex-maintainer-review` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.27 | yes |
| `cortex-maintainer-triage` | linux_amd64 | claude-opus-5 | 0 | 5 | 0.29 | yes |
| `cortex-odd-roadmap` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-qa-no-ci` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-requirements-analyst` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.25 | yes |
| `cortex-test-designer` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.26 | yes |
| `cortex-test-runner` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.26 | yes |
| `cortex-constitution` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.26 | yes |
| `cortex-pr-description` | linux_amd64 | claude-opus-5 | 0 | 4 | 0.26 | yes |

**Limit of this record.** Whether each answer is on topic was checked by an automated keyword test made by the operator that ran the invocations, not by an independent reviewer. A read of the two new capabilities' answers is the only human-side check: both report the conflict with the two mandatory entries of their fixture (`cortex-constitution`) and produce the summary, one Mermaid diagram, the before and after payloads and the issue reference (`cortex-pr-description`). The full per-invocation records, with the redacted answers, are kept with the release artifacts and are not published.

### QA bridge parity evidence (E11): Pi backend

Recorded 2026-12-11 on v0.1.0-beta.4, one `cortex qa run` per role with the `pi` backend and the user-owned `qa-fleet` route profile, using the request from the command help (two contradictory response-time requirements, read-only).

| Host | Roles run | Passed | Note |
| --- | --- | --- | --- |
| macOS ARM64 | 6 of 6 | 6 | exit 0 and a bounded report for every role |
| Linux AMD64 (agent-gentle) | 6 of 6 | 6 | exit 0 and a bounded report for every role |

- Models are the ones the host's route profile selects; Cortex applies no fallback. The run proves the command reaches the backend and returns a report on each host, not that the reports agree with each other.
- Third host (2026-12-30): on agent-dev, after its route profile was changed to the provider its policy admits and its catalog directory refreshed to the published release, six of six roles pass with the Pi backend on v0.1.0-beta.5.
- Not recorded: nan and tars have no authenticated Pi provider, so no Pi run can complete there until the operator signs in on each host. The OpenCode backend is not installed on any host and is out of scope by the maintainer's decision.
- Each report was checked for exit status, non-empty output and the absence of an error line. The report texts are not published.

### Beta5 published release

[v0.1.0-beta.5](https://github.com/refactor-ia/cortex/releases/tag/v0.1.0-beta.5) was published on 2026-12-30 as an uncertified prerelease from commit `e52c3eccb9f34ddc395de3421aa100ea210a2234`. It adds the evidence-first method (capability, consumers, QA-role routing and the reference example), the per-runtime guidance state in `doctor`, `uninstall --hermes-profile`, the setup and constitution fixes, and the Windows build. The embedded catalog grows to fifteen capabilities (fingerprint `d393a731efe2a60040e82e2385d6cbafa55bd9bf2cc41d5c5f674a8c4c32319f`). Archive SHA-256: darwin_arm64 `c59187cc5c7290732450acd8d85551c0d1d6635d062305e8b285e2c1da3df387`, linux_amd64 `150e35b664c978b28c0f5f54e2b396eef15143e3c425634c9893d8983d9db622`.

- The tag resolves to that commit; the five downloaded assets pass `SHA256SUMS` and are byte-identical to the built ones.
- The lifecycle check on this build passes 15/15 on macOS ARM64 and Linux AMD64 (fresh HOME, alpha20 and alpha19 baselines), with a backup captured on the real-change update.
- Fleet deployment: Mac, agent-dev, agent-gentle, nan and tars verified at this revision, each host's catalog directory refreshed with the user-owned catalog configuration preserved, and every runtime update plan reporting all artifacts unchanged. On two hosts the install recreated Cortex projections that were no longer on disk; the cause was not identified.
- Observed on the Mac after deployment: `doctor` reports `guidance=current` for Pi, OpenCode and Claude Code and `guidance=absent` for Hermes, which has no install there.

Limits: no real-model invocation was run for this release. The beta4 capability-invocation evidence covers fourteen of the fifteen capabilities; the new `evidence-first` capability has no recorded invocation. The Windows binary was cross-compiled and not executed.

## Historical runtime admission evidence

This predates alpha20 and does not certify its runtime versions. The following isolated marker installation, readback, acknowledgement, and cleanup evidence succeeded with zero retries, exit 0, and no timeouts or overflows. Marker `98372fc8807c2965cb1062664614ea8c1773f240bca7fb97c2d1dcb78b9fe3f6`; snapshot `6f08ee25dc84c7cba2be78deab7eeaca8585d5fa1528795a9256e642854fac88`.

| Runtime | Exact version | Evidence records | Duration |
| --- | --- | --- | --- |
| Pi | 0.85.1 | source `b3364d923bf20abc242c7bd4cae25ec07731bc36`; command `71a9ab3f17ac06a26c31e61eafdeb7131ab2dfdf2ce9735dd9cc6a0b97349e75` | 9345 ms |
| OpenCode | 1.18.25 | source `07f8979cf4969f0bb977d401e3792bd5d754e963`; command `6062b37fc943e60d1828a27ed69ed738b8572b1a27bacd068f8a679de19f2f8a`; config `61e3b70f80acc12049f71307760e500778f288b30dc0ee9d42c3cb43b091f3e0`; `skill_tool_completed=true` | 5000 ms |
| Claude Code | 2.1.251 | source `f68758e784287cff78599c24db8632a13890c206`; command `0cba56fe517827ac8169a49cd36291d13875d06883be4729654fa34183aa8133`; schema `f7374878f385a402aa47362c62c882bdafba7abafac4d266ab81047448a5d46b`; auth `subscription_oauth_token` | 2342 ms |

This is verified-version evidence, not full 11×3 runtime-family parity and not release certification. A future parity claim requires structural conformance, isolated installation and readback, and at least one real smoke invocation for every family and runtime: 11 families across 3 runtimes, for at least 33 invocations. Release evidence must also cover absent runtimes, unidentified versions, and known-incompatible adapters. A bounded evaluation-alpha matrix does not satisfy this full-certification requirement.

## Reporting results

Share the platform, archive filename and SHA-256, backend/version, QA role, exit status, and bounded redacted output. Do not share credentials, private prompts, user configuration, or host-identifying paths.

## Content licensing

Catalog content is admitted only with explicit licensing, provenance, and redistribution permission. Cortex-owned knowledge and capability content uses CC BY-SA; third-party material stays outside the catalog until compatible redistribution rights are proven.
