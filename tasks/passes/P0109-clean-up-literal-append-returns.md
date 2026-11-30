# P0109 - Clean up owned locals after appending a literal on return

- Date: 2026-11-30 UTC
- Task: T011
- Parent checkpoint: `7a2c169a54d9928456414cc1315c987cfa366ec6` (P0108)
- Commit lookup: exact `Pass-ID: P0109` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (text += "suffix");`, the C emitter returned before releasing
other owned scalar string locals. The emitter now recognizes a direct string
literal as a safe operand for the existing scoped append-return cleanup.
It saves the join, releases the other visible owned scalar string locals in
reverse declaration order, and returns the join to the caller.

The [Dream fixture](../../tests/basics/memory/literal_append_return_cleanup.dr)
covers nested locals, an unbraced conditional return, its other branch, and an
empty literal appended to a null destination. The caller can print the join
and append to its local copy. The [Go regression](../../codex/go/indexed_strings_test.go)
checks emitted C, exact output, and allocation lifetime in ordinary and
module-entry compilation. The [allocation audit](../../codex/python/owned_result_audit.py)
isolates eight calls per mode. See the
[literal operand rule](../../docs/development/string-ownership.md#string-literals-in-a-direct-append-return-p0109).

## Validation

- The fetched ref matched the attached, clean local checkout. The active
  schedule pointed to that checkout. Both
  [P0108 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46379818410)
  passed at the exact parent SHA on Windows and Ubuntu.
- The P0108 compiler emitted a plain append return before the release of
  `spare`. Eight calls per mode made eight releases and left 16 live
  allocations. The eight spares and the eight returned joins accounted for
  the live allocations in each mode (two probes, 6.490s).
- The default sandbox could run `zig version` but Zig could not locate its
  installation directory for the build there. The build ran with approved
  toolchain access. Zig 0.17.1 and re2c 3.0 built Windows and cross-built
  `x86_64-linux-gnu` in 15/15 steps each.
- Ten focused `TestCompiler_AppendedStrings` return subtests passed with
  `go test -count=1` (35.820s, from `codex/go`). The literal case checked
  eight releases per mode. The three original returned values accounted
  for all three allocations live before shutdown. Checked and normally linked
  Windows binaries matched exact output, and checked harnesses cross-linked
  for Linux.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.078s).
- `zig build test` discovered 207 Windows entries. **189 passed**, **18 skipped**,
  and zero failed or errored (90.59s). Report
  `test_results_20261130_070206_windows.json`. All 206 previous entries matched
  P0108 in status, output, and skip or error details. The new fixture matched
  all three output lines.
- The Windows Go quick protocol passed all **43** groups (296.289s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **138** probes
  (195.348s). Eight calls per mode made 16 releases, up from eight. The
  eight spares were released and the eight joins remained live for callers.
  All 136 previous measurements matched P0108.
- Go formatting, 12 changed local links and anchors, all 109 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0109-*.log`.

## Limits and handoff

The proof covers direct string literals appended to owned scalar locals
in synchronous functions outside exception regions. General conditional
operands, caller adoption for literal-append results, broader expression and
argument ownership, async, and exception unwinding remain open. Eighteen
unannotated Dream entries remain skipped. Native Linux runtime verification
for this change is tracked in hosted CI.

Verify publication and both exact-commit CI jobs, then measure local cleanup
in a direct append return with a literal-only conditional operand. Check that
the condition runs once and both possible joined values survive for the caller.
