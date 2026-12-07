# P0138 - Release a third borrowed identity join after a standalone call

- Date: 2026-12-07 UTC
- Task: T011
- Parent checkpoint: `07fae2baf61d3ff991ce70c1e424ed9cb5f664fc` (P0137)
- Commit lookup: exact `Pass-ID: P0138` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A standalone `joinedThrice(source);` left the original third join live until
shutdown. The expression-statement emitter applies the same factory proof as
P0136 scalar initializers and P0137 complete assignments. The factory consumes
its two intermediate joins. The statement calls the factory once and releases
the original third join when it returns. The next statement can use the caller's
original backing.

The [Dream fixture](../../tests/basics/memory/owned_call_discard.dr),
[Go checks](../../codex/go/owned_call_discard_test.go), and
[C harness](../../codex/c/owned_call_discard_harness.c) check original-pointer
release order, argument effects, and live backing at the next statement.
The module-entry case imports the factory. The emission controls cover
`for` headers, conditional expressions, nested arguments, and a fourth join.
See the [discard rule](../../docs/development/string-ownership.md#standalone-calls-that-discard-a-third-join-from-an-identity-call-p0138).

## Validation

- The clean, attached checkout matched the fetched parent. Both
  [P0137 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47839472358)
  passed at that SHA.
- The new `TestCompiler_OwnedCallDiscard/lifetime` checks failed on P0137 in
  both modes. The generated statement lacked the release, and the instrumented
  program reached the snapshot with the original join still live (11.378s).
  The two baseline audit probes measured 81 releases and 16 live joins after
  16 calls per mode (2.408s).
- `go test -count=1 -v -run '^TestCompiler_OwnedCallDiscard$' .` from `codex/go`
  passed all four subtests (3.531s). Per mode, the new instrumented probe ran
  10,000 calls with independent caller backing and one with null input. It
  released the three slots and three joins in order before the next statement.
  The checked programs cross-linked for Linux. Both normally linked and
  checked executables matched 13 output lines per mode.
- Both `TestCompiler_OwnedCallInitializer/other_consumers` subtests passed
  (0.579s). They now require the third-join release for the standalone call
  and preserve the assignment and conditional-initializer assertions.
- `zig build test` discovered 223 entries. **205 passed**, **18 skipped**,
  and zero failed or errored (74.68s). The discard fixture matched 13 lines.
  The other 222 outcomes matched P0137 by status, expected and actual output,
  and error text. Report `test_results_20261207_130430_windows.json`.
- The Windows Go quick protocol from `codex/go`,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`,
  passed all **43** groups (243.892s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **196** probes
  (243.158s). The new cases measured 97 releases and zero live joins after
  16 calls per mode. All 194 previous release and survivor counts matched P0137.
- Zig 0.17.1 and re2c 3.0 passed 15/15 steps for
  `zig build --summary all` and
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
  The first sandboxed focused run could not access the Zig installation.
  Validation with the installed SDK reproduced the expected baseline failure
  and passed after the emitter change.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.047s).
- Go formatting, 16 changed local links and anchors, all 138 indexed pass
  records, staged diff review, and `git diff --check` passed. Logs are in
  `build/P0138-*.log`.

## Limits and handoff

Standalone call statements qualify through three returned joins over an
identity call. Fourth-join discards, direct Console output of the third join,
and general expression and argument ownership remain open, as do async and
exception unwinding. Local runtime checks used Windows. Linux cross-compilation
and cross-linking checked the target build. Eighteen Dream entries remain
skipped because they lack test annotations.

Verify P0138 publication and both exact-commit CI jobs, then audit original
third-join lifetime through both direct Console writers. Check once-only
argument evaluation and independent caller backing in ordinary and module-entry
compilation.
