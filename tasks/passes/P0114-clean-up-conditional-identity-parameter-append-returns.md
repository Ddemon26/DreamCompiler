# P0114 - Clean up locals when a conditional identity call borrows a parameter

- Date: 2026-12-01 UTC
- Task: T011
- Parent checkpoint: `9943d50fd738098f678a665aea465acd3b04463e` (P0113)
- Commit lookup: exact `Pass-ID: P0114` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

P0113 kept other owned locals live when a conditional append called an identity
function with an unchanged scalar string parameter. The return emitter now
accepts that argument when the whole-body parameter proof and the single-return
callee proof both pass. In a synchronous direct return outside exception
regions, the append copies the selected operand before releasing the old
destination. The return then releases the other visible owned locals in reverse
declaration order, preserving the caller's backing and the new join.

The [Dream fixture](../../tests/basics/memory/conditional_identity_parameter_append_return_cleanup.dr)
checks the caller's owned argument after repeated use, a null parameter, nested
branch evaluation, and both selections of the rebound-parameter control. The
[Go regression](../../codex/go/indexed_strings_test.go) checks emitted cleanup
order, runtime output, and allocation lifetimes with a local or imported
identity callee. See the
[ownership rule](../../docs/development/string-ownership.md#identity-call-leaves-that-borrow-string-parameters-p0114).

## Validation

- The existing attached checkout was clean and matched the approved remote
  P0113 SHA. Both [P0113 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46666455173)
  passed at that exact SHA on Windows and Ubuntu. The active schedule uses this
  local checkout.
- The parent Windows build passed 15/15 steps. The new focused Go case failed
  against P0113 in both modes on the assertion that cleanup runs before the
  return. The assertion passed with the updated compiler.
- Zig 0.17.1 and re2c 3.0 built the Windows compiler in 15/15 steps.
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps. Local execution was on Windows.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^(borrowed_append_return_cleanup|conditional_parameter_append_return_cleanup|conditional_identity_append_return_cleanup|conditional_identity_parameter_append_return_cleanup)$' .`
  passed four cases in both modes (7.943s). Each new checked program made 12
  releases and had seven live allocations before shutdown, including five joins
  and two retained rebound locals. Native and checked runs matched all six
  expected lines. The Linux checked harnesses cross-linked.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.045s).
- `zig build test` discovered 212 Windows entries. **194 passed**, **18 skipped**,
  and zero failed or errored (48.78s). Report
  `test_results_20261201_130102_windows.json`. All 211 previous outcomes matched
  P0113, including expected and actual output and error or skip details. The
  new fixture matched its six expected lines.
- The Windows Go quick protocol passed all **43** groups (162.669s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **148** probes (128.69s).
  Each new probe released eight old destinations and eight spare locals. The
  caller read its backing after each append and released it at scope exit,
  leaving eight returned joins live. All 146 prior measurements matched P0113.
- Go formatting, 12 added local links and anchors, all 114 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0114-*.log`.

## Limits and handoff

The directly appended identity call borrowing a parameter outside a
conditional, caller adoption of these joins, member leaves, general expression
and argument ownership, async, and exception unwinding remain open. Eighteen
unannotated Dream entries remain skipped. Hosted CI tracks native Linux
execution for P0114.

Verify publication and both exact-commit CI jobs, then qualify a directly
appended identity call borrowing an unchanged scalar string parameter outside
a conditional. Check caller backing and a rebound control in both modes.
