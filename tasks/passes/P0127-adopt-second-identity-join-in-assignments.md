# P0127 - Adopt a second borrowed identity join in complete assignments

- Date: 2026-12-05 UTC
- Task: T011
- Parent checkpoint: `6653ae790e90b5f318733b305acb3e765f2cd7c9` (P0126)
- Commit lookup: exact `Pass-ID: P0127` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete assignment copied the join returned by a factory that appended a
P0116 factory's result. The outer factory released the first join, but the
original second join stayed live after the target's copy was released.
Complete assignment now applies the P0126 proof and uses the existing
replacement sequence. It finishes evaluating the call, releases the
target's current backing, and installs the original second join. A nested
argument assignment can replace the target before this sequence releases it.

The [Dream fixture](../../tests/basics/memory/owned_call_assignment.dr),
[Go regression](../../codex/go/owned_call_assignment_test.go), and
[checked harness](../../codex/c/owned_call_assignment_harness.c) track
the original allocation and release order with self-input, a nested target
assignment, and independent or null caller backing. The module-entry
regression imports both factories. See the
[ownership rule](../../docs/development/string-ownership.md#complete-assignments-that-adopt-a-second-join-from-an-identity-call-p0127).

## Validation

- The active schedule uses the approved local directory. The checkout started
  clean and attached, and the fetched branch matched the parent SHA. Both
  [P0126 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47416536960)
  passed at that SHA. Fetch and the Zig-based checks used approved access
  after restricted GitHub DNS and Zig SDK access failed.
- The lifetime regression failed at the release-order assertion in both modes
  on the unchanged compiler (Go package time 5.196s). An isolated baseline
  audit verified the emitted copy and measured 81 releases and 16 live
  allocations after 16 assignments in each mode (1.871s).
- With Zig 0.17.1 and re2c 3.0, both native `zig build --summary all` runs
  and `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_OwnedCall(Assignment|Initializer)$' .` passed all 132
  subtests (44 assignment, 88 initializer, 9.890s). Each assignment mode
  verified six joins and 14 releases per probe over 10,000 dynamic backing
  calls and one null call. The dynamic backing stayed live across all calls.
  Both checked assignment programs cross-linked for Linux, and both Windows
  checked and normally linked programs matched 11 output lines.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (56.26s). The assignment fixture matched 11
  lines and all 217 other outcomes matched P0126 in status, expected and
  actual output, and reported reason. Report
  `test_results_20261204_190153_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (188.119s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **174** probes
  (172.618s). Each new probe measured 81 releases and zero live allocations
  after 16 assignments. All 172 earlier measurements matched P0126.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.046s).
- Go formatting, 16 changed local link references, 127 pass index records,
  staged diff review, and `git diff --check` passed. Logs are in
  `build/P0127-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Assignments inside other expressions or in `for` updates, borrowed
targets, and factories with a third join over the identity call use fallback
emission. General expression and argument ownership, async, and exception
unwinding remain open.

Verify P0127 publication and both exact-commit CI jobs. Then audit standalone
`joinedTwice(source);` calls for release of the second join before the next
statement and continued use of caller backing in both compilation modes.
