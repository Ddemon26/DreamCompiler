# P0139 - Release a third borrowed identity join after direct Console output

- Date: 2026-12-08 UTC
- Task: T011
- Parent checkpoint: `f87f73676924c95b776195616993507be839f8d4` (P0138)
- Commit lookup: exact `Pass-ID: P0139` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

Direct `Console.Write(joinedThrice(source));` and
`Console.WriteLine(joinedThrice(source));` left the original third join live
until shutdown. The statement emitter now applies the P0136 factory proof
to a complete argument to either writer. Inside the factory, the appends
release the first two joins. The statement evaluates the call once, passes
the original third join to the writer, and releases it after printing.

The [Dream fixture](../../tests/basics/memory/owned_call_argument.dr),
[Go checks](../../codex/go/owned_call_argument_test.go), and
[C harness](../../codex/c/owned_call_argument_harness.c) cover both writers,
once-only arguments, live backing at the next statement, and null input.
The module-entry case imports the factory. The emitted-code controls check
conditional arguments, a fourth join, and a synchronous writer wrapper.
See the [Console output rule](../../docs/development/string-ownership.md#direct-console-output-of-a-third-join-from-an-identity-call-p0139).

## Validation

- The clean, attached checkout matched the fetched parent. Both
  [P0138 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47908817127)
  passed at that SHA.
- On P0138, both writers lacked the release in ordinary and module-entry
  code. The lifetime checks stopped at the next statement with the original
  third join still live (12.565s Go package time). Two baseline allocation
  probes measured 81 releases and 16 live joins after 16 output calls per
  mode (2.706s).
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .`
  passed 147 subtests (18.526s). Per mode, the third-join harness checked
  both writers in 10,000 iterations with dynamic backing and one iteration
  with null input. The checked programs cross-linked for Linux. Normally
  linked and checked executables matched 34 output lines in each mode.
- `zig build test` discovered 223 entries. **205 passed**, **18 skipped**,
  and zero failed or errored (74.92s). The output fixture added four lines.
  The other 222 outcomes matched P0138 by status, expected and actual
  output, and error text. Report `test_results_20261207_190255_windows.json`.
- The initial Windows Go quick run (233.223s) found an existing return
  fixture whose `Console.Write(combineEmpty(absent))` call now qualifies.
  The updated [return check](../../codex/go/indexed_strings_test.go) requires
  the generated release block, 21 releases (one more), and two other live
  returned joins at shutdown (one fewer). The fixture output is preserved.
  Both `TestCompiler_AppendedStrings/second_borrowed_identity_join_return`
  cases passed with `-count=1` (3.656s).
- From `codex/go`, the Windows Go quick rerun,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`,
  passed all **43** groups (240.070s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed **198** probes
  (243.712s). The two new probes measured 97 releases and zero live joins
  after 16 output calls in each mode. All 196 prior measurements matched
  P0138.
- Zig 0.17.1 and re2c 3.0 passed 15/15 steps for `zig build --summary all`
  and `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.047s).
- Go formatting, 15 changed local links and anchors, all 139 indexed pass
  records, staged diff review, and `git diff --check` passed. Logs are in
  `build/P0139-*.log`.

## Limits and handoff

The release applies to a proven factory used as the complete argument to a
direct Console statement. General expression and argument ownership, fourth
joins over a borrowed identity call, async, and exception unwinding remain
open. Local runtime checks used Windows. The Linux target was cross-built
and the checked programs cross-linked. Eighteen Dream entries remain skipped
because they lack test annotations.

Verify P0139 publication and both exact-commit CI jobs, then audit the
original third join through proven wrappers for both Console writers.
Check once-only arguments and preserved caller backing in ordinary and
module-entry compilation.
