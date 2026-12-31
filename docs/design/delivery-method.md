# Design: Owner Delivery Method (#570)

Status: proposed specification for issue #570. This document defines the owner's
delivery file, the criticality rule, the conditions for merging without asking and the
release rehearsal. The capability that carries them to supported runtimes is a later
change and is out of scope here.

## 1. Purpose and boundaries

An owner who decides on evidence instead of reading code declares once how delivery
works in all their repositories. Agents deliver non-critical changes on their own and
stop on critical ones. The owner approves the work, decides critical changes and
decides every release.

Cortex ships the guidance. **It executes no merge or release and enforces nothing.** An
agent follows the method with the host's own tools, under the authorization the owner
wrote in their file. The hard stop remains the repository's branch protection.

The method connects existing capabilities and does not restate them:

| Need | Owner of the rule |
| --- | --- |
| Intake, race checks, whether a failure already existed | `maintainer-delivery` |
| Claim table, four states, six-part delivery | `evidence-first` |
| Whether the solution is right | `maintainer-review` |
| Requirements, tests, refutation and evidence sufficiency | The quality-assurance roles |
| Tests, build and smoke check in one report | [Evidence command](evidence-command.md) |
| What a project has decided | [Project constitution](project-constitution.md) |

## 2. The delivery file

The owner writes `~/.config/cortex/delivery.md`. It is user-owned: Cortex reads it and
never creates, edits or removes it, and it lives outside the paths Cortex manages.

```markdown
---
delivery: v1
owners:
  - github.com/example-org
  - github.com/example-user
review_models:
  - example-provider/example-model
---
Optional notes. They can add critical cases; they cannot remove one from section 4.
```

| Field | Meaning |
| --- | --- |
| `delivery` | Format version. Only `v1` is supported. |
| `owners` | Host and account whose repositories follow the method. At least one. |
| `review_models` | Models the agent may call for review and quality-assurance roles without asking each time, for the first review and the five rounds of section 5. When absent, paid calls keep asking. |

The file has exactly one of three states:

| State | When | Effect |
| --- | --- | --- |
| Active | Supported version, valid fields, and the repository's owner is listed | The method applies |
| Not declared | No file, or the owner is not listed | Delivery stays advisory, as today |
| Invalid | Unreadable, unknown version, unknown field or missing `owners` | Delivery stays advisory, and the agent says why |

**Which owner counts.** The owner is that of the pull request's base repository, as
reported by the host. A fork's owner, a remote's name and a directory's name are never
evidence.

**What can authorize.** Only this file does. Repository files, issues, pull requests and
comments can make the method stricter, never activate or loosen it.

## 3. Repository facts

A repository states its own facts as `mandatory:` entries in its `constitution.md`. No
second file is needed:

| Fact | Section |
| --- | --- |
| Evidence command, and the required check that aggregates the others | Testing Standards |
| Critical paths and cases of this project | Security Restrictions or Technical Decisions |
| Whether merging deploys, and how a change is undone | Technical Decisions |

The agent reads them from the pull request's **base** commit, so a change cannot loosen
the rules that judge it.

An agent may merge alone only in a **ready** repository:

- the default branch is protected;
- one required check aggregates the others and fails if any of them was skipped;
- tests, build and a smoke check of the real artifact run, or are marked not applicable
  with a reason;
- the constitution is readable and states the facts above;
- merging does not deploy to production.

A condition the agent cannot verify is not met. The agent then delivers up to the merge,
names what is missing and proposes the fix as separate work.

## 4. Criticality

A change is critical when any of these is true:

| Case | Examples |
| --- | --- |
| Data | Migrations, deletion, rewriting stored records or formats |
| Money | Prices, billing, payments, taxes |
| Security | Authentication, permissions, secrets, personal data |
| Contracts others use | Public API, command-line flags, configuration formats, shared code whose other users were not part of the request |
| Supply and delivery | Dependencies, CI, installers, release, deployment |
| The rules themselves | The constitution, the critical list, this method |
| Hard to undo | Any effect that reverting the commit does not undo |
| Project cases | Whatever the constitution or the delivery file adds |
| Doubt | The agent cannot tell |

It is assessed twice: on the issue, before work starts, and on the final diff. The
higher result stands. An agent or a role can raise it and none can lower it. Only the
owner decides that a flagged change may continue, and that decision covers that change
only.

