# P0132 - Release the second borrowed identity join in a snapshot initializer

- Date: 2026-12-06 UTC
- Task: T011
- Parent checkpoint: `a8eab09c64ff1ad150cd6feed461274fc571d81b` (P0131)
- Commit lookup: exact `Pass-ID: P0132` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `string snapshot = (target += joinedTwice(source));`, the original second
join stayed live until program shutdown. The scalar declaration emitter now
uses the same factory proof as the complete append statement. The append
evaluates the factory once, uses the target after argument evaluation, and
releases the original operand after installing the concatenation. The
declaration then copies the installed value into independent storage.

The [Dream fixture](../../tests/basics/memory/owned_second_identity_join_initializer.dr)
and [Go regressions](../../codex/go/indexed_strings_test.go) cover ordinary and
imported factories, once-only argument evaluation with target replacement,
const snapshots, `for`-header cleanup, and null input. The snapshot survives
target replacement and the target survives snapshot cleanup. The existing
P0131 fixture now leaves snapshot coverage to this dedicated test. Its printed
append, `for` update, and third-join controls remain in place. See the
[ownership rule](../../docs/development/string-ownership.md#snapshot-initializers-with-a-second-join-from-an-identity-call-p0132).

## Validation

- The active cron uses the existing local checkout. The clean attached branch
  matched fetched P0131 and `git ls-remote`. Both
  [P0131 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47597072263)
  passed at the exact parent SHA.
- On the unchanged compiler, the two new Go cases failed on the snapshot
  emission (0.712s). An isolated audit matched the expected output but recorded
  113 releases and 16 live allocations after 16 snapshots per mode (4.691s).
- Zig 0.17.1 and re2c 3.0 built the unchanged and patched Windows compilers
  with `zig build --summary all` (15/15 steps each).
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^second_borrowed_identity_join_(initializer|operand)$' .`
  passed both snapshot and complete-append cases in both modes (4.535s).
  The checked snapshot programs cross-linked for Linux and reported 80,022
  releases and zero live allocations before shutdown after 10,000 repeated
  snapshots and the additional cases per mode. The checked and normally
  linked snapshot programs matched all eight expected lines.
- `zig build test` discovered **220** entries. **202 passed**, **18 skipped**,
  and zero failed or errored (57.04s). The new fixture matched eight output
  lines. All 219 prior outcomes matched P0131 by status, expected and actual
  output, and reported error text. Report
  `test_results_20261206_010553_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (196.337s,
  `-count=1`). Its `TestCompiler_AppendedStrings` group
  passed all 131 subtests, including 86 compilation-mode checks (87.65s).
- `python codex/python/owned_result_audit.py` passed all **184** probes
  (178.471s). The two new probes measured 129 releases and zero live
  allocations after 16 snapshots per mode. All 182 earlier measurements
  matched P0131.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.045s).
- Go formatting, 14 changed local links and anchors, 132 indexed pass
  records, staged diff review, and `git diff --check` passed. Logs are in
  `build/P0132-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Snapshot initializers using a borrowed identity result or a third
join over that identity call use ordinary append emission. Appends of the
second join in Console arguments, wrapper arguments, and return expressions
remain open alongside general expression ownership, async, and exception
unwinding.

Verify P0132 publication and both exact-commit CI jobs. Then audit
`Console.Write(target += joinedTwice(source));` and the corresponding
`Console.WriteLine` call. Check release before output and continued use of
the target and caller backing in ordinary and module-entry compilation.
