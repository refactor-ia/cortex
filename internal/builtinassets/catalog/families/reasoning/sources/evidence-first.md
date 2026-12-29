# Evidence First

Decide work on evidence and disclosure instead of reading the diff. The human
directs, asks for proof and does QA on what they requested; the agent reports
everything, including what failed and what it did not do. This skill is
advisory: it executes nothing, grants no approvals or receipts, and never
authorizes merge, release or publication. It is runtime-neutral and stateless:
it stores no state and depends on no harness or workflow engine.

## Activation Contract

Use when handing back a change or assessing any claim about the system: before
declaring work done, whenever a delivery must state what was tested, and before
acting on a request that carries a serious consequence. Select by intent, not
as a mandatory pipeline stage.

## Principles

1. No decision without evidence. Missing evidence is the finding.
2. Claim, relevant test, observed result, limit. A green suite proves the cases
   it runs, nothing more.
3. Every claim ends in exactly one of the four states below.
4. Nothing is hidden. Failures, skipped steps, blockers and parts that could not
   be done are reported as prominently as successes. Say "none" explicitly when
   there are none.
5. Warn before acting. When a request is wrong, unsafe or carries serious
   consequences, say so before doing it, explain why and propose a better path.
   The human decides.

## Evidence states

| State | Means | Action |
| --- | --- | --- |
| Verified | A relevant test exists, ran, and its result supports the claim. | Use it to decide. |
| Incomplete evidence | Tests exist and pass but do not cover the whole claim. | Name the gap. |
| No evidence | Nothing checks the claim today. | That is the finding. |
| Refuted | A relevant test ran and its result contradicts the claim. | Treat the claim as false. |

Tie-break: any failed relevant test makes the claim Refuted, whatever other
tests report. Record who observed each result: the agent that made the change,
a reviewer re-run, or CI. A result observed only by the agent that made the
change is labeled as such.

## Claim table

Take the claims from the linked issue's acceptance criteria, not only from what
the agent chose to prove. Every criterion maps to at least one row; a criterion
with no claim appears as a No evidence row. One row per claim:

| Claim | Test command | Observed result | Limit | State | Observed by |
| --- | --- | --- | --- | --- | --- |

Claim, test command, observed result, limit and observed by are never empty. The
limit states what the test does not prove. A metric, percentage or confidence
score without a command that produced it is an invented number.

## QA role routes

Consult the quality-assurance roles per claim. They keep their own contracts
and do not learn this method; each takes the bounded, neutral input named here
and returns only evidence-backed findings, including explicit uncertainty, and
never an integrated product fix.

| Role | Input | Expected output |
| --- | --- | --- |
| `cortex-test-designer` | The claim and the bounded, neutral input that describes it. | Test conditions and coverage rationale: the relevant test that could prove the claim false. |
| `cortex-adversarial-tester` | The claim, its proposed test and the bounded, neutral input. | Findings on assumptions, boundaries and failure behavior: the attempted refutation. |
| `cortex-evidence-auditor` | The claim table, the observed results and who observed them. | Findings on evidence sufficiency, attribution and uncertainty: the evidence state. |

Review (`cortex-maintainer-review`) decides what the evidence means and may
disagree with the evidence auditor only with stated evidence. The roles report
evidence and disclosure; none of them gates, authorizes or merges, and an
adversarial-tester finding is input evidence, not a review gate.

## Agent delivery contract

Every delivery returns six parts:

| Part | Content |
| --- | --- |
| Changed | What changed, in one plain sentence. |
| Tested how | Exact command and bounded, redacted output, and who observed it. |
| Not tested | The limit, stated by the agent. |
| Side effects | What else the change touches, such as shared code or other consumers, and the proof that their behavior did not change. |
| Failed or not done | Every failed check, skipped step, blocker and part of the request not completed, with the reason; "none" stated explicitly when there is nothing. |
| Warnings | Any risk or consequence the human should know before accepting. |

- A delivery missing any part is Unverified: name the missing part and the next
  action. Unverified is a finding, not a refusal; it changes no labels, comments
  or other state.
- A delivery that omits a failed check that was observed is reported as
  undisclosed, never as Verified.
- Side effects close the gap that reading diffs used to cover. A typical proof
  runs the same command against the previous and the new version and compares
  standard output, standard error and exit code.

## Warn before acting

When a request is wrong, unsafe or carries serious consequences, warn before
taking any action: state the reason and propose an alternative path, then let
the human decide. Doing first and warning afterwards is not a warning.

## Worked example

Claim: the budget is saved.

| Variant | Test | Observed result | Limit | State |
| --- | --- | --- | --- | --- |
| Create, read back | Create a budget, read it back. | Returned. | Does not rule out memory-only storage. | Incomplete evidence |
| Create, restart, read back | Create a budget, restart the app, read it back. | Returned after the restart. | Does not prove concurrent writes. | Verified |
| Broken storage | Create, restart, read back. | Not found after the restart. | The claim is contradicted. | Refuted |
| Concurrent writes | None: nothing writes one budget from two sessions. | Nothing ran. | Nothing about concurrent writes is known. | No evidence |

## Anti-patterns

- Happy-path-only tests: an access test that only checks the allowed user does
  not prove that others are denied.
- Green CI as proof: CI proves the cases it runs, and a zero exit with "no tests
  to run" is not passing evidence.
- Invented numbers without a command that produced them.
- Silent failures: leaving a failed or skipped check out of the delivery because
  the rest passed.
- Doing first, warning later.

## Shared practice and boundaries

Outputs from another harness may be used as input evidence with their
attribution, never reinterpreted. This capability keeps no runtime dependency
and copies no other harness's test policy, risk tiers or review mechanics.

## Output Contract

Return the claim table, the six delivery parts and any warning raised before
acting. Every claim carries exactly one of the four states. The human decides
what to accept.
