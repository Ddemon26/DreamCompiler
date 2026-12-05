# P0129 - Release a second borrowed identity join after direct Console output

- Date: 2026-12-05 UTC
- Task: T011
- Parent checkpoint: `163ca161743f7624548f4908851a9b516dbccb50` (P0128)
- Commit lookup: exact `Pass-ID: P0129` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `Console.Write(joinedTwice(source));` or
`Console.WriteLine(joinedTwice(source));` statement left the second join live
after output. The direct writer now uses the P0126 proof and the existing
statement-local temporary. The factory evaluates its arguments once and
consumes the first join. The writer receives the original second join, which
the statement releases after printing. Caller backing stays readable.

The [Dream fixture](../../tests/basics/memory/owned_call_argument.dr),
[Go regression](../../codex/go/owned_call_argument_test.go), and
[checked harness](../../codex/c/owned_call_argument_harness.c) cover both
writers and original-pointer lifetime with dynamic and null input. The
module-entry case imports both factories. The discard and initializer
matrices now expect the release block in their existing direct output controls.
The return fixture's existing `Console.Write(combineEmpty(absent))` also
qualifies. Its [checked test](../../codex/go/indexed_strings_test.go) requires
the release and still counts the two remaining unqualified results.
See the [ownership rule](../../docs/development/string-ownership.md#direct-console-output-of-a-second-join-from-an-identity-call-p0129).

## Validation

- The schedule uses the approved local directory. The checkout started clean
  and attached, and the fetched branch matched the parent SHA. Both
  [P0128 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47497824331)
  passed at that SHA.
- On the unchanged compiler, both writers lacked the generated release in
  ordinary and module-entry code. The checked program detected the missing
  release at the next statement in both modes (3.024s Go package time). The
  allocation audit measured 49 releases and 16 live allocations after 16
  output calls per mode (1.91s).
- With Zig 0.17.1 and re2c 3.0, the unchanged and patched Windows builds passed
  15/15 steps each. `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux
  --summary all` also passed 15/15 steps.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .` passed
  141 subtests (14.727s). Both checked output programs cross-linked for Linux.
  Each mode checked both writers over 10,000 dynamic input iterations and one
  null input iteration, and checked and normally linked programs matched 27
  output lines.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (54.35s). The argument fixture matched 27 lines
  and all 217 other outcomes matched P0128 in status, expected and actual
  output, and reported reason. Report `test_results_20261205_070336_windows.json`.
- The first Windows Go quick run failed only the two return-fixture cases
  that still expected three live allocations at shutdown. The updated checks
  require the generated Console release, 15 releases (up from 14), and
  exactly two live allocations. From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^borrowed_identity_join_return$' .` passed
  both modes (2.692s).
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` then passed all **43** groups (191.280s,
  `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **178** probes (171.325s).
  The two new probes measured 65 releases and zero live allocations after
  16 output calls per mode. All 176 earlier measurements matched P0128.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.045s).
- Go formatting, 17 changed local link references, 129 pass records,
  staged diff review, and `git diff --check` passed. Logs are in
  `build/P0129-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Proven wrappers, conditional arguments, and direct output of a
third join over the same identity call retain their existing emission.
General expression ownership, async, and exception unwinding remain open.

Verify P0129 publication and both exact-commit CI jobs. Then audit
`view(joinedTwice(source))` with proven wrappers of both Console writers.
Check that the original second join stays live through the wrapper call, is
released when it returns, and leaves caller backing readable in ordinary and
module-entry compilation.
