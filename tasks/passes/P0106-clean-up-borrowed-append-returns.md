# P0106 - Clean up borrowed local backing on a direct append return

- Date: 2026-11-29 UTC
- Task: T011
- Parent checkpoint: `8fdef379db75973f13556cefcb3c7499f22173fb` (P0105)
- Commit lookup: exact `Pass-ID: P0106` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (text += borrowed(prefix));`, the local backing `prefix` used
to remain live until shutdown. The C emitter recognizes a direct call whose
only statement returns its sole scalar string parameter. It uses the ordinary
append to read the backing string, saves the installed concatenation, releases
the other visible owned scalar string locals, and returns the saved result.
The borrowed operand is still live during concatenation. Self-append reads
the destination's old value before replacing it.

The [Dream fixture](../../tests/basics/memory/borrowed_append_return_cleanup.dr)
checks both paths of an unbraced conditional return, self-append, a callee with
an extra statement, and use of the returned join by the caller. The
[Go regression](../../codex/go/indexed_strings_test.go) checks generated C,
release and live counts, and exact output with ordinary and imported callees.
The [allocation audit](../../codex/python/owned_result_audit.py) isolates eight
appends per mode. See the
[cleanup rule](../../docs/development/string-ownership.md#borrowed-local-operands-in-a-direct-append-return-p0106).

## Validation

- The active automation uses the existing local checkout. Fetch confirmed
  that the attached clean checkout matched the approved branch. Both
  [P0105 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46271281012)
  passed on Windows and Ubuntu at the exact parent SHA.
- Baseline P0105 emitted a plain append return. In two probes, eight calls per
  mode recorded eight releases and 16 live allocations (eight backing locals
  and eight returned concatenations, 10.793s total).
- Zig 0.17.1 and re2c 3.0 built the patched Windows compiler in 15/15 steps.
  The Linux cross-build also passed 15/15 with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(borrowed_append_return_cleanup|append_return_local_cleanup|fourth_join_return|triple_join_return|nested_join_return|owned_factory_return|returned_join_return)$' .`
  passed (16.461s). The new case checked eight releases and five live
  allocations per mode. Checked and normally linked Windows binaries
  matched exact output. The checked harnesses cross-linked for Linux.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.045s).
- `zig build test` discovered 204 Windows entries. **186 passed**, **18 skipped**,
  and zero failed or errored (59.17s). Report
  `test_results_20261129_130424_windows.json`. All 203 previous entries
  matched P0105 in outcome, output, and skip or error messages. The new
  fixture matched all five output lines.
- The Windows Go quick protocol passed all **43** groups (191.380s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **132** probes
  (291.709s). Eight returns per mode made 16 releases, up from eight at P0105.
  Live allocations fell from 16 to eight, with only the caller's joins
  surviving. All 130 previous measurements matched P0105.
- Go formatting, 14 changed local links and anchors, 106 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0106-*.log`.

## Limits and handoff

The proof applies to a direct owned scalar local argument and an exact
parameter return in a synchronous function outside exception regions.
Additional callee statements, other operand expressions, and caller adoption
of this join remain outside the proof. Async and exception unwinding stay open.
Eighteen unannotated Dream entries remain skipped. Native Linux execution is
tracked in CI.

Verify publication and both exact-commit CI jobs, then measure the lifetime of
a directly named owned operand in `return (text += prefix);`. Check that it
stays live through concatenation and that the caller can use the saved join
after local cleanup.
