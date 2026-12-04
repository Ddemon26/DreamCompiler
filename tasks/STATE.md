# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0124 - release borrowed identity joins in Console wrapper appends**.
- Record: [P0124](passes/P0124-release-borrowed-identity-joins-in-wrapper-appends.md).
- Parent checkpoint: `1dcd1d28189f049fda9e1349593f9b529b8b4430` (P0123).
- Resolve this pass commit by its exact `Pass-ID: P0124` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0123 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47250221069)
passed. P0124 releases the original factory join before a proven wrapper for
either Console writer receives the concatenation. The append reads the target
after the factory's arguments evaluate, and the target owns the printed value.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0124 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit `return (target += joined(source));` for an owned scalar local `target`
   in a synchronous string function. Check release of the original join, once-only
   argument evaluation, and caller use of the returned value in both compilation modes.
3. Nested factory joins of this shape, general expression and argument ownership,
   async, and exception unwinding remain open.
