# Current project handoff

- Integration branch: `codex/compiler-stabilization` on public `Ddemon26/DreamCompiler`.
- Current pass: **P0115 - clean up locals when a directly appended identity call borrows a parameter**.
- Record: [P0115](passes/P0115-clean-up-identity-parameter-append-returns.md).
- Parent checkpoint: `ce05050fe8a3e0d729e87714e6a18e6cb2d32f80` (P0114).
- Resolve this pass commit by its exact `Pass-ID: P0115` trailer.
- Delivery requires push and matching `git ls-remote`.

Both [P0114 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46733977176)
passed. P0115 extends the identity-call proof to an operand outside a conditional.
An unchanged scalar string parameter qualifies the synchronous return to release
other owned string locals after concatenation, preserving the caller's backing.
A rebound parameter keeps conservative cleanup.
See the [measured tests](MostRecentTestResults.md).
Eighteen unannotated Dream entries remain skipped.

Next invocation:

1. Verify P0115 publication and both exact-commit CI jobs. Repair any failed baseline.
2. Audit scalar initializers that could adopt a join returned by
   `return (text += borrowed(source));`. Start with a synchronous function
   whose body declares only the destination before returning. Check allocation
   identity, the caller's backing, and controls in both compilation modes.
3. General expression and argument ownership, async, and exception unwinding remain open.
