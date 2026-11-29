# P0103 - Release four returned appends before a Console wrapper

- Date: 2026-11-29 UTC
- Task: T011
- Parent checkpoint: `0ac24bc0bd31d63db5299192a494c5f303837a46` (P0102)
- Commit lookup: exact `Pass-ID: P0103` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `view(text += fourth());`, the original fourth join stayed registered until
shutdown. A complete call to a proven wrapper for either Console writer now
uses the existing four-append factory proof. The append evaluates the factory
and its arguments once, reads the current destination, installs the concatenation,
and releases the original fourth join before the wrapper runs. The destination
keeps the value after printing.

The [Dream fixture](../../tests/basics/memory/owned_fourth_join_append_wrapper.dr)
replaces both destinations during argument evaluation, checks each increment,
and uses the destinations after returning from the wrappers. The
[Go regression](../../codex/go/indexed_strings_test.go) checks emitted C,
allocation lifetimes and exact output in ordinary code and with imported
factories and wrappers. Its fallback cases cover borrowed self-append, a wrapper
with an extra statement, and a fifth returned append. The existing Go ownership
context check now expects the fourth join to be consumed in a proven wrapper's
append argument. See the
[wrapper append rule](../../docs/development/string-ownership.md#console-wrapper-append-arguments-with-four-returned-appends-p0103).

## Validation

- The active schedule uses the existing local checkout. The clean, attached
  branch matched the fetched remote. Both [P0102 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46185640061)
  passed on the exact parent SHA.
- Zig 0.17.1 and re2c 3.0 built the unchanged and patched Windows compiler in
  15/15 steps each. The Linux cross-build passed 15/15 steps with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- The new Go regression failed on P0102 in both modes because the consuming
  helper call was absent (0.940s). Four isolated baseline probes measured 80
  releases and eight live joins after eight appends per writer and mode (8.340s).
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(fourth_join_wrapper_append|triple_join_wrapper_append|fourth_join_console_append)$' .`
  passed (8.363s). The new fixture checked 37 releases per mode at reference
  count one, with only the extra-statement wrapper's operand live before shutdown.
  Checked and regularly linked Windows binaries matched exact output. The checked
  harnesses cross-linked for Linux. The focused `TestCompiler_OwnedCallArgument`
  checks also passed (3.401s, `-count=1`).
- `zig build test` discovered 201 Windows entries. **183 passed**, **18 skipped**,
  and zero failed or errored (59.41s). Report `test_results_20261128_190457_windows.json`.
  The new wrapper fixture matched all ten output lines. All 200 previous entries
  matched P0102's statuses, outputs, and skip or error messages.
- The Windows Go quick protocol passed all **43** groups (208.462s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **126** probes (151.04s).
  Eight appends per writer and mode made 88 releases and left zero fourth joins
  live. All 122 prior measurements matched P0102.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.050s).
- Go formatting, 19 changed local links and anchors, all 103 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0103-*.log`.

## Limits and handoff

Borrowed and conditional operands, calls beyond the four-append proof, and
unproven wrappers use ordinary append emission. The fifth-append call is
checked in generated C only. General expression and argument ownership, async,
and exception unwinding remain open. Eighteen unannotated Dream entries remain
skipped. Native Linux execution is tracked in CI.

Verify publication and both exact-commit CI jobs. Then measure fourth-join
retention in `return (text += fourth());` for an owned scalar local in a
synchronous function outside exception regions. Check once-only arguments,
the local after argument side effects, and the returned concatenation's lifetime
in the caller with ordinary and imported factory calls.
