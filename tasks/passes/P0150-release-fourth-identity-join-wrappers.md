# P0150 — Release a fourth borrowed identity join after proven Console wrappers

- Date: 2026-12-10 UTC
- Task: T011
- Parent checkpoint: `bb40833ac25aca32d7b80dee4e36fb8209ff682b` (P0149)
- Commit lookup: exact `Pass-ID: P0150` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `show(joinedFourTimes(source));` statement left the original
fourth join live until shutdown. The statement emitter now applies the
fourth-join factory proof when the wrapper is a synchronous void free
function whose only statement passes its scalar string parameter to
`Console.Write` or `Console.WriteLine`. The factory and its arguments run
once. The wrapper receives the original allocation. The caller releases it
after the wrapper returns and can still read its backing.

The [Dream fixture](../../tests/basics/memory/owned_call_argument.dr),
[Go checks](../../codex/go/owned_call_argument_test.go), and
[C harness](../../codex/c/owned_call_argument_harness.c) cover both writers,
null input, once-only evaluation, and release of the original pointer before
the next statement. The module lifetime case calls imported wrappers and an
imported factory. The module controls check same-named consumers with
different bodies. See the
[ownership rule](../../docs/development/string-ownership.md#console-wrappers-for-a-fourth-join-from-an-identity-call-p0150).

## Validation

- The clean, attached checkout matched fetched P0149. Both
  [P0149 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48563987696)
  passed at that SHA.
- On P0149 the four focused lifetime and emission subtests failed as
  expected (9.833s, `-count=1`). The harness found the original allocation
  live when the next statement read caller backing. Two baseline allocation
  probes measured 113 releases and 16 live joins after 16 wrapper calls per
  mode (1.688s).
- From `codex/go`, `go test -count=1 -json -run
  '^TestCompiler_OwnedCall(Argument|Discard|Assignment|Initializer)$' .`
  passed 153 subtests (14.272s). Each instrumented lifetime test checked
  both wrappers in 10,000 iterations with live caller backing and one with
  null input. Normally linked and instrumented executables matched 44
  output lines per mode. Both harnesses cross-linked for Linux.
- Selecting `fourth_identity_parameter_join_wrapper` from `CASES` in
  `codex/python/owned_result_audit.py` passed both probes. Each measured
  129 releases and zero live joins after 16 wrapper calls (1.720s total).
- `zig build test` discovered 228 entries. **210 passed**, **18 skipped**,
  and zero failed or errored (52.65s). The extended fixture matched 44 lines.
  The other 227 outcomes matched P0149 in status, expected and actual output,
  and error text. Report `test_results_20261210_125936_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups (186.695s in
  `go test -count=1`).
- With Zig 0.17.1 and re2c 3.0, the Windows build and Linux cross-build
  (`-Dtarget=x86_64-linux-gnu --prefix build/linux`) passed 15/15 steps.
  `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed all five tests (0.041s).
- Go formatting, 15 changed local links and anchors, all 150 pass index
  links, and diff checks passed. Logs are in `build/P0150-*.log`.

## Limits and handoff

Eighteen Dream entries lack test annotations and remain skipped. Runtime
checks ran on Windows. Linux checks cross-compiled the compiler and
cross-linked the harnesses. Forwarding wrappers and conditional arguments
use their ordinary emission. General expression and argument ownership,
async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs. Then audit a complete
append of the fourth join to an owned scalar. Check the read of the
destination after argument evaluation, release of the original join after
installation, and survival of independent caller backing.
