# P0118 - Release borrowed identity append joins after standalone calls

- Date: 2026-12-02 UTC
- Task: T011
- Parent checkpoint: `21e7f03b23b1c82d8ae41f5a8b1cf370194b23d3` (P0117)
- Commit lookup: exact `Pass-ID: P0118` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A standalone call left its returned join live until shutdown when the callee
appended an identity call on an unchanged string parameter. The complete call
statement now uses the P0116 factory proof and releases the original join
immediately after the call. The caller keeps its original string backing, and
null contributes empty text. The call and its arguments evaluate once. See the
[discard rule](../../docs/development/string-ownership.md#standalone-calls-that-discard-a-join-from-an-identity-call-p0118).

## Validation

- The clean attached checkout matched the fetched P0117 SHA and `git ls-remote`.
  Both [P0117 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46899773149)
  passed on Windows and Ubuntu.
- Against P0117, both modes missed the direct release in generated C, and the
  checked allocator still found the first original join on entry to the second
  call. The sandboxed attempt could not locate the installed Zig SDK. The
  approved host run reproduced both assertions.
- The existing initializer comparison now requires exactly one release for
  its standalone call. Its initializer, assignment, conditional, and direct
  Console expectations still apply.
- Zig 0.17.1 and re2c 3.0 passed the Windows build and the Linux cross-build
  (`zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`),
  with 15/15 steps each. `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.147s).
- From `codex/go`, `go test -count=1 -v -run '^TestCompiler_OwnedCall(Discard|Assignment|Initializer)$' .`
  passed 128 subtests (35.207s). Each mode repeated a nonnull call and a null
  call 10,000 times. The checked allocator verified the two original joins,
  four ordered releases, both argument increments, and the original backing
  at reference count one between calls and after each repetition. Releasing
  the backing left zero allocations. The module-entry case imports the
  factory. The harness also cross-linked for Linux in both modes.
- `zig build test` discovered 213 entries. **195 passed**, **18 skipped**, and
  zero failed or errored (154.78s). All 212 other outcomes matched P0117. The
  [expanded fixture](../../tests/basics/memory/owned_call_discard.dr) matched
  nine lines in `test_results_20261202_131442_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups (519.380s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **156** probes
  (237.021s). Both new probes called and discarded the factory eight times,
  checked 17 releases and zero live references before shutdown, and read
  the caller backing after each discard. All 154 earlier measurements matched P0117.
- Go formatting, 13 local links and anchors, all 118 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0118-*.log`.

## Limits and handoff

The same 18 unannotated Dream entries remain skipped. Local execution was on
Windows. Nested borrowed-append adoption, general expression and argument
ownership, async, and exception unwinding remain open.

Verify P0118 publication and both exact-commit CI jobs, then audit direct
`Console.Write` and `Console.WriteLine` of the same qualified result. Check the
output, release of the original join after printing, and caller backing in
ordinary and module-entry compilation.
