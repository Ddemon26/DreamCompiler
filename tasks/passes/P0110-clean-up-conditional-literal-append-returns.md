# P0110 - Clean up owned locals after a literal-only conditional append on return

- Date: 2026-11-30 UTC
- Task: T011
- Parent checkpoint: `0fd3d6b47fb2d2095a7074d84c90de1127e81484` (P0109)
- Commit lookup: exact `Pass-ID: P0110` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

The parent compiler emitted C `+=` in
`return (text += (flag ? "one" : "two"));`. The host compiler rejected the
pointer operands. The C expression emitter now recognizes conditional operands
whose value branches all end in string literals and passes the selected literal
to the scalar append helper. A synchronous direct append return outside exception
regions saves the join, releases the other visible owned scalar string locals in
reverse declaration order, and returns the join. Both paths use the existing
literal-result proof.

The [Dream fixture](../../tests/basics/memory/conditional_literal_append_return_cleanup.dr)
uses trace output to check that each reached condition runs once. It covers all
three leaves of a nested conditional, reads owned locals in the conditions,
checks caller use of the joins, and uses a literal-only conditional in a regular
append statement. The [Go regression](../../codex/go/indexed_strings_test.go)
checks emitted C, exact output, and allocation lifetime in ordinary and
module-entry compilation. The [allocation audit](../../codex/python/owned_result_audit.py)
isolates eight alternating calls per mode. See the
[conditional operand rule](../../docs/development/string-ownership.md#literal-only-conditional-operands-in-string-appends-p0110).

## Validation

- The fetched ref matched the attached, clean local checkout. The active
  schedule pointed to that checkout. Both
  [P0109 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46436158380)
  passed at the exact parent SHA on Windows and Ubuntu.
- Before the change, ordinary and module-entry compilation both exited 1.
  The emitted `return (text += (first ? "one" : "two"));` failed native C
  compilation with `invalid operands to binary expression ('const char *' and
  'char *')`. Runtime allocation measurements for this operand begin with P0110.
- Zig 0.17.1 and re2c 3.0 built Windows and cross-built `x86_64-linux-gnu` in
  15/15 steps each using approved installed toolchain access.
- `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/return' .` from
  `codex/go` passed all 15 selected subtests (32.139s). In each mode, the new
  case checked 11 releases and kept all three original joins live. Checked and
  normally linked Windows binaries matched exact output. The checked harnesses
  cross-linked for Linux.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.042s).
- `zig build test` discovered 208 Windows entries. **190 passed**, **18 skipped**,
  and zero failed or errored (54.27s). Report
  `test_results_20261130_130511_windows.json`. All 207 previous entries matched
  P0109 in status, output, and skip or error details. The new fixture matched
  all three output lines.
- The Windows Go quick protocol passed all **43** groups (187.207s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **140** probes
  (143.589s). Eight calls per mode made 16 releases, including all eight
  spare locals and all eight old destinations. All eight returned joins stayed
  live for callers. All 138 previous measurements matched P0109.
- Go formatting, 12 changed local links and anchors, all 110 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0110-*.log`.

## Limits and handoff

The operand proof covers string literal leaves, including nested conditionals.
Cleanup covers other visible owned scalar string locals in synchronous returns
outside exception regions. Conditional nonliteral leaves, caller adoption of
literal-only conditional append results, general expression and argument
ownership, async, and exception unwinding remain open. Eighteen unannotated
Dream entries remain skipped. Native Linux verification is tracked in hosted CI.

Verify publication and both exact-commit CI jobs, then qualify direct append
returns whose conditional operand may select a named owned scalar string local
or a literal. Check condition evaluation, the operand's lifetime through the
append, and conditional self-append.
