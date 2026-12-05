# P0130 - Release a second borrowed identity join after a Console wrapper

- Date: 2026-12-05 UTC
- Task: T011
- Parent checkpoint: `bb5218ccc2b2f845079a94f4a34c3b2c3594ff9c` (P0129)
- Commit lookup: exact `Pass-ID: P0130` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `show(joinedTwice(source));` statement left the second join live
after a proven Console wrapper returned. The emitter now uses the same factory
proof as direct Console output. The outer factory consumes the first join, and
the wrapper receives the original second join. The statement releases it after
the wrapper returns. Factory arguments evaluate once, and the caller can still
read its source string.

The [Dream fixture](../../tests/basics/memory/owned_call_argument.dr),
[Go regression](../../codex/go/owned_call_argument_test.go), and
[checked harness](../../codex/c/owned_call_argument_harness.c) exercise wrappers
for both writers. The module-entry fixture imports both wrappers and factories.
The Go emission matrix checks fallback for same-spelled wrappers with extra
statements, forwarding wrappers, conditional arguments, and a third join over the
same identity call. See the
[ownership rule](../../docs/development/string-ownership.md#console-wrappers-for-a-second-join-from-an-identity-call-p0130).

## Validation

- The schedule uses the approved local directory. The existing checkout started
  clean and attached. The fetched branch matched the parent SHA, and both
  [P0129 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47529378535)
  passed at that SHA.
- On the unchanged compiler, both wrapper sites lacked the release in ordinary
  and module-entry emission. The checked program detected the missing release
  at the next statement in both modes (2.917s package time). The allocation audit
  measured 49 releases and 16 live allocations after 16 calls per mode (1.793s).
- Zig 0.17.1 and re2c 3.0 built the unchanged and patched Windows compiler in
  15/15 steps. `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux
  --summary all` passed 15/15. Restricted execution could not locate the Zig SDK.
  Approved toolchain access succeeded.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .`
  passed 141 subtests (14.820s). Both checked argument programs cross-linked for
  Linux. Each mode checked both direct calls and both wrapper calls across 10,000
  dynamic input iterations and one null input iteration. The checked and normally
  linked programs matched 30 output lines.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (52.87s). The argument fixture matched 30 lines, and
  all 217 other outcomes matched P0129 by status, expected and actual output, and
  reported reason. Report `test_results_20261205_130210_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (181.893s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **180** probes
  (166.119s). Both new probes measured 65 releases and zero live allocations
  after 16 calls per mode. All 178 earlier measurements matched P0129.
- `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  5/5 (0.043s).
- Go formatting, 15 changed local links, 130 pass records, staged diff review,
  and `git diff --check` passed. Logs are in `build/P0130-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Complete owned-scalar appends of the second join, general expression
ownership, async, and exception unwinding remain open.

Verify P0130 publication and both exact-commit CI jobs. Then audit complete
`target += joinedTwice(source);` statements for owned scalar destinations.
Check that the original second join is released after concatenation, with the
updated target and the independent caller backing readable in both modes.
