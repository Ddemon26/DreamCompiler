# P0115 - Clean up locals when a directly appended identity call borrows a parameter

- Date: 2026-12-02 UTC
- Task: T011
- Parent checkpoint: `ce05050fe8a3e0d729e87714e6a18e6cb2d32f80` (P0114)
- Commit lookup: exact `Pass-ID: P0115` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

P0114 applied the unchanged-parameter proof to an identity call inside a
conditional append operand. A direct `return (text += borrowed(source));`
kept other owned string locals live until shutdown. Both operand forms now
use the same proof. In a synchronous string function outside exception regions,
the return concatenates first, releases its other visible owned scalar
string locals in reverse declaration order, and returns the installed join.
The caller keeps its backing. A rebound parameter keeps conservative cleanup.

The [Dream fixture](../../tests/basics/memory/identity_parameter_append_return_cleanup.dr)
checks repeated use of the caller's backing, null input, and a rebound
parameter. The [Go regression](../../codex/go/indexed_strings_test.go) checks
emission order, exact output, and allocation counts with both a local and an
imported identity callee. See the
[ownership rule](../../docs/development/string-ownership.md#direct-identity-append-of-a-borrowed-parameter-p0115).

## Validation

- The existing attached checkout was clean and matched the fetched P0114 SHA.
  Both [P0114 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46733977176)
  passed at that exact SHA on Windows and Ubuntu. The active schedule uses this
  local checkout.
- The parent Windows build passed 15/15 steps. The new regression failed
  against the parent in both modes because the emitted return omitted cleanup.
- Zig 0.17.1 and re2c 3.0 built the Windows compiler and cross-built Linux with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
  Each build passed 15/15 steps. Local execution was on Windows.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^(borrowed_append_return_cleanup|borrowed_parameter_append_return_cleanup|conditional_identity_append_return_cleanup|conditional_identity_parameter_append_return_cleanup|identity_parameter_append_return_cleanup)$' .`
  passed five cases in both modes (14.065s). The new case recorded 11 releases
  and five live allocations before shutdown per mode, including four joins
  and the retained rebound local. Native and checked output matched five
  expected lines. The Linux checked harnesses cross-linked. An intermediate
  test expected adjacent C statements across a source location directive.
  Separate assertions now check the assignment and the conservative return.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.059s).
- `zig build test` discovered 213 Dream entries on Windows. **195 passed**,
  **18 skipped**, and zero failed or errored (73.21s). Report
  `test_results_20261201_190545_windows.json`. All 212 prior outcomes matched
  P0114, including expected and actual output and error or skip details.
- The Windows Go quick protocol passed all **43** groups (221.798s, `-count=1`)
  with `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  from `codex/go`.
- `python codex/python/owned_result_audit.py` passed all **150** probes
  (137.157s). Each new probe released eight old destinations and eight spare
  locals. The caller read its backing after each append and released it at
  scope exit, leaving eight joins live. All 148 prior measurements matched P0114.
- Go formatting, 14 added local links and anchors, all 115 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0115-*.log`.

## Limits and handoff

Caller adoption of these joins, member leaves, general expression and argument
ownership, async, and exception unwinding remain open. Eighteen unannotated
Dream entries remain skipped. Hosted CI tracks native Linux execution for P0115.

Verify publication and both exact-commit CI jobs, then audit scalar initializer
adoption of a join returned by a synchronous function whose body declares one
owned destination and directly returns an append of `borrowed(source)`. Check
allocation identity, caller backing, and the proof's boundaries in both modes.
