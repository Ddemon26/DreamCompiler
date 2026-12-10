# P0147 — Adopt a fourth borrowed identity join in complete assignments

- Date: 2026-12-10 UTC
- Task: T011
- Parent checkpoint: `3c38165be78e757d7a9888dc4c7ba10b6e59bae7` (P0146)
- Commit lookup: exact `Pass-ID: P0147` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete scalar assignment copied the result of `joinedFourTimes(source)`
and left the original join live until shutdown. The assignment emitter now
accepts the same proof as direct scalar initialization. The enclosing returns
release the three intermediate joins. The assignment evaluates the right-hand
side into a temporary, releases the current destination, then installs the
original fourth join. This order covers arguments that read or replace the
destination. Independent caller backing stays live through destination cleanup.

The [Dream fixture](../../tests/basics/memory/owned_call_assignment.dr),
[Go checks](../../codex/go/owned_call_assignment_test.go), and
[C harness](../../codex/c/owned_call_assignment_harness.c) exercise ordinary
and imported-module calls. See the
[assignment rule](../../docs/development/string-ownership.md#complete-assignments-that-adopt-a-fourth-join-from-an-identity-call-p0147).

## Validation

- The clean, attached checkout matched fetched P0146. Both
  [P0146 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48395039592)
  passed at the exact parent SHA.
- Both baseline Go lifetime checks failed the fourth-join release-order
  assertion (5.580s, `-count=1`). Both baseline allocation probes matched
  output and measured 145 releases and 16 live joins after 16 assignments
  per mode (1.835s).
- With the patch, `go test -count=1 -json -run '^TestCompiler_OwnedCall(Assignment|Initializer)$' .`
  passed 56 assignment and 88 initializer subtests (11.13s total).
  The assignment harness checked 10,000 iterations with caller backing and
  a null-input iteration per mode. Each iteration checked 14 copies, 12
  joins, 26 releases, release order, and once-only argument evaluation.
  Both programs cross-linked for Linux.
- The two focused allocation probes passed (1.779s), each with 145 releases
  and zero live allocations after 16 assignments. The audit invocation
  selected `fourth_identity_parameter_join_assignment` from `CASES`.
- `zig build test` discovered 228 entries, with 210 passes, 18 skips, and
  zero failures or errors (58.61s). The extended assignment fixture matched
  15 output lines. All 227 other outcomes matched P0146 in status, expected
  and actual output, and error text. Report `test_results_20261209_190521_windows.json`.
- Baseline and patched `zig build --summary all` and the patched
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps with Zig 0.17.1 and re2c 3.0.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.039s).
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups (236.892s, `-count=1`).
- Go formatting, 17 local link and anchor checks, all 147 indexed pass
  records, staged diff review, and `git diff --check` passed.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Linux cross-compilation and cross-linking verify compilation and
linkage. Fifth joins, assignment expressions, `for` updates, and borrowed
targets retain their ordinary emission. Broader expression and argument
ownership, async, and exception unwinding remain open.

Verify publication and native CI, then audit standalone calls that discard
a fourth join over a borrowed identity result. Check once-only argument
evaluation, immediate release of the original join, and survival of caller backing.
