# Pull Request Description

Write a pull request description that lets a reviewer understand the change before
opening the diff, without making the pull request longer.

## What it is

A pull request description is a short review aid, not a change log. It states what
changed and why in a few lines, shows the affected flow, components, or states as one
diagram, and shows before/after captures when the change is visible in a user
interface.

## Hard rules

- Never open a pull request without its originating issue. Reference that issue with
  the repository's convention (`Refs #N` for related work, `Fixes #N` to close it).
- Summarize the actual diff, including the specs it implements and any acceptance
  criterion it does not meet. Never describe behavior the diff does not contain.
- One diagram covers the primary flow, component, or state the change affects. The
  diagram replaces prose; never repeat in text what it already shows.
- When the change touches UI, attach a before and an after capture of the same view
  and state. If you cannot capture it, say the captures are missing; never describe a
  screenshot you did not take.
- Keep the description as short as a hand-written one: summary, diagram, captures. If
  a paragraph only restates the diagram or the diff, delete it.
- Never include secrets, private data, or notes that are not public. Context from an
  ODD task document or project memory stays private and only informs the summary.

## Workflow

1. Read the originating issue and, when the repository uses it, the ODD task document
   up to its `## Log`: its `## Specs` are the intent the description must match.
2. Read the diff and list the affected flows, components, or states before writing;
   that list decides whether the diagram is a flow, a component map, or a state chart.
3. Consult project memory (for example Engram) only for accepted decisions about this
   issue; use them to get the summary right, never copy private notes into the
   description.
4. Write the summary in a few lines: what changed and why, referencing the issue and
   the specs it covers.
5. Draw one Mermaid diagram of the affected flow, components, or states. Keep only the
   nodes a reviewer needs and drop unchanged context.
6. Capture before and after when the change is visible; paste both under one short
   heading.
7. Read the result as a reviewer who has not opened the diff, then delete every line
   the issue, the diagram, or the captures already say.

## Review checklist

- Does a reviewer know what changed and why without opening the diff?
- Does the diagram show only what the change affects?
- Are before/after captures present exactly when the change is visible?
- Is the description as short as the equivalent hand-written one?
- Is every claim traceable to the diff, a capture, or the issue?
