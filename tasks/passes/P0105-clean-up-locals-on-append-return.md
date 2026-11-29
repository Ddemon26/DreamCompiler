# P0105 - Clean up other owned strings on a direct append return

- Date: 2026-11-29 UTC
- Task: T011
- Parent checkpoint: `fe715c669170ac49f68e88d607e01052fbe52056` (P0104)
- Commit lookup: exact `Pass-ID: P0105` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (text += fourth(prefix));`, the second owned local `prefix` stayed
registered until shutdown. For the existing proven-factory return path, the C
emitter now saves the result of the append and then releases other visible
owned scalar string locals. The factory can read `prefix` while it is live.
The destination retains the installed concatenation for the caller.

The [Dream fixture](../../tests/basics/memory/owned_append_return_cleanup.dr)
checks an unbraced conditional return and its untaken path, a once-only factory
argument, and caller use of the string. The
[Go regression](../../codex/go/indexed_strings_test.go) checks C emission order,
live allocations and exact runtime output with ordinary and imported
factories. The [allocation audit](../../codex/python/owned_result_audit.py)
isolates the additional local in eight appends per mode.
See the [cleanup rule](../../docs/development/string-ownership.md#other-owned-locals-in-a-direct-append-return-p0105).

## Validation

- The active schedule points to the existing local checkout. Fetch confirmed
  the clean attached checkout matched the approved branch. The
  [P0104 Windows and Ubuntu CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46241139309)
  passed at the exact parent SHA.
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compiler in
  15/15 steps each. The initial sandboxed Zig invocation could not access the
  installation directory. The approved toolchain invocation succeeded.
- P0104 emitted the consuming append as a direct return without releasing the
  second local. In each of two probes, eight calls recorded 80 releases and
  16 live allocations (eight second locals and eight concatenations, 5.533s
  total).
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(append_return_local_cleanup|fourth_join_return|triple_join_return|nested_join_return|owned_factory_return|returned_join_return)$' .`
  passed (14.843s). The new case checked 14 releases and two live returned
  strings per mode. Checked and normally linked Windows binaries matched
  exact output. Both checked harnesses also cross-linked for Linux.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.049s).
- `zig build test` discovered 203 Windows entries. **185 passed**,
  **18 skipped**, and zero failed or errored (57.60s). Report
  `test_results_20261129_070325_windows.json`. The new fixture matched all
  three output lines. All 202 previous entries matched P0104's outcomes,
  outputs, and skip or error messages.
- The Linux cross-build passed 15/15 steps with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- The Windows Go quick protocol passed all **43** groups (189.371s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **130** probes
  (147.217s). In eight returns per mode, releases rose from 80 to 88 and live
  allocations fell from 16 to eight. The eight remaining allocations were the
  caller's concatenations. All 128 previous measurements matched P0104.
- Go formatting, 12 changed local links and anchors, 105 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0105-*.log`.

## Limits and handoff

The cleanup applies to visible owned scalar strings on the proven factory
append path. Borrowed operands, calls beyond the proof, and exception and async
paths are outside this cleanup rule. Caller adoption of a fifth join remains
outside the proof. Eighteen unannotated Dream entries remain skipped. Native
Linux execution is tracked in CI.

Verify publication and both exact-commit CI jobs, then measure the lifetime of
the second local in `return (text += borrowed(prefix));`. Check that the
backing string stays live through concatenation and that the caller can use the
result after cleanup.
