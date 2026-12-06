# P0133 - Release the second borrowed identity join before printing an append

- Date: 2026-12-06 UTC
- Task: T011
- Parent checkpoint: `02207c8be8641e6367c34714fceb8d0a712670c4` (P0132)
- Commit lookup: exact `Pass-ID: P0133` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

`Console.Write(target += joinedTwice(source));` and its `Console.WriteLine`
counterpart left the original second join live until program shutdown. The
statement emitter now applies the existing factory proof for one enclosing join.
The append evaluates the factory call once, reads the target after argument
evaluation, installs the concatenation, and releases the original second join
before printing. The target and caller backing remain readable.

The [Dream fixture](../../tests/basics/memory/owned_second_identity_join_console.dr)
and [Go regression](../../codex/go/indexed_strings_test.go) check both writers,
target replacement during argument evaluation, continued target and backing use,
and null inputs. Module-entry compilation imports the factories. The dedicated
fixture replaces the printed-append control in the P0131 fixture. The older
fixture still checks fallback emission for a `for` update and a third join. See
the [Console append rule](../../docs/development/string-ownership.md#console-output-of-appends-with-a-second-join-from-an-identity-call-p0133).

## Validation

- The active schedule uses the existing local checkout. Its clean attached branch
  matched fetched P0132 and `git ls-remote`. Both
  [P0132 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47626710071)
  passed at the exact parent SHA.
- On the unchanged compiler, both new Go cases failed on the printed-append
  emission (0.772s). An isolated audit matched the expected output but measured
  73 releases and 16 live allocations after 16 printed appends per mode (5.181s).
- Zig 0.17.1 and re2c 3.0 built the unchanged and patched Windows compilers with
  `zig build --summary all` (15/15 steps each).
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^(second_borrowed_identity_join_(console|initializer|operand)|borrowed_identity_join_console)$' .`
  passed all four cases in both compilation modes (9.192s). The two new checked
  Console programs released 20 allocations each, left zero live before shutdown,
  and cross-linked for Linux. The checked and normally linked binaries matched
  all seven expected lines.
- `zig build test` discovered **221** entries. **203 passed**, **18 skipped**,
  and zero failed or errored (57.76s). All 220 prior outcomes matched P0132 by
  status, expected and actual output, and reported error text. The new fixture
  matched seven lines. Report `test_results_20261206_070204_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (207.714s, `-count=1`).
  Its `TestCompiler_AppendedStrings` group passed all 134 subtests (94.16s).
- `python codex/python/owned_result_audit.py` passed all **186** probes
  (198.013s). The two new probes measured 89 releases and zero live
  allocations after 16 printed appends per mode. All 184 prior measurements
  matched P0132.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.047s).
- Go formatting, 14 changed local links and anchors, 133 indexed pass records,
  staged diff review, and `git diff --check` passed. Logs are in `build/P0133-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Appends of the borrowed identity result itself or a third join over it
retain ordinary emission in printed arguments. Appends of the second join in
wrapper arguments and return expressions remain open alongside general expression
ownership, async, and exception unwinding.

Verify P0133 publication and both exact-commit CI jobs. Then audit
`show(target += joinedTwice(source));` for proven wrappers of either Console
writer. Check that the original join is released before the wrapper receives
the installed value and that the target and caller backing remain readable in
ordinary and module-entry compilation.
