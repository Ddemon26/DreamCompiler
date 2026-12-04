# P0126 - Adopt a second borrowed identity join in scalar initializers

- Date: 2026-12-04 UTC
- Task: T011
- Parent checkpoint: `ec09b6e88c5851e8cf0d11db89c91aa8987f5088` (P0125)
- Commit lookup: exact `Pass-ID: P0126` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A direct scalar declaration copied the join returned by a factory that
appended a P0116 factory's result. The first join was released during the outer
append, and the second join stayed live after the initializer's copy was
released. The declaration proof now accepts one enclosing returned join above
the identity-call append. The outer factory uses the existing P0125 return
path to release the first join, and the declaration owns the original second
join until its normal cleanup.

The [Dream fixture](../../tests/basics/memory/owned_call_initializer.dr),
[Go regression](../../codex/go/owned_call_initializer_test.go), and
[checked harness](../../codex/c/owned_call_initializer_harness.c) cover
const and mutable declarations, once-only argument evaluation, null backing,
and continued use of caller backing. The module-entry regression imports both
factories. See the [ownership rule](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-second-join-from-an-identity-call-p0126).

## Validation

- The active schedule uses the local checkout, which started clean and attached
  at the approved remote tip. Both
  [P0125 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47351781879)
  passed at the exact parent. Fetch used approved network access after restricted
  DNS resolution failed.
- The new lifetime regression failed in both modes on the unchanged compiler
  (6.429s). Generated C copied the second join and the harness detected release
  of the copy while the original was live. An isolated audit measured 65
  releases and 16 live allocations after 16 declarations in each mode (2.800s).
- With Zig 0.17.1 and re2c 3.0, `zig build --summary all` passed 15/15 steps on
  both baseline and patched Windows builds. The Linux cross-build passed 15/15
  with `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- From `codex/go`, `go test -count=1 -v -run '^TestCompiler_OwnedCallInitializer$' .`
  passed all 88 subtests (7.326s). Each compilation mode checked original
  pointer cleanup over 10,000 calls with dynamic backing and one with null
  backing. The harness verified four releases per call and caller backing as
  the only live allocation between calls. Both instrumented programs
  cross-linked for Linux and matched 19 output lines on Windows, as did the
  normally linked programs. Emission checks covered a third join, a
  conditional initializer, assignment, discard, and Console output.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (61.31s). The extended fixture matched 19 output
  lines in `test_results_20261204_130730_windows.json`. The other 217 entries
  matched P0125 in status, expected and actual output, and skip reason.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (201.456s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **172** probes
  (165.969s). Each new probe measured 65 releases and zero live allocations
  after 16 declarations. All 170 earlier measurements matched P0125.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.051s).
- Go formatting, 15 changed local link references, 126 pass index records,
  staged diff review, and `git diff --check` passed. Logs are in `build/P0126-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. The proof covers direct scalar initializers and one enclosing
returned join over the identity-call append. General expression and argument
ownership, deeper joins of this shape, async, and exception unwinding remain open.

Verify both exact-commit CI jobs for P0126 after publication, then audit complete
assignment to an owned scalar string from the same two-join factory. Check
adoption, old-target release after RHS evaluation, and caller backing in both modes.