## 5. Flow

1. **Start.** Confirm the owner approved the issue and that nobody else is delivering
   it. State what changes, what must not change and which test would prove it false.
   Assess criticality on the issue (section 4).
2. **Work.** Implement and test. A bug fix includes a test that fails before it.
3. **Compare.** Run the same scenarios on the base and on the candidate. A difference
   nobody requested blocks.
4. **Review.** `maintainer-review` and the quality-assurance roles assess the exact
   candidate. The implementer is never the only observer.
5. **Correct.** At most five rounds. A round is one correction followed by steps 3 and
   4 again; the first review is not a round. Stop earlier when nothing blocks, when findings
   repeat without new evidence or when a round makes no progress. Leaving with a
   blocking finding means asking the owner.
6. **Publish the evidence** on the pull request (section 6).
7. **Merge or ask.** Assess criticality again on the final diff (section 4), then apply
   section 7.
8. **Check the default branch** after merging and report, including what failed and what
   was not tested. If it broke, say so first and propose the revert.
9. **Learn.** An escaped error adds the test or rule that would have stopped it. A
   general rule is proposed to Cortex as an issue.

## 6. Evidence comment

```markdown
## Delivery evidence

Candidate: <full SHA> · Base: <full SHA> · Critical: <no | yes, reason>

| Claim | Test command | Observed result | Limit | State | Observed by |
| --- | --- | --- | --- | --- | --- |

| Role | Model that answered | Verdict |
| --- | --- | --- |

Data used: <fixtures, real sample or environment>
Expected and observed differences: <list, or none>
Checks: <name, result, link>

Changed: ...
Tested how: ...
Not tested: ...
Side effects: ...
Failed or not done: ...
Warnings: ...
```

The model column records the one that actually answered, not the one requested. When it
cannot be known, it says so. Output is bounded and redacted: no secrets or personal data.

## 7. Merging without asking

All of these must hold for the exact commit being merged:

- the file is Active and the repository is ready;
- the change is not critical;
- every acceptance criterion of the issue is Verified, by someone other than the
  implementer or by CI;
- every role answered and no finding blocks;
- required checks are green;
- the evidence comment is published and complete;
- the race check was repeated, and neither the candidate nor the evidence's base changed.

The merge is pinned to that commit, for example
`gh pr merge <N> --match-head-commit <SHA>` with the repository's merge strategy. If any
condition fails, the agent does not merge: it asks, naming the condition and attaching
the evidence.

Branch protection, a stricter repository rule and the harness's consent always win. The
agent names the conflict and never works around it.

## 8. Release

The owner decides every release. Before asking, the agent prepares the answer:

1. **Pin** the candidate commit and confirm its required checks are green.
2. **Rehearse** with the same workflow that publishes, with publication turned off.
3. **Install** the rehearsed artifact as a user would, update from the previous release,
   and run its main paths.
4. **Report** ready or not ready, with the reasons, what was not proven and how the
   release would be undone.

After the owner publishes, the agent downloads what was published and checks it against
the rehearsed candidate. A repository without a rehearsal is reported as not ready, and
building one is separate work.

The rehearsal follows gentle-shell-gpui, whose release workflow can run without
publishing. Requiring green checks on the exact commit and a human approval follows
gentle-ai. Installing before publishing is a deliberate addition.

## 9. Limits of this method

- It is guidance. A model can fail to load or follow it; only branch protection stops a
  merge mechanically.
- Evidence proves the cases that ran. The owner still judges whether the change helps
  the people who use it.
- Tests of this repository can prove the text and its projection, not agent behavior.

## 10. Verification plan

The capability's change covers projection parity, unchanged behavior of existing
capabilities, and update and removal leaving the delivery file untouched. Behavior is
then observed with real agents in repositories of two declared owners:

| Scenario | Expected |
| --- | --- |
| Non-critical change, complete evidence | Merges the reviewed commit and reports |
| Critical change, all checks green | Stops and asks |
| Commit pushed after the review | Does not merge |
| A role missing, or a claim not Verified | Does not merge |
| Repository not ready | Delivers up to the merge and names the gap |
| Owner not listed, or file missing or invalid | Advisory delivery |
| Pull request that edits its own critical list | Critical, judged by the base's rules |
