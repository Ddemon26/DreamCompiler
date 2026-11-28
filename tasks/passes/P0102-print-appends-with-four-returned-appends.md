# P0102 - Release four returned appends before printing an append

- Date: 2026-11-28 UTC
- Task: T011
- Parent checkpoint: `b306636e2dd4ca9ccd390b2a818e2117bd5743be` (P0101)
- Commit lookup: exact `Pass-ID: P0102` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `Console.Write(text += fourth());` and `Console.WriteLine(text += fourth());`,
the factory's original fourth join stayed live until shutdown. Both writers
now use the existing four-append proof. The append evaluates the factory and
its arguments once, reads the current destination, installs the concatenation,
and releases the original fourth join before the writer reads the new value.
The destination keeps that value after printing.

The [Dream fixture](../../tests/basics/memory/owned_fourth_join_append_console.dr)
replaces the destination during argument evaluation, checks each increment, and
reads and appends to the destinations after printing. The
[Go regression](../../codex/go/indexed_strings_test.go) checks exact output and
generated C for ordinary and imported calls, borrowed self-append, and the
five-append fallback. The existing Go argument-context check now requires the
fourth join to be consumed in direct Console output and still checks ordinary
append emission for the fourth join passed to a wrapper. See the
[Console append rule](../../docs/development/string-ownership.md#console-output-of-appends-with-four-returned-appends-p0102).

## Validation

- The active local schedule uses the existing checkout. The clean, attached branch
  matched the fetched remote. Both [P0101 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46153526292)
  passed at the verified parent SHA.
- Zig 0.17.1 and re2c 3.0 built the unchanged and patched Windows compilers in
  15/15 steps each. The Linux cross-build passed 15/15 steps with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- The new focused Go check failed on missing ownership emission in both modes
  on P0101 (1.230s). Four isolated baseline probes measured 80 releases and
  eight live joins after eight appends per writer and mode (11.400s).
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(fourth_join_console_append|triple_join_console_append)$' .`
  passed (5.458s). For the new case, both modes checked 27 live releases at
  reference count one and an empty registry before shutdown. Checked and regularly
  linked Windows binaries matched exact output. The checked harnesses cross-linked
  for Linux.
- `zig build test` discovered 200 Windows entries. **182 passed**, **18 skipped**,
  and zero failed or errored (84.37s). Report `test_results_20261128_130315_windows.json`.
  The new Console append fixture matched exact output. All 199 previous entries
  matched P0101's statuses, outputs, and diagnostic or skip messages.
- The first Windows Go quick run (318.573s) found the old direct Console
  emission assertion in `TestCompiler_OwnedCallArgument` in both compilation
  modes. After updating that assertion, all **43** groups passed (259.461s,
  `-count=1`) with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **122** probes
  (225.992s). Eight appends per writer and mode made 88 releases and left zero
  fourth joins live. All 118 prior measurements matched P0101.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.053s).
- Go formatting, 16 changed local links and anchors, all 102 pass index
  entries, diff review, and `git diff --check` passed. Logs are in `build/P0102-*.log`.

## Limits and handoff

Borrowed and conditional operands and calls beyond the four-append proof use
ordinary append emission. The regression inspects five-append emission without
running the five-append call. General expression and argument ownership, async,
and exception unwinding remain open. Eighteen unannotated Dream entries remain
skipped. Native Linux execution is tracked in CI.

Verify publication and both exact-commit CI jobs. Then measure retention in
`view(text += fourth());` for proven wrappers around both Console writers. Check
exact output, once-only argument evaluation, and destination lifetime after the
wrapper returns in ordinary and imported calls.
