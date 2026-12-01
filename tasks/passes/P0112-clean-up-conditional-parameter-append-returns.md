# P0112 - Append conditional borrowed string parameters

- Date: 2026-12-01 UTC
- Task: T011
- Parent checkpoint: `f989ac0bbf8d931b08010073357594630b7c817b` (P0111)
- Commit lookup: exact `Pass-ID: P0112` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

P0111 emitted C pointer `+=` when a conditional append operand could select a
scalar string parameter. The expression emitter now uses the scalar append
helper when the leaves are string literals, owned scalar string locals, or
scalar string parameter values in a synchronous function.

A synchronous direct return outside exception regions checks the whole body
for each parameter leaf before qualifying local cleanup. The return saves the
installed join, releases the other visible owned scalar string locals in reverse
declaration order, and returns the join. A rebound parameter still uses the
append helper, with conservative cleanup of the other locals.

The [Dream fixture](../../tests/basics/memory/conditional_parameter_append_return_cleanup.dr)
checks reached conditions, a non-null caller argument, a null argument, local
and literal leaves, both sides of a rebound parameter control, and an ordinary
append statement. The [Go regression](../../codex/go/indexed_strings_test.go)
checks generated C, exact output, and allocation lifetime in ordinary and
module-entry compilation. The
[allocation audit](../../codex/python/owned_result_audit.py) repeats the
parameter and literal branches with the same caller backing. See the
[ownership rule](../../docs/development/string-ownership.md#borrowed-parameter-conditional-operands-in-string-appends-p0112).

## Validation

- The attached local checkout was clean and matched the published P0111 SHA.
  Both [P0111 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46559138897)
  passed at that exact SHA on Ubuntu and Windows. The schedule uses the existing
  local checkout.
- The parent Windows build passed 15/15 steps. The parent emitted pointer
  `+=` in the qualified return, rebound control, and ordinary append
  statement. Native compilation exited 1 with three C operand errors in each
  compilation mode.
- Zig 0.17.1 and re2c 3.0 built the updated native Windows compiler in 15/15 steps.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/conditional_parameter_append_return_cleanup$' .`
  passed in both modes (5.888s). Each checked program made 17 releases and
  had eight live allocations before shutdown, including the six returned joins
  and two retained locals in the rebound controls. The checked and normal
  Windows executions matched eight lines of exact output. Both checked harnesses
  cross-linked for Linux. The initial assertion put the rebound assignment and
  return in a single C fragment, across a generated line directive. Checking the
  two statements individually retained the required assignment and
  return-before-cleanup assertions.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.137s).
- `zig build test` discovered 210 Windows entries. **192 passed**, **18 skipped**,
  and zero failed or errored (102.75s). Report
  `test_results_20261201_011107_windows.json`. All 209 prior outcomes matched
  P0111, including expected and actual output and error or skip details. The new
  fixture matched its eight expected lines.
- The Windows Go quick protocol passed all **43** groups (263.399s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **144** probes
  (165.783s). In eight calls per mode, the append released eight old destinations
  and the return released eight spare locals. The caller read its backing after
  each append and released it on scope exit. All eight joins survived. All 142
  prior allocation measurements matched P0111.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all` passed
  15/15 steps. Local execution was on Windows.
- Go formatting, 16 changed local links and anchors, all 112 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0112-*.log`.

## Limits and handoff

Call and member leaves, caller adoption of returned joins, general expression
and argument ownership, async, and exception unwinding remain open.
Eighteen unannotated Dream entries remain skipped. Hosted CI tracks native
Linux execution for P0112.

Verify publication and both exact-commit CI jobs. Then qualify a conditional
append leaf that calls a proven synchronous string identity function with an
owned scalar string local. Check backing through concatenation and include an
unproven-callee control.
