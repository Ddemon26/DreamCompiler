# P0149 — Release a fourth borrowed identity join after direct Console output

- Date: 2026-12-10 UTC
- Task: T011
- Parent checkpoint: `bb983e189d67dcb87e83e1fc6602167980f6192d` (P0148)
- Commit lookup: exact `Pass-ID: P0149` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In a complete `Console.Write(joinedFourTimes(source));` or
`Console.WriteLine(joinedFourTimes(source));` statement, the original
fourth join previously stayed live until shutdown. The statement emitter
now uses the factory proof already used by standalone calls. It evaluates
the call once, passes the original fourth join to the synchronous writer,
and releases it on normal return. The enclosing returns release the three
intermediate joins, and the caller can still read its backing.

The [Dream fixture](../../tests/basics/memory/owned_call_argument.dr),
[Go checks](../../codex/go/owned_call_argument_test.go), and
[C harness](../../codex/c/owned_call_argument_harness.c) check both writers,
once-only evaluation, null input, and original-pointer release order.
The module-entry lifetime case calls the imported factory. See the
[Console output rule](../../docs/development/string-ownership.md#direct-console-output-of-a-fourth-join-from-an-identity-call-p0149).

## Validation

- The clean, attached checkout matched the fetched P0148 commit. Both
  [P0148 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48502109168)
  passed at that SHA.
- On P0148, four focused cases failed the expected emission or lifetime
  checks. The harness saw the original join still live when the next
  statement read the caller's backing (5.784s, `-count=1`). Two baseline
  allocation probes measured 113 releases and 16 live joins after 16
  output calls per mode (1.733s).
- From `codex/go`, `go test -count=1 -json -run
  '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .`
  passed 153 subtests (14.139s). For each compilation mode, the harness
  checked both writers in 10,000 iterations with live caller backing and
  one with null input. Normally linked and instrumented executables
  matched 41 output lines per mode. The harnesses cross-linked for Linux.
- Selecting `fourth_identity_parameter_join_console` from `CASES` in
  `codex/python/owned_result_audit.py` passed both probes. Each measured
  129 releases and zero live joins after 16 output calls (1.715s total).
- `zig build test` discovered 228 entries. **210 passed**, **18 skipped**,
  and zero failed or errored (52.09s). The extended output fixture added
  four lines, and the other 227 outcomes matched P0148 in status, expected
  and actual output, and error text. Report
  `test_results_20261210_065949_windows.json`.
- The first Go quick run (186.566s) found an existing return fixture whose
  `Console.Write(combineEmpty(absent))` now qualifies. The
  [updated checks](../../codex/go/indexed_strings_test.go) preserve the
  expected output and require the release block, 27 releases instead of
  26, and two remaining live joins instead of three. Both focused
  `TestCompiler_AppendedStrings/third_borrowed_identity_join_return` cases
  passed with `-count=1` (2.345s).
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups on rerun
  (188.356s in `go test -count=1`).
- With Zig 0.17.1 and re2c 3.0, the Windows build and Linux cross-build
  (`-Dtarget=x86_64-linux-gnu --prefix build/linux`) passed 15/15 steps.
  `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed all five tests (0.038s).
- Go formatting, 16 changed local links and anchors, all 149 pass index
  links, and diff checks passed. Logs are in `build/P0149-*.log`.

## Limits and handoff

Eighteen Dream entries lack test annotations and remain skipped. Local
runtime validation used Windows. Linux validation used cross-compilation
and cross-linking. Wrapper calls, append arguments, and conditional arguments
with a fourth join use their existing emission. General expression and
argument ownership, async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs. Then audit fourth
borrowed identity joins passed to proven synchronous wrappers for
`Console.Write` and `Console.WriteLine`. Check once-only evaluation,
release after the wrapper returns, and survival of caller backing.
