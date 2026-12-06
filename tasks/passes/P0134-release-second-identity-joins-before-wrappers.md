# P0134 - Release the second borrowed identity join before a Console wrapper call

- Date: 2026-12-06 UTC
- Task: T011
- Parent checkpoint: `4c62dca3560c09b3672f2deffef92cf675d48761` (P0133)
- Commit lookup: exact `Pass-ID: P0134` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

`view(target += joinedTwice(source));` left the factory's original second join
live until program shutdown. For a proven wrapper of either Console writer, the
statement emitter now applies the same factory proof as direct Console output.
The factory and its arguments run once. The append reads the current target,
installs the concatenation, and releases the original second join before the
wrapper receives the installed value.

The [Dream fixture](../../tests/basics/memory/owned_second_identity_join_wrapper.dr)
and [Go regression](../../codex/go/indexed_strings_test.go) check both writers,
replacement of the target during argument evaluation, continued use of the target
and caller backing, and null inputs. The module-entry case imports both wrappers
and factories. Generated C checks cover ordinary emission for a borrowed operand,
a third join of this shape, and a wrapper with an extra statement. See the
[wrapper append rule](../../docs/development/string-ownership.md#console-wrapper-append-arguments-with-a-second-join-from-an-identity-call-p0134).

## Validation

- The active schedule uses the existing local checkout. The clean attached
  branch matched fetched P0133, and both
  [P0133 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47659180303)
  passed at the exact parent SHA.
- On the unchanged compiler, both new Go subtests failed on the generated
  wrapper argument (0.762s). An isolated baseline allocation audit matched the
  expected output and measured 73 releases and 16 live allocations after 16
  wrapped appends per mode (4.848s).
- Zig 0.17.1 and re2c 3.0 built the unchanged and patched Windows compilers with
  `zig build --summary all` (15/15 steps each).
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^(second_borrowed_identity_join_(wrapper_append|console)|borrowed_identity_join_wrapper_append)$' .`
  passed three cases in both compilation modes (6.556s). Both new cases checked
  20 releases and zero live allocations before shutdown. The checked programs
  cross-linked for Linux. Both the checked and normally linked Windows programs
  produced all seven expected lines.
- `zig build test` discovered **222** entries. **204 passed**, **18 skipped**,
  and zero failed or errored (56.83s). All 221 prior outcomes matched P0133 by
  status, expected and actual output, and reported error text. The new fixture
  matched seven lines. Report
  `test_results_20261206_130344_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (218.680s, `-count=1`).
  Its `TestCompiler_AppendedStrings` group passed all 137 subtests (102.82s).
- `python codex/python/owned_result_audit.py` passed all **188** probes
  (193.695s). The two new probes measured 89 releases and zero live allocations
  after 16 wrapped appends per mode. All 186 prior measurements matched P0133.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.042s).
- Go formatting, 14 changed local links and anchors, 134 indexed pass records,
  staged diff review, and `git diff --check` passed. Logs are in `build/P0134-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Deeper joins of this shape, unproven wrappers, general expression
ownership, async, and exception unwinding remain open.

Verify P0134 publication and both exact-commit CI jobs. Then audit
`return (target += joinedTwice(source));` in a synchronous string function.
Check consumption of the original second join, cleanup of other locals, and
survival of the returned concatenation and caller backing in ordinary and
module-entry compilation.
