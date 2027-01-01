# Evidence-first: reference example

This is the published example of the [evidence-first method](evidence-first.md)
applied to one real Cortex change. It shows the six-part delivery and the claim
table in the form the method asks for, including a row that is not verified.

The change assessed is pull request #540, "report guidance state per runtime and
uninstall a named Hermes profile", merged on 2026-12-29 as `a03f4181`, and its
linked issue #504. The method was applied after the merge, from the records of
the session that made the change; nothing below was re-run for this document.

## Delivery

- **Changed:** `cortex doctor` prints `guidance=current|drifted|absent` on each
  runtime line; `cortex uninstall --hermes-profile <name>` removes one named
  Hermes profile install; `cortex update` refuses `--hermes-profile` for runtimes
  other than Hermes; doctor and uninstall tests stop using the developer's real
  home directory.
- **Tested how:** listed per claim in the table below.
- **Not tested:** the guidance field on a deployed host; uninstall of a named
  Hermes profile on a real Hermes installation outside the test's own temporary
  home; the Windows build of this change.
- **Side effects:** doctor output gains one field per runtime line, so any script
  comparing that line exactly must change; nothing else in user configuration is
  read or written.
- **Failed or not done:** the first version of the stacked pull requests failed
  the community-policy check, because the publication inventory was changed in a
  commit earlier than the one that added the files it registers. The stack was
  rebuilt and merged. The change was not split under the 400-line review budget.
- **Warnings:** the merged change is 564 added and 92 removed lines, above the
  400-line budget; most are tests. The exception is recorded on the pull request
  and is not separately approved.

## Claim table

The evidence-first method comes from the maintainer's own engineering practice,
presented publicly in streams and talks, and is contributed to Cortex by the
maintainer. The method and this example are published under the Cortex content
license, [CC BY-SA 4.0](../../LICENSE-CONTENT.md), as described in the method's
[provenance and license](evidence-first.md#9-provenance-and-license).

One row per acceptance criterion of issue #504, plus one claim the issue implies.

| Claim | Test command | Observed result | Limit | State | Observed by |
| --- | --- | --- | --- | --- | --- |
| Doctor reports the guidance state for each runtime. | `go test ./internal/cli/ -run TestDoctorReportsConstitutionGuidanceStatePerRuntime -count=1` | Failed before the change with no `guidance` field; passed after it, covering absent, current and drifted. | Runs against temporary homes, not a real installation. | Verified | The agent session that made the change, on macOS |
| Guidance changed outside Cortex is preserved, never overwritten. | Same test as above | The drifted case ends with the externally edited bytes intact. | Covers one runtime root shape. | Verified | The agent session that made the change, on macOS |
| Uninstall removes a named Hermes profile install and leaves the default profile alone. | `go test ./internal/cli/ -run TestUninstallHermesProfileRemovesNamedProfileInstall -count=1` | Passed: the named profile's state and skills are removed and the default root is untouched. | Uses a temporary home with a fake installation. | Verified | The agent session that made the change, on macOS |
| The real Hermes loader lists the skills Cortex installs into a named profile. | `go test ./internal/cli/ -run TestInstalledHermesProfileSkillsParseWithHermesLoader -count=1` | Passed once with Hermes 0.19.0 on the path; skipped when Hermes is absent. | Depends on a Hermes binary on the path, so it does not run in the repository's continuous integration. One Hermes version only. | Incomplete evidence | The agent session that made the change, on macOS |
| The guidance field is correct on the hosts where Cortex is installed. | `cortex doctor` on each fleet host after deployment | Not run: the fleet was on the previous release when this was written. | Needs a release that contains the change and a run on each host. | No evidence | None |

## What the example shows

- A green test run is not the same as a verified claim: the Hermes loader test
  passes where Hermes exists and proves nothing where it does not, so its row
  states the limit instead of claiming coverage.
- A claim with no way to be checked today is recorded as `No evidence`. That is
  the finding, and it names what would check it.
- The delivery states what was not tested and what failed on the way. Neither
  changes the merged state of the change; they tell the next reader what the
  evidence covers.
