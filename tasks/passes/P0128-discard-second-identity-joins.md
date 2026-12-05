# P0128 - Release a second borrowed identity join after a standalone call

- Date: 2026-12-05 UTC
- Task: T011
- Parent checkpoint: `8cd922d35559dae3fddbfc5cc7805280f540d022` (P0127)
- Commit lookup: exact `Pass-ID: P0128` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A standalone call to a factory that appended a P0116 factory result left
the second join live until shutdown. The statement now uses the P0126 proof
and the existing direct release. The outer factory consumes the original
first join, and the caller releases the original second join after the call
returns. The caller's backing remains readable in the next statement.

The [Dream fixture](../../tests/basics/memory/owned_call_discard.dr),
[Go regression](../../codex/go/owned_call_discard_test.go), and
[checked harness](../../codex/c/owned_call_discard_harness.c) cover once-only
argument effects and original-pointer release order with dynamic and null
input. The module-entry test imports both factories. The initializer matrix
now expects a release in its existing standalone control and still checks
its surrounding assignment, Console and conditional expression behavior.
See the [ownership rule](../../docs/development/string-ownership.md#standalone-calls-that-discard-a-second-join-from-an-identity-call-p0128).

## Validation

- The active schedule uses the approved local directory. The checkout started
  clean and attached, and the fetched branch matched the parent SHA. Both
  [P0127 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47465769566)
  passed at that SHA. Fetch and Zig-based checks used approved access after
  restricted GitHub DNS and Zig SDK access failed.
- The unchanged compiler failed both the generated release check and the
  assertion at the next statement in ordinary and module-entry mode (4.887s
  Go package time). The separate baseline allocation audit measured 49
  releases and 16 live allocations after 16 calls in each mode (1.813s).
- With Zig 0.17.1 and re2c 3.0, the unchanged and patched Windows builds passed
  15/15 steps each. `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux
  --summary all` also passed 15/15 steps.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_OwnedCall(Discard|Assignment|Initializer)$' .` passed all 136
  subtests (10.625s). Both discard modes checked 10,000 dynamic input calls
  and one null input call, including both original joins at reference count
  one and the caller backing at the next statement. Both checked programs
  cross-linked for Linux. Checked and normally linked Windows programs
  matched all 11 lines.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (52.44s). The discard fixture matched 11 lines
  and all 217 other outcomes matched P0127 in status, expected and actual
  output, and reported reason. Report `test_results_20261205_010458_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (186.002s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **176** probes
  (161.193s). The two new probes measured 65 releases and zero live
  allocations after 16 calls per mode. All 174 earlier measurements matched P0127.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.044s).
- Go formatting, 15 changed local link references, 128 pass records, staged
  diff review, and `git diff --check` passed. Logs are in `build/P0128-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. A third join over the identity call, `for` headers, conditional
expressions, nested argument uses, and direct Console output of the second
join use fallback emission. General expression ownership, async, and exception
unwinding remain open.

Verify P0128 publication and both exact-commit CI jobs. Then audit direct
`Console.Write` and `Console.WriteLine` output of `joinedTwice(source)` for
release of the original second join after output and continued use of caller
backing in both compilation modes.
