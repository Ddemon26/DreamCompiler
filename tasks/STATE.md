# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0121 - release borrowed identity joins after complete appends**.
- Record: [P0121](passes/P0121-release-borrowed-identity-append-operands.md).
- Parent checkpoint: `6f22373b8c2380b946569e39582fab9bde4f39ae` (P0120).
- Resolve this pass commit by its exact `Pass-ID: P0121` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0120 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47064780292)
passed. P0121 releases the original factory join after a complete scalar append
installs its concatenation. The append reads the target after the factory's
arguments evaluate, and independent caller backing stays live.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0121 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit `string snapshot = (target += joined(source));` using the same factory
   proof. Check the post-argument target, release of the factory join, and the
   independence of the snapshot and target in both modes.
3. General expression and argument ownership, async, and exception unwinding remain open.
