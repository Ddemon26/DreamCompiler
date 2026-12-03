# P0120 - Release borrowed identity append joins after Console wrapper calls

- Date: 2026-12-03 UTC
- Task: T011
- Parent checkpoint: `407f11cde0408b4f2964beccd0fe4b6d8f6a8785` (P0119)
- Commit lookup: exact `Pass-ID: P0120` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete call to a Console wrapper left the original join live when its
argument came from a factory that appends the result of an identity call on
an unchanged scalar string parameter. The wrapper's argument now uses the
existing factory proof. The caller evaluates the factory and its arguments
once, passes the original join, and releases it after the wrapper returns.
The caller keeps its backing. A null string argument contributes empty text.
See the [wrapper rule](../../docs/development/string-ownership.md#console-wrappers-for-a-join-from-an-identity-call-p0120).

## Validation

- The clean attached checkout matched the fetched P0119 SHA and `git ls-remote`.
  Both [P0119 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47019900198)
  passed on Windows and Ubuntu.
- On P0119, both ordinary and module-entry linked programs printed the
  expected text. Generated C omitted both wrapper release blocks. In each
  mode the checked allocator found the first wrapper's join still live when
  the second wrapper's factory started (8.344s, `-count=1`).
- From `codex/go`, `go test -count=1 -v -run '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .`
  passed 133 subtests (22.141s). In each mode, 10,000 repetitions printed
  joins made from nonnull and null backing through the direct writers and wrappers.
  The checked allocator verified the original pointer, four argument effects,
  eight real releases and a null cleanup per repetition. The caller backing
  stayed at reference count one between calls and was the sole allocation at
  the end of each repetition. The module-entry case imported the factory and
  both wrappers. Both checked harnesses cross-linked for Linux. The emitted-C
  tests also verify that forwarding and conditional arguments use ordinary
  emission.
- Zig 0.17.1 and re2c 3.0 passed the Windows build (`zig build --summary all`)
  with 15/15 steps.
  `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  5/5 (0.069s).
- `zig build test` discovered 213 entries. **195 passed**, **18 skipped**, and
  zero failed or errored (82.95s). All 212 other outcomes matched P0119. The
  [expanded fixture](../../tests/basics/memory/owned_call_argument.dr) matched
  23 lines in `test_results_20261203_010411_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups (258.026s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **160** probes
  (240.629s). Each new probe prints eight joins through the wrappers, reads
  caller backing after each pair, and verifies 17 releases and zero live
  allocations before shutdown. All 158 prior measurements matched P0119.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- Go formatting, 13 local links and anchors, all 120 pass index entries, diff
  review, and `git diff --check` passed. Logs are in `build/P0120-*.log`.

## Limits and handoff

The same 18 unannotated Dream entries remain skipped. Local execution was on
Windows. The rule covers complete calls to the existing synchronous wrapper
shape. Compound arguments, nested borrowed-append adoption, general argument
ownership, async, and exception unwinding remain open.

Verify P0120 publication and both exact-commit CI jobs, then audit a complete
`target += joined(source);` statement. Check operand evaluation, installation
of the destination's join, release of the factory's original join, and
preservation of caller backing in ordinary and module-entry compilation.
