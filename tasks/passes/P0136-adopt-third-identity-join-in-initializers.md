# P0136 - Adopt a third borrowed identity join in scalar initializers

- Date: 2026-12-07 UTC
- Task: T011
- Parent checkpoint: `1f621d743b607fe978a6c22752ac3edc721247c4` (P0135)
- Commit lookup: exact `Pass-ID: P0136` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A direct scalar declaration copied the allocation from `joinedThrice(source)`,
leaving the original third join live until shutdown. Its two-statement factory
already released the second join via the P0135 return path, and the inner
factory released the first join. The declaration emitter now permits two
enclosing returned appends in the existing identity-call factory proof. The
destination takes ownership of the original third join and releases it at
scope exit. The caller's backing stays live and the arguments evaluate once.

The [Dream fixture](../../tests/basics/memory/owned_call_initializer.dr)
checks the third join's contents and reads the caller's backing after scope exit. The
[Go regression](../../codex/go/owned_call_initializer_test.go) and
[C harness](../../codex/c/owned_call_initializer_harness.c) check generated C,
original pointer identity, once-only evaluation, exact lifetime counts,
and null input. The module-entry case imports the factories. See the
[initializer rule](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-third-join-from-an-identity-call-p0136).

## Validation

- The clean, attached checkout matched the fetched parent. Both
  [P0135 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47733771303)
  passed at that SHA.
- The new ordinary and module-entry lifetime checks failed against the
  unchanged compiler (6.090s). The C harness caught release of a copy while
  the original join was still live. The baseline allocation probe matched
  output and measured 97 releases and 16 live joins after 16 initializations
  in each mode (2.358s for both).
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compilers
  with `zig build --summary all` (15/15 each). The Linux cross-build passed
  15/15 with `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- `go test -count=1 -v -run '^TestCompiler_OwnedCallInitializer$' .` from
  `codex/go` passed all 88 subtests (8.186s). In each mode the harness ran
  10,000 scoped third-join declarations and one null-input declaration. Each call created
  three seed copies and three joins and released all six allocations.
  Each checked program also cross-linked for Linux.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (77.77s). The extended fixture matched 21 lines.
  All 222 other outcomes matched P0135 by status, expected and actual output,
  and error text. Report `test_results_20261207_010607_windows.json`.
- The Windows Go quick protocol from `codex/go`,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`,
  passed all **43** groups (228.383s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **192** probes
  (230.029s). The new probes measured 97 releases and zero live allocations
  after 16 declarations in each mode, down from 16 live joins on the baseline.
  All 190 prior release and live counts matched P0135.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.051s).
- Go formatting, 12 changed local links and anchors, all 136 indexed pass
  records, staged diff review, and `git diff --check` passed. Logs are in
  `build/P0136-*.log`.

## Limits and handoff

The declaration proof stops at the third join over an identity call.
Conditional initializers still copy their results. This pass covers direct
scalar declarations. Other consumers, general expression ownership, async,
and exception unwinding remain open. Eighteen unannotated Dream entries
remain skipped. Local execution used Windows. The Linux cross-build and
cross-link qualify compilation only.

Verify P0136 publication and both exact-commit CI jobs, then audit complete
assignment of the third join to an owned scalar string. Verify release of the
current destination after argument evaluation and survival of independent
caller backing in ordinary and module-entry compilation.
