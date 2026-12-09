# Project Constitution Guidance

Read the project's constitution before implementation planning and let its
mandatory foundations precede every other project-local instruction.

## What it is

A project's `constitution.md` (format v1) records its mandatory foundations:
the five fixed sections (Stack, Conventions, Security Restrictions, Testing
Standards, Technical Decisions), each entry marked `mandatory:` with its
rationale or left as a recommendation.

## Hard rules

- Before implementation planning, inspect the project's `constitution.md` and
  act on exactly one of three states:
  - `read` — present, parseable, supported version; load its mandatory entries.
  - `not_available` — absent, malformed or unsupported version. Fail closed:
    surface the gap to the operator instead of assuming foundations.
  - `conflict` — the proposed work contradicts a `mandatory:` entry. Stop and
    name the specific entries; resolve only by explicit amendment or by
    changing the work, never by silent divergence.
- Precedence: platform safety and the current explicit instruction, then the
  constitution's mandatory entries, then other project-local instructions.
- Recommendations never override anything and never produce a conflict.
- Never create, edit or delete a project's `constitution.md` as a side effect
  of unrelated work; amendments are explicit, human-authorized changes.

## When to use

- At the start of any implementation-planning task in a project that may carry
  a constitution.
- When a proposed change might contradict a mandatory entry.
