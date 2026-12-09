# P0146 — Adopt a fourth borrowed identity join in scalar initializers

- Date: 2026-12-09 UTC
- Task: T011
- Parent checkpoint: `400cd19b1fda747b29bfb306449f9432c0639677` (P0145)
- Commit lookup: exact `Pass-ID: P0146` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A direct scalar declaration copied the result of `joinedFourTimes(source)`,
leaving the original fourth join live until shutdown. The declaration emitter
now proves ownership through three enclosing returned appends. Each outer
factory uses the established return cleanup to consume its operand and
release that intermediate join. The declaration receives the original
fourth join and releases it at scope exit. The source argument is evaluated
once and the identity call leaves caller backing live.

The [Dream fixture](../../tests/basics/memory/owned_call_initializer.dr),
[Go checks](../../codex/go/owned_call_initializer_test.go), and
[C harness](../../codex/c/owned_call_initializer_harness.c) cover exact output,
the original pointer, all three intermediate releases, caller backing, null
input, and argument evaluation in ordinary and imported-module compilation.
The previous fourth-join fallback now tests a fifth join. Separate checks
retain coverage of fourth-join assignment, discard, and conditional emission.
See the [initializer rule](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-fourth-join-from-an-identity-call-p0146).

## Validation

- The clean, attached checkout matched fetched P0145. Both
  [P0145 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48320277472)
  passed at the exact parent SHA.
- Both baseline Go lifetime checks failed on the original-pointer assertion
  (5.792s, `-count=1`). Each released a copy while the original join was
  live. The two baseline allocation probes matched the output and measured
  129 releases and 16 live joins after 16 declarations per mode (2.163s).
- With the patch, `go test -count=1 -v -run '^TestCompiler_OwnedCallInitializer$' .`
  passed all 88 subtests (6.434s). The harness checked 10,000 scoped calls and
  a null-input call in each mode, at four seed copies, four joins, and eight
  releases per call. Both checked programs cross-linked for Linux.
- The two focused allocation probes passed (1.814s). Both measured 129
  releases and zero live allocations after 16 declarations.
- `zig build test` discovered 228 entries, with 210 passes, 18 skips, and
  zero failures or errors (60.52s). The extended fixture matched 23 output
  lines. All 227 other entries matched P0145 in status, expected and actual
  output, and error text. Report `test_results_20261209_130845_windows.json`.
- Baseline and patched `zig build --summary all` and the patched
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps with Zig 0.17.1 and re2c 3.0. The sandboxed baseline
  launch could not locate the installed Zig SDK. Running with normal host
  SDK access resolved it.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.036s).
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups (203.917s, `-count=1`).
- Go formatting, 15 local links and anchors, all 146 indexed pass records,
  staged diff review, and `git diff --check` passed.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. The allocation audit
selected the two P0146 probes. Local runtime checks used Windows. Linux
cross-compilation and cross-linking verify compilation and linkage.
Fifth joins and conditional initializers still take the copy path. Broader
expression and argument ownership, async, and exception unwinding remain open.

Verify publication and native CI. Audit complete assignment of a fourth join
over a borrowed identity result to an owned scalar. Check release of the
current destination after argument evaluation, original-pointer transfer,
and survival of caller backing in both modes.
