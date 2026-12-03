# P0119 - Release borrowed identity append joins after direct Console output

- Date: 2026-12-03 UTC
- Task: T011
- Parent checkpoint: `d35dd5252490cb263ef7f85045bfef033ba06ff4` (P0118)
- Commit lookup: exact `Pass-ID: P0119` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A direct `Console.Write` or `Console.WriteLine` call left the join live when
its operand was a factory call returning an append of an identity function on
an unchanged scalar string parameter. A complete output statement now applies
the existing factory proof. It evaluates the call and its arguments once,
passes the original join to the writer, and releases it after the writer
returns. The caller keeps its backing, and null contributes empty text. See
the [Console output rule](../../docs/development/string-ownership.md#direct-console-output-of-a-join-from-an-identity-call-p0119).

## Validation

- The clean attached checkout matched the fetched P0118 SHA and `git ls-remote`.
  Both [P0118 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46963656232)
  passed on Windows and Ubuntu.
- On P0118, the linked output matched in both modes, but the C emitter omitted
  both release blocks. The checked allocator still found the first printed
  join live when the second call started. The regression uses an uninitialized
  string for null input and counts its eventual no-op release separately from
  the four real releases.
- The initializer and discard matrices now require the print-and-release block
  where their direct Console controls exercise the new behavior. Their
  initializer, assignment, discard, and compound-expression checks remain.
- The first Go quick run passed 42 groups and failed `TestCompiler_AppendedStrings`
  (252.186s). Five fixtures still expected the printed borrowed-identity join
  to survive until shutdown. Each now requires the emitted release block, one
  additional real release, and one fewer live allocation in both modes. Their
  output checks and expectations for the other returned allocations still apply.
  All 10 mode-specific regressions passed the targeted rerun (18.055s, `-count=1`).
- Zig 0.17.1 and re2c 3.0 passed the Windows build (`zig build --summary all`)
  with 15/15 steps. `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.048s).
- From `codex/go`, `go test -count=1 -v -run '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .`
  passed 133 subtests (19.285s). Each mode calls both writers 10,000 times,
  once with caller backing and once with null per repetition. The checked
  allocator verifies the original pointer at each writer, both argument
  increments, four ordered releases per repetition, and backing at reference
  count one between calls and after each repetition. Releasing the backing
  leaves zero allocations. The module-entry case calls an imported factory.
  Both checked harnesses also cross-linked for Linux.
- `zig build test` discovered 213 entries. **195 passed**, **18 skipped**, and
  zero failed or errored (84.87s). All 212 other outcomes matched P0118. The
  [expanded fixture](../../tests/basics/memory/owned_call_argument.dr) matched
  22 lines in `test_results_20261202_191314_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups on rerun (267.352s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **158** probes
  (207.698s). The two new probes each print eight joins, read the caller
  backing after each pair, and check 17 releases and zero live allocations
  before shutdown. All 156 earlier measurements matched P0118.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- Go formatting, 14 local links and anchors, all 119 pass index entries, diff
  review, and `git diff --check` passed. Logs are in `build/P0119-*.log`.

## Limits and handoff

The same 18 unannotated Dream entries remain skipped. Local execution was on
Windows. Wrappers, compound Console operands, nested borrowed-append adoption,
general argument ownership, async, and exception unwinding remain open.

Verify P0119 publication and both exact-commit CI jobs, then audit complete
calls to proven synchronous wrappers for `Console.Write` and `Console.WriteLine`.
Check release of the same original join after the wrapper returns, once-only
arguments, and preservation of caller backing in both compilation modes.
