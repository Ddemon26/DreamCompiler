# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0125 - release borrowed identity joins in direct append returns**.
- Record: [P0125](passes/P0125-release-borrowed-identity-joins-in-append-returns.md).
- Parent checkpoint: `135eea7212ba4bc2cdb394fadebb8458512f985c` (P0124).
- Resolve this pass commit by its exact `Pass-ID: P0125` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0124 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47294938061)
passed. P0125 releases the original factory join in a directly returned
append. The append reads the target after argument evaluation, and the
concatenation survives cleanup of other owned locals.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0125 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit a direct scalar initializer whose factory returns the append of a
   P0116 factory result. Check whether the initializer can adopt the second
   join, while the first join is released and caller backing survives in both
   compilation modes.
3. Nested factory joins of this shape, general expression and argument ownership,
   async, and exception unwinding remain open.
