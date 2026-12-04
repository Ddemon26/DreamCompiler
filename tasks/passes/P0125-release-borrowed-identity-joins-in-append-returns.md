# P0125 - Release borrowed identity joins in direct append returns

- Date: 2026-12-04 UTC
- Task: T011
- Parent checkpoint: `135eea7212ba4bc2cdb394fadebb8458512f985c` (P0124)
- Commit lookup: exact `Pass-ID: P0125` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (target += joined(source));`, a factory that appended an identity
call on an unchanged string parameter left its original join live until
shutdown. The return emitter now uses the existing factory proof for this
operand when the return appends to an owned scalar local in a synchronous
string function outside an active exception scope. The append reads the
target after evaluating the factory arguments once, installs the
concatenation, and releases the original factory join. Eligible locals
release afterward, and the concatenation survives for the caller.

The [Dream fixture](../../tests/basics/memory/owned_identity_parameter_append_return.dr)
and [Go regression](../../codex/go/indexed_strings_test.go) exercise an
unbraced conditional return, replacement of the target during argument
evaluation, a null target and backing, reading and updating a caller snapshot,
and a control for the inner identity call that borrows its parameter. The
module-entry test imports the returning functions and their helpers. See the
[append return rule](../../docs/development/string-ownership.md#direct-append-returns-with-a-join-from-an-identity-call-p0125).

## Validation

- The active local schedule points to the existing checkout. The clean,
  attached checkout matched the fetched branch. Both
  [P0124 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47294938061)
  passed at the exact parent SHA. The restricted environment could not
  resolve GitHub or read the installed Zig SDK. Fetch and build succeeded
  through the approval controls.
- The new Go regression failed at the owned-append emission check on the
  baseline compiler in both modes (1.248s). The isolated baseline allocation
  audit measured 33 releases and 48 live allocations after 16 calls per mode
  (8.503s).
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compilers
  in 15/15 steps each with `zig build --summary all`. The Linux cross-build
  passed 15/15 with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(borrowed_identity_join_(return|wrapper_append)|identity_parameter_append_return_cleanup|append_return_local_cleanup|fourth_join_return)$' .`
  passed five cases in both modes (21.460s). The new case checked 14 releases
  of live allocations at reference count one, three returned concatenations
  still live before shutdown, and six exact output lines from both checked and
  normally linked Windows programs. Both checked harnesses cross-linked for Linux.
- `zig build test` discovered 218 entries. **200 passed**, **18 skipped**,
  and zero failed or errored (83.35s). The new fixture matched six output
  lines in `test_results_20261204_070502_windows.json`. All 217 prior statuses,
  outputs, and skip reasons matched P0124.
- From `codex/go`,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups (283.140s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **170** probes
  (200.687s). The new probes measured 65 releases and 16 live returned
  concatenations after 16 calls per mode. All 168 prior measurements matched P0124.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.067s).
- Go formatting, 14 local links and anchors, 125 pass index records, staged
  diff review, and `git diff --check` passed. Logs are in `build/P0125-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. A factory that returns the second join still follows the existing
caller policy. General expression and argument ownership, async, and exception
unwinding remain open.

Verify publication and both exact-commit CI jobs, then audit a direct scalar
initializer from a two-statement factory that returns an append of the P0116
factory result. Check whether the initializer can adopt the second join,
release the first join, and preserve caller backing in both compilation modes.
