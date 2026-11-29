# P0104 - Release four returned appends in a direct append return

- Date: 2026-11-29 UTC
- Task: T011
- Parent checkpoint: `8f36bd32fdc217d14a7af20b3e9bdaa66ff1824f` (P0103)
- Commit lookup: exact `Pass-ID: P0104` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (text += fourth());`, the original fourth join stayed registered
until shutdown. A direct append return from a synchronous string function with
an owned scalar local outside exception regions now uses the existing
four-append factory proof. The factory and its arguments evaluate once. The
append reads the local after argument evaluation, installs the concatenation,
and releases the original fourth join. The caller receives the concatenation.

The [Dream fixture](../../tests/basics/memory/owned_fourth_join_append_return.dr)
replaces the destination during argument evaluation and prints a counter
argument once. It exercises both paths of an unbraced conditional return and
uses the returned string in the caller. The
[Go regression](../../codex/go/indexed_strings_test.go) checks emitted C, live
allocations, and exact output with ordinary and imported factories. Borrowed
operands and calls beyond the four-append proof retain ordinary emission. The
existing three-append regression now expects its fourth join to be consumed.
See the [direct append return rule](../../docs/development/string-ownership.md#direct-append-returns-with-four-returned-appends-p0104).

## Validation

- The active schedule uses the existing local checkout. The clean attached
  branch and fetched remote matched. Both
  [P0103 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46214643772)
  passed at the exact parent SHA.
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compiler in
  15/15 steps each. The Linux cross-build passed 15/15 steps with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- On P0103, two isolated probes of eight direct append returns measured 72
  releases and 16 live joins per mode (4.920s). The live joins comprised eight
  fourth operands and eight fifth results. The baseline emitted the
  non-consuming append helper.
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(fourth_join_return|triple_join_return|nested_join_return|owned_factory_return|fourth_join_wrapper_append)$' .`
  passed (10.680s). The new fixture checked 26 releases at reference count one
  and five expected live strings in each mode. Checked and regularly linked
  Windows binaries matched exact output. Checked harnesses cross-linked for
  Linux.
- `zig build test` discovered 202 Windows entries. **184 passed**, **18 skipped**,
  and zero failed or errored (52.43s). Report `test_results_20261129_010138_windows.json`.
  The new fixture matched all six output lines. All 201 previous entries
  matched P0103's statuses, outputs, and skip or error messages.
- The Windows Go quick protocol passed all **43** groups (167.054s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **128** probes (131.644s).
  Eight returns per mode made 80 releases and left the eight fifth results live.
  No fourth joins remained live. All 126 previous measurements matched P0103.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.046s).
- Go formatting, 16 changed local links and anchors, 104 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0104-*.log`.

## Limits and handoff

The five-append result still falls outside the caller adoption proof. Broader
expression and argument ownership, async, and exception unwinding remain open.
Eighteen unannotated Dream entries remain skipped. Native Linux execution is
tracked in CI.

Verify publication and both exact-commit CI jobs, then measure whether a second
owned scalar local stays live across a direct append return. Use a factory
argument that reads the second local, and check its lifetime through operand
evaluation and the concatenation's lifetime in the caller.
