# P0116 - Adopt borrowed identity append joins in scalar initializers

- Date: 2026-12-02 UTC
- Task: T011
- Parent checkpoint: `8051675d711a918cf2559ce81788cbdaaf2d46c8` (P0115)
- Commit lookup: exact `Pass-ID: P0116` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A scalar initializer copied the join returned by `return (text += borrowed(source));`
and left the original allocation live until shutdown. The initializer now
adopts the original join when a synchronous free function declares one mutable
owned string and directly returns the append to that local. The resolved identity
call must return its sole scalar string parameter, and its argument must name an
unchanged scalar string parameter of the enclosing function. The caller keeps
its backing and the declaration releases the join at scope exit.

The compiler shares the identity-function check with return cleanup. The existing
factory shape and destination checks still apply, including shadowing checks.
The extension is available to direct scalar initializers. Conditional declarations,
other consumers, and nested factory appends keep their prior ownership rules.
See the [ownership contract](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-join-from-an-identity-call-p0116).

## Validation

- The clean attached checkout matched the fetched P0115 SHA. Both [P0115 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46793285377)
  passed at that exact SHA on Windows and Ubuntu. The active schedule uses this
  local checkout.
- P0115 built on Windows in 15/15 steps. With the new regression, the checked
  harness reported a copy released while the original join was live in both
  compilation modes. During P0116 validation, the harness initially mistook
  the old destination for the new join when null contributed empty text. The
  harness now tracks both by address and still requires release of the exact join.
- Zig 0.17.1 and re2c 3.0 built the Windows compiler and cross-built Linux with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
  Each build passed 15/15 steps. New Linux executables were cross-linked locally.
- From `codex/go`, `go test -count=1 -v -run '^TestCompiler_OwnedCallInitializer$' .`
  passed 86 subtests (5.059s). Ordinary and module-entry runs, including an
  imported join function, each checked 10,000 repetitions with live caller
  backing plus one null call. The checked harness verified exact join identity,
  release counts and zero surviving joins. The expanded
  [Dream fixture](../../tests/basics/memory/owned_call_initializer.dr) adds three
  output lines covering once-only argument evaluation and backing after scope exit.
  Rebound parameters, non-identity calls, conditional initializers, assignment,
  discard and Console consumption retain their previous emission.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.041s).
- `zig build test` discovered 213 entries on Windows. **195 passed**, **18 skipped**,
  and zero failed or errored (48.54s). Report
  `test_results_20261202_011142_windows.json`. All 212 other entries matched
  P0115's outcomes. The expanded fixture matched 17 lines of exact output.
- The Windows Go quick protocol passed all **43** groups (162.038s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **152** probes
  (128.088s). In each mode the new probe released eight old destinations,
  eight adopted joins, and two caller inputs, leaving zero live allocations
  before shutdown. All 150 previous measurements matched P0115.
- Go formatting, 11 added local links and anchors, all 116 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0116-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local execution was on Windows.
Nested borrowed-append adoption, other consumers, member leaves, general expression
and argument ownership, async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs, then audit complete assignment
to an owned scalar string from the same function. Check the original join's
identity and an argument backed by the assignment destination in both modes.
