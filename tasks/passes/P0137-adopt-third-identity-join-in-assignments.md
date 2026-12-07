# P0137 - Adopt a third borrowed identity join in complete assignments

- Date: 2026-12-07 UTC
- Task: T011
- Parent checkpoint: `3d79d6b1e4403d46680e8b213759fd503da66c04` (P0136)
- Commit lookup: exact `Pass-ID: P0137` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete scalar assignment copied the result of `joinedThrice(source)` and
left the original third join live until shutdown. The statement emitter now
accepts the same factory proof as the P0136 declaration path. The factory
releases its first and second joins. The assignment evaluates the call once
into the existing temporary, releases the current destination, and installs
the original third join. If an argument replaces the destination, the outer
assignment releases that replacement only after the call has finished.

The [Dream fixture](../../tests/basics/memory/owned_call_assignment.dr),
[Go checks](../../codex/go/owned_call_assignment_test.go), and
[C harness](../../codex/c/owned_call_assignment_harness.c) verify contents,
original-pointer release order, exact allocation counts, once-only argument
evaluation, and independent caller backing. The module-entry case imports
the factories. See the
[assignment rule](../../docs/development/string-ownership.md#complete-assignments-that-adopt-a-third-join-from-an-identity-call-p0137).

## Validation

- The local schedule pointed to the existing checkout. The clean, attached
  checkout matched the fetched parent. Both
  [P0136 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47778529720)
  passed at that SHA.
- The two new lifetime cases failed against the unmodified P0136 compiler at
  the original-join release-order assertion (12.474s). The baseline allocation
  audit measured 113 releases and 16 live third joins after 16 assignments
  in each mode (2.538s).
- `go test -count=1 -v -run '^TestCompiler_OwnedCallAssignment$' .` from
  `codex/go` passed all 50 subtests (5.646s). The instrumented program ran
  10,000 iterations with independent caller backing and one null-input
  iteration per mode. Each iteration made three assignments and
  released all 20 local allocations. The checked programs cross-linked for
  Linux, and the checked and normally linked executables matched 13 output lines.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (75.41s). The assignment fixture matched 13 lines.
  All 222 other outcomes matched P0136 by status, expected and actual output,
  and error text. Report `test_results_20261207_070045_windows.json`.
- The first Windows Go quick run failed two initializer-suite subtests
  (232.721s) that expected the previous complete-assignment copy. They now
  require the generated temporary and post-call release. The standalone and
  conditional-initializer expectations stayed in place. Both focused
  `TestCompiler_OwnedCallInitializer/other_consumers` subtests passed (0.634s).
- The Windows Go quick protocol rerun from `codex/go`,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`,
  passed all **43** groups (240.275s, `-count=1`).
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.046s).
- `python codex/python/owned_result_audit.py` passed all **194** probes
  (247.138s). The two new probes measured 113 releases and zero live joins
  after 16 assignments per mode. All 192 previous release and live counts
  matched P0136.
- Zig 0.17.1 and re2c 3.0 passed 15/15 steps for both
  `zig build --summary all` and
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- Go formatting, 15 changed local links and anchors, all 137 indexed pass
  records, staged diff review, and `git diff --check` passed. Logs are in
  `build/P0137-*.log`.

## Limits and handoff

The change covers complete assignments to owned scalar strings. For-header
updates, assignments inside expressions, borrowed destinations, and factories
returning a fourth join over the identity call keep their existing emission.
General expression and argument ownership, async, and exception unwinding
remain open. Local runtime checks used Windows. The Linux cross-build and
cross-links qualify compilation only. Eighteen Dream entries are still skipped
because they lack test annotations.

Verify P0137 publication and both exact-commit CI jobs, then audit release of
the original third join after a standalone call. Check once-only argument
evaluation and caller backing in ordinary and module-entry compilation.
