# P0107 - Clean up a named owned operand on a direct append return

- Date: 2026-11-30 UTC
- Task: T011
- Parent checkpoint: `fa37fe06f31ab9e602a47468dcf43b0fee8b77e5` (P0106)
- Commit lookup: exact `Pass-ID: P0107` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (text += prefix);`, the local allocation for `prefix` used to
survive until shutdown. The C emitter now recognizes a directly named owned
scalar string operand. The append reads the source and the destination,
replaces the destination, and saves the installed concatenation. Return
cleanup releases the other visible owned scalar string locals and transfers
the saved join to the caller. A self-append reads the old destination twice
before replacing it.

The [Dream fixture](../../tests/basics/memory/named_local_append_return_cleanup.dr)
checks both branches of an unbraced conditional return, self-append, caller use
of the join, and an append that reads a borrowed parameter. The
[Go regression](../../codex/go/indexed_strings_test.go) checks emitted C,
release and live counts, and exact output in ordinary and module-entry
compilation. The [allocation audit](../../codex/python/owned_result_audit.py)
isolates eight appends per mode. See the
[named operand rule](../../docs/development/string-ownership.md#named-owned-operands-in-a-direct-append-return-p0107).

## Validation

- Fetch confirmed the attached, clean checkout matched the approved branch.
  The schedule already used the existing local checkout. Both
  [P0106 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46305269440)
  passed at the exact parent SHA on Windows and Ubuntu.
- P0106 emitted a plain append return. Eight calls per mode recorded eight
  releases and 16 live allocations, with eight operands and eight returned
  concatenations per mode (two probes, 5.003s).
- Zig 0.17.1 and re2c 3.0 built the updated Windows compiler in 15/15 steps.
  The Linux cross-build passed 15/15 with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- Eight focused subtests of `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(named_local_append_return_cleanup|borrowed_append_return_cleanup|append_return_local_cleanup|fourth_join_return|triple_join_return|nested_join_return|owned_factory_return|returned_join_return)$' .`
  passed (19.786s, from `codex/go`). The new case checked nine releases and
  four live return values per mode. Checked and normally linked Windows
  binaries matched exact output. Checked harnesses cross-linked for Linux.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.044s).
- `zig build test` discovered 205 Windows entries. **187 passed**, **18 skipped**,
  and zero failed or errored (58.30s). Report
  `test_results_20261129_190657_windows.json`. All 204 previous entries matched
  P0106 in status, output, and skip or error messages. The new fixture matched
  all five output lines.
- The Windows Go quick protocol passed all **43** groups (187.797s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **134** probes
  (151.598s). Eight returns per mode made 16 releases, up from eight at P0106.
  Live allocations fell from 16 to eight in each mode, with only the caller's
  joins surviving. All 132 previous measurements matched P0106.
- Go formatting, 11 changed local links and anchors, all 107 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0107-*.log`.

## Limits and handoff

The cleanup proof covers visible owned scalar string locals in synchronous
functions outside exception regions. Appends using a borrowed parameter
directly and caller adoption of this join remain outside the proof. General
expression ownership, async, and exception unwinding remain open. Eighteen
unannotated Dream entries remain skipped. Native Linux execution is tracked in CI.

Verify publication and both exact-commit CI jobs, then measure cleanup of a
separate owned local in `return (text += source);` when `source` is a borrowed
parameter. Check that the caller can still use the argument and returned join.
