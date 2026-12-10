# P0148 — Release a fourth borrowed identity join after a standalone call

- Date: 2026-12-10 UTC
- Task: T011
- Parent checkpoint: `62c9f1435e668881d98df719dd62e49eadf239b0` (P0147)
- Commit lookup: exact `Pass-ID: P0148` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A standalone `joinedFourTimes(source);` left the original fourth join live
until shutdown. The expression-statement emitter now uses the same factory
proof as fourth-join scalar initialization and complete assignment. The call
evaluates its arguments once, the enclosing returns release the three
intermediate joins, and the statement releases the original fourth join
before the next statement reads the caller's backing.

The [Dream fixture](../../tests/basics/memory/owned_call_discard.dr),
[Go checks](../../codex/go/owned_call_discard_test.go), and
[C harness](../../codex/c/owned_call_discard_harness.c) cover release order,
original pointer identity, null input, and once-only argument evaluation.
The module-entry lifetime case calls the imported factory. See the
[discard rule](../../docs/development/string-ownership.md#standalone-calls-that-discard-a-fourth-join-from-an-identity-call-p0148).

## Validation

- The clean, attached checkout matched the fetched P0147 commit. Both
  [P0147 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48454277789)
  passed at that SHA.
- On P0147, all four focused discard subtests failed the expected emission
  or release-order checks (4.941s, `-count=1`). The two baseline allocation
  probes matched output and measured 113 releases and 16 live joins after
  16 calls per mode (1.836s).
- `go test -count=1 -json -run '^TestCompiler_OwnedCall(Discard|Initializer|Assignment)$' .`
  passed four discard, 88 initializer, and 56 assignment subtests (13.203s).
  The discard harness checked 10,000 fourth-join calls with live caller backing
  and one with null input per mode. Each case checked release of four slots
  and four joins before the next statement. The instrumented and normally
  linked executables matched 15 output lines per mode. The harnesses
  cross-linked for Linux.
- The two focused allocation probes measured 129 releases and zero live
  joins after 16 calls per mode (1.840s). The audit selected
  `fourth_identity_parameter_join_discard` from `CASES`.
- `zig build test` discovered 228 entries. **210 passed**, **18 skipped**,
  and zero failed or errored (63.97s). The extended fixture matched all
  15 lines. The other 227 outcomes matched P0147 in status, expected and
  actual output, and error text. Report `test_results_20261210_010605_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups (208.778s in
  `go test -count=1`).
- The Windows build and Linux cross-build (`-Dtarget=x86_64-linux-gnu
  --prefix build/linux`) passed 15/15 steps with Zig 0.17.1 and re2c 3.0.
  `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.052s).
- Go formatting, 16 changed local links and anchors, all 148 indexed pass
  records, and the diff checks passed.

## Limits and handoff

Eighteen Dream entries lack test annotations and remain skipped. Local runtime
checks used Windows. Linux cross-compilation and cross-linking checked the
target build. Fifth joins, `for` headers, conditional expressions, and nested
arguments retain their ordinary emission. General expression and argument
ownership, async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs. Then audit fourth identity
joins passed directly to `Console.Write` or `Console.WriteLine`. Check once-only
argument evaluation, release of the original join after the write, and survival
of caller backing.
