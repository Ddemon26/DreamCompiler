# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0127 - adopt a second borrowed identity join in complete assignments**.
- Record: [P0127](passes/P0127-adopt-second-identity-join-in-assignments.md).
- Parent checkpoint: `6653ae790e90b5f318733b305acb3e765f2cd7c9` (P0126).
- Resolve this pass commit by its exact `Pass-ID: P0127` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0126 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47416536960)
passed. P0127 adopts the second join in complete assignments to an owned
scalar string. The call finishes before assignment releases the current
target and installs the original join.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0127 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit standalone `joinedTwice(source);` calls that discard the second join.
   Check immediate release of the original join and continued use of caller
   backing in ordinary and module-entry code.
3. Deeper joins of this shape, general expression and argument ownership,
   async, and exception unwinding remain open.
