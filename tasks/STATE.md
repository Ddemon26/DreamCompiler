# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0122 - release borrowed identity joins in snapshot initializers**.
- Record: [P0122](passes/P0122-release-borrowed-identity-snapshot-operands.md).
- Parent checkpoint: `f79f474d61fdcff70c41adee125edabb23c66a91` (P0121).
- Resolve this pass commit by its exact `Pass-ID: P0122` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0121 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47125354023)
passed. P0122 releases the original factory join in a scalar snapshot
initializer. The append reads the target after the factory's
arguments evaluate, and the snapshot and target own separate storage.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0122 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit `Console.Write(target += joined(source));` and its `WriteLine`
   counterpart. Check release of the factory join, once-only argument evaluation,
   and continued use of the updated target in both compilation modes.
3. General expression and argument ownership, async, and exception unwinding remain open.
