# P0140 - Release a third borrowed identity join after proven Console wrappers

- Date: 2026-12-08 UTC
- Task: T011
- Parent checkpoint: `4502641496ba93a6532ce0de75820c895a3df722` (P0139)
- Commit lookup: exact `Pass-ID: P0140` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete call to a proven Console wrapper left the original third join
live until shutdown. The statement emitter applies the existing
[third-join factory proof](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-third-join-from-an-identity-call-p0136)
when the factory is the complete argument to the wrapper. The caller
evaluates the factory once, passes the original join, and releases it when
the wrapper returns. The factory releases both intermediate joins.

The [Dream fixture](../../tests/basics/memory/owned_call_argument.dr),
[Go checks](../../codex/go/owned_call_argument_test.go), and
[C harness](../../codex/c/owned_call_argument_harness.c) cover both writer
wrappers, once-only arguments, live caller backing, and null input. The
module-entry case imports both factories and wrappers. Controls cover
same-spelled functions in separate modules, a forwarding wrapper, a
conditional argument, an append argument, and a fourth join.
See the [wrapper rule](../../docs/development/string-ownership.md#console-wrappers-for-a-third-join-from-an-identity-call-p0140).

## Validation

- The clean, attached checkout matched the fetched parent. Both
  [P0139 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47969405091)
  passed at that SHA.
- Against P0139 the new generated-C assertions found both wrapper releases
  missing, and both lifetime runs failed at the next read of caller backing
  (12.531s Go package time). Baseline allocation probes measured 81 releases
  and 16 live joins after 16 wrapper calls per mode (2.320s).
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .`
  passed 147 subtests (19.337s). In each mode the checked C harness tested
  both wrappers and both direct writers in 10,000 iterations with dynamic
  backing and one with null input. The checked programs cross-linked for
  Linux. The normally linked and checked programs matched 37 output lines
  per mode.
- `zig build test` discovered 223 entries. **205 passed**, **18 skipped**,
  and zero failed or errored (78.73s). The argument fixture added three
  output lines and changed the final call count from two to four. All 222
  other outcomes matched P0139 by status, expected and actual output, and
  error text. Report `test_results_20261208_010034_windows.json`.
- From `codex/go`, the Windows Go quick protocol,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`,
  passed all **43** groups (240.654s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed **200** probes (250.951s).
  In each mode the new probe measured 97 releases and zero live joins after
  16 wrapper calls. All 198 earlier measurements matched P0139.
- Zig 0.17.1 and re2c 3.0 passed 15/15 steps for `zig build --summary all`
  and `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.037s).
- Go formatting, 18 changed local links and anchors, all 140 indexed pass
  records, staged diff review, and `git diff --check` passed. Logs are in
  `build/P0140-*.log`.

## Limits and handoff

The wrapper proof still requires a synchronous free function whose only
statement prints its scalar string parameter. Other argument contexts and
a fourth join over a borrowed identity call are outside this pass. General
expression and argument ownership, async, and exception unwinding remain open.
Local runtime checks used Windows. The Linux target was cross-built and the
checked programs cross-linked. Eighteen Dream entries remain skipped because
they lack test annotations.

Verify P0140 publication and both exact-commit CI jobs. Then audit a complete
append of the third join to an owned scalar string. Check that the append
reads the post-argument destination, installs the combined string before
releasing the operand, and preserves independent backing in both compilation
modes.
