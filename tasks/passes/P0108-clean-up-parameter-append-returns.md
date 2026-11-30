# P0108 - Clean up owned locals after appending a borrowed parameter on return

- Date: 2026-11-30 UTC
- Task: T011
- Parent checkpoint: `c303ad64e47decc8f6510b565ca7e49af4e0b801` (P0107)
- Commit lookup: exact `Pass-ID: P0108` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (text += source);`, an unchanged borrowed scalar string parameter
caused the C emitter to skip early return cleanup. The emitter now applies the
existing parameter proof to the append operand. The append reads the caller's
argument and replaces the owned destination. Return cleanup releases the other
visible owned scalar string locals, and the caller can use both the saved join
and the original argument after the return.

The [Dream fixture](../../tests/basics/memory/borrowed_parameter_append_return_cleanup.dr)
checks an unbraced conditional return, its other branch, a null operand, and a
rebound parameter. The [Go regression](../../codex/go/indexed_strings_test.go)
checks emitted C, allocation lifetime, and exact output in ordinary and
module-entry compilation. The [allocation audit](../../codex/python/owned_result_audit.py)
isolates eight appends per mode. See the
[borrowed parameter operand rule](../../docs/development/string-ownership.md#borrowed-parameters-in-a-direct-append-return-p0108).

## Validation

- Fetch confirmed the attached, clean checkout matched the approved branch.
  The schedule already used the existing local checkout. Both
  [P0107 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46339529375)
  passed at the exact parent SHA on Windows and Ubuntu.
- The P0107 compiler emitted a plain append return. Eight calls per mode
  recorded nine releases, including the caller's argument, and left 16 live
  allocations. The eight spares and eight returned joins remained live in
  each mode (two probes, 4.925s).
- Zig 0.17.1 and re2c 3.0 built the updated Windows compiler in 15/15 steps.
  The Linux cross-build passed 15/15 with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- Nine focused subtests of `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(borrowed_parameter_append_return_cleanup|named_local_append_return_cleanup|borrowed_append_return_cleanup|append_return_local_cleanup|fourth_join_return|triple_join_return|nested_join_return|owned_factory_return|returned_join_return)$' .`
  passed (18.878s, from `codex/go`). The new case checked seven releases and
  five live allocations per mode. Four return values and the retained local in
  the rebound control accounted for all five. Checked and normally linked
  Windows binaries matched exact output. Checked harnesses cross-linked for
  Linux. The first focused run found that source line directives separated two
  expected C statements. The rerun checked both statements individually and
  preserved the contiguous check for the rebound return and its cleanup.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.050s).
- `zig build test` discovered 206 Windows entries. **188 passed**, **18 skipped**,
  and zero failed or errored (55.56s). Report
  `test_results_20261130_010629_windows.json`. All 205 previous entries matched
  P0107 in status, output, and skip or error messages. The new fixture matched
  all six output lines.
- The Windows Go quick protocol passed all **43** groups (176.260s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **136** probes
  (137.224s). Eight calls per mode made 17 releases, up from nine at P0107.
  Live allocations fell from 16 to eight in each mode. The eight spares were
  released, the caller reused its borrowed argument, and all eight returned
  joins survived. All 134 previous measurements matched P0107.
- Go formatting, 13 changed local links and anchors, all 108 pass index
  entries, diff review, and `git diff --check` passed. Logs are in
  `build/P0108-*.log`.

## Limits and handoff

The proof covers unchanged borrowed scalar string parameters in synchronous
functions outside exception regions. It releases visible owned scalar string
locals and preserves the destination's join. Rebound parameters retain the
existing handling. Caller adoption of this join, general expression ownership,
async, and exception unwinding remain open. Eighteen unannotated Dream entries
remain skipped. Native Linux execution is tracked in CI.

Verify publication and both exact-commit CI jobs, then measure cleanup of a
separate owned local in `return (text += "suffix");`. Check that the caller
can still use the returned join after cleanup.
