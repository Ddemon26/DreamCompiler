# P0113 - Release locals after conditional identity-call appends

- Date: 2026-12-01 UTC
- Task: T011
- Parent checkpoint: `7b72c34ebc3b9597fd85c7323a09e61f9c32338b` (P0112)
- Commit lookup: exact `Pass-ID: P0113` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

P0112 emitted C pointer `+=` when a conditional append operand selected
the result of a synchronous string call. The expression emitter now uses the
scalar append helper when the call resolves to a synchronous string function.
The selected call supplies its value once, and concatenation copies from that
value before releasing the old destination.

A synchronous direct return outside exception regions also qualifies each call
leaf for local cleanup when its callee returns its sole scalar string parameter
directly and the argument is a named owned scalar string local. The return saves
the join and releases the other visible owned scalar string locals in reverse
declaration order. A callee outside the proof keeps conservative return cleanup.

The [Dream fixture](../../tests/basics/memory/conditional_identity_append_return_cleanup.dr)
exercises separate backing, conditional self-append, a literal leaf, an
ordinary append statement, and both paths of the unproven-callee control. The
[Go regression](../../codex/go/indexed_strings_test.go) uses local functions in
ordinary compilation and imported functions in module-entry compilation. It
checks emitted evaluation and cleanup order, exact output, and live allocations.
The [allocation audit](../../codex/python/owned_result_audit.py) alternates the
separate and self-append identity leaves. See the
[ownership rule](../../docs/development/string-ownership.md#borrowed-identity-call-leaves-in-string-appends-p0113).

## Validation

- The existing attached checkout was clean and matched the approved remote
  P0112 SHA. Both [P0112 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46605925626)
  passed at that exact SHA on Windows and Ubuntu. The active schedule uses this
  local checkout.
- The parent Windows build passed 15/15 steps. In ordinary and module-entry
  compilation, the parent emitted pointer `+=` for the qualified return,
  unproven-callee control, and ordinary append statement. Native compilation
  exited 1 with three C operand errors in each mode.
- Zig 0.17.1 and re2c 3.0 built the updated Windows compiler in 15/15 steps.
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps. Local execution was on Windows.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^(borrowed_append_return_cleanup|conditional_identity_append_return_cleanup)$' .`
  passed both cases in both modes (6.062s). Each new checked program made 13
  releases and had seven live allocations before shutdown, including five
  returned joins and two locals from the conservative controls. Checked and
  normal Windows executions matched all six expected lines. Both checked
  harnesses cross-linked for Linux.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.052s).
- `zig build test` discovered 211 Windows entries. **193 passed**, **18 skipped**,
  and zero failed or errored (75.21s). Report
  `test_results_20261201_071111_windows.json`. All 210 prior outcomes matched
  P0112, including expected and actual output and error or skip details.
  The new fixture matched its six expected lines.
- The Windows Go quick protocol passed all **43** groups (260.013s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **146** probes
  (282.429s). Each new probe released eight old destinations and eight suffix
  locals across eight calls, while all eight returned joins remained live.
  All 144 prior allocation measurements matched P0112.
- Go formatting, 14 added local links and anchors, all 113 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0113-*.log`.

## Limits and handoff

Caller adoption of these returned joins, call leaves borrowing a parameter,
member leaves, general expression and argument ownership, async, and exception
unwinding remain open. Eighteen unannotated Dream entries remain skipped.
Hosted CI tracks native Linux execution for P0113.

Verify publication and both exact-commit CI jobs. Then qualify a conditional
identity-call leaf borrowing an unchanged scalar string parameter of the
append function. Check the original caller's backing and include a
rebound-parameter control.
