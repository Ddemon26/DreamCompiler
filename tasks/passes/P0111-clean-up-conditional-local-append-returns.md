# P0111 - Clean up owned locals after a conditional append on return

- Date: 2026-12-01 UTC
- Task: T011
- Parent checkpoint: `b5ac4d37518ef0870e47ab267c547b908756d946` (P0110)
- Commit lookup: exact `Pass-ID: P0111` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

The P0110 emitter generated C pointer `+=` when a conditional append operand
could select a directly named owned scalar string local. The expression emitter
now uses the scalar append helper when all conditional leaves are string literals
or owned scalar string bindings. The direct return path uses the same proof. It
saves the installed join and releases the other visible owned scalar string
locals in reverse declaration order in synchronous string functions outside
exception regions. The helper copies from the selected operand before releasing
the old destination, including when the selected operand is the destination.

The [Dream fixture](../../tests/basics/memory/conditional_local_append_return_cleanup.dr)
traces each reached condition, including a read from the inner owned local.
It covers a separate owned operand, conditional self-append, a literal, and a
regular append statement with an owned operand. The
[Go regression](../../codex/go/indexed_strings_test.go) checks emitted C, exact
output, and allocation lifetime in ordinary and module-entry compilation. The
[allocation audit](../../codex/python/owned_result_audit.py) alternates separate
and self operands across eight calls per mode. See the
[ownership rule](../../docs/development/string-ownership.md#owned-local-conditional-operands-in-string-appends-p0111).

## Validation

- The fetched branch matched the attached, clean checkout. The active schedule
  uses that local directory. Both
  [P0110 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46503419630)
  passed at the parent SHA on Windows and Ubuntu.
- The parent compiler exited 1 in ordinary and module-entry builds. Emitted C
  used pointer `+=` at both the return and the ordinary append statement. Zig
  reported `invalid operands to binary expression ('const char *' and 'const char *')`
  at both sites in each mode.
- The native Windows build and `zig build -Dtarget=x86_64-linux-gnu --prefix
  build/linux` passed 15/15 steps each with Zig 0.17.1 and re2c 3.0.
- `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/return' .` from
  `codex/go` passed all 16 selected subtests (37.090s). The new regression checked
  12 releases and three live return values per mode. Checked and normally linked
  Windows binaries matched exact output, and both checked harnesses cross-linked
  for Linux.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.068s).
- `zig build test` discovered 209 Windows entries. **191 passed**, **18 skipped**,
  and zero failed or errored (54.77s). Report
  `test_results_20261130_190422_windows.json`. All 208 previous outcomes matched
  P0110, including exact output and error or skip details. The new fixture
  matched its three expected lines.
- The Windows Go quick protocol passed all **43** groups (192.122s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **142** probes
  (150.744s). Eight calls per mode made 16 releases, including all eight separate
  operands and all eight old destinations. All eight joins stayed live for their
  callers. All 140 prior allocation measurements matched P0110.
- Go formatting, 13 changed local links and anchors, all 111 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0111-*.log`.

## Limits and handoff

Conditional leaves that are borrowed parameters, member reads, calls, or other
expressions remain outside this append rule. Caller adoption of these returned
joins, general expression and argument ownership, async, and exception
unwinding remain open. Eighteen unannotated Dream entries remain skipped.
Native Linux execution for P0111 is tracked in hosted CI.

Verify publication and both exact-commit CI jobs, then qualify conditional
append operands with unchanged borrowed scalar string parameter leaves. Check
that caller backing survives and include a rebound-parameter control.
