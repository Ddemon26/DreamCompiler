# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0118 - release borrowed identity append joins after standalone calls**.
- Record: [P0118](passes/P0118-discard-borrowed-identity-appends.md).
- Parent checkpoint: `21e7f03b23b1c82d8ae41f5a8b1cf370194b23d3` (P0117).
- Resolve this pass commit by its exact `Pass-ID: P0118` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0117 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46899773149)
passed. P0118 releases the original join immediately after a standalone call
when the callee appends an identity call on an unchanged string parameter.
The caller's original backing stays live.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0118 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit direct `Console.Write` and `Console.WriteLine` of the same qualified
   result. Check output, release after printing, and survival of caller backing
   in both compilation modes.
3. General expression and argument ownership, async, and exception unwinding remain open.
