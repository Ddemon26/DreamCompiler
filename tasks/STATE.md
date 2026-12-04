# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0126 - adopt a second borrowed identity join in scalar initializers**.
- Record: [P0126](passes/P0126-adopt-second-identity-join-in-initializers.md).
- Parent checkpoint: `ec09b6e88c5851e8cf0d11db89c91aa8987f5088` (P0125).
- Resolve this pass commit by its exact `Pass-ID: P0126` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0125 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47351781879)
passed. P0126 adopts the second join in direct scalar initializers when the
outer factory appends a P0116 factory's result. The outer return releases the
first join, and initializer cleanup releases the second join.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0126 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit complete `target = joinedTwice(source);` for an owned scalar target.
   Check adoption of the second join, old-target release after argument
   evaluation, and independent backing in ordinary and module-entry code.
3. Deeper joins of this shape, general expression and argument ownership,
   async, and exception unwinding remain open.
