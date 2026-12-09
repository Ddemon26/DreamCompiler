# P0143 — Release a third borrowed identity join before printing an append

- Date: 2026-12-09 UTC
- Task: T011
- Parent checkpoint: `f79a9181f29c3923e5480d5bac06d307a2c2f300` (P0142)
- Commit lookup: exact `Pass-ID: P0143` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

`Console.Write(target += joinedThrice(source));` and its `WriteLine`
counterpart left the original third join live until shutdown. The statement
emitter now uses the existing
[third-join factory proof](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-third-join-from-an-identity-call-p0136)
for appends to owned scalar strings in either direct writer. It evaluates the
factory once, appends to the target's value after argument evaluation, and
releases the original third join before passing the installed value to the writer.

The [Dream fixture](../../tests/basics/memory/owned_third_identity_join_console.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover both writers, target
replacement during argument evaluation, once-only side effects, null input, and
continued use of the target and caller backing. The module-entry case imports
the factories. Two earlier Go fixtures now expect owned emission for their
third-join Console controls. The new fixture checks ordinary emission for
directly borrowed results and a fourth join. See the
[Console append rule](../../docs/development/string-ownership.md#console-output-of-appends-with-a-third-join-from-an-identity-call-p0143).

## Validation

- The clean local checkout matched fetched P0142 with zero commits ahead or
  behind. Both [P0142 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48151674257)
  passed at that exact SHA. The schedule already uses the local project directory.
- Against P0142, both new Go cases failed on the missing ownership emission
  (0.755s, `-count=1`). Two allocation probes measured 105 releases and 16
  live joins after 16 printed appends per mode, with exact output (4.564s).
- Fourteen focused Go mode checks passed (15.394s, `-count=1`). Both new cases
  checked 26 releases, zero live allocations before shutdown, exact output,
  and Linux cross-linking. Generated C verifies the release occurs before
  each writer receives the installed value.
- `zig build test` discovered 226 entries. 208 passed, 18 were skipped, and
  zero failed or errored (63.18s). All 225 prior outcomes matched P0142, and
  the new fixture matched seven lines. Report `test_results_20261208_190106_windows.json`.
- The Windows Go quick protocol passed all 43 groups (200.369s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all 206 probes (213.658s).
  Both new probes measured 121 releases and zero live allocations after 16
  printed appends per mode. All 204 prior measurements matched P0142.
- Baseline and patched `zig build --summary all` and the patched
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps with Zig 0.17.1 and re2c 3.0.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.042s).
- Go formatting, local links and anchors, the 143 indexed pass records,
  and `git diff --check` passed.

## Limits and handoff

Eighteen unannotated entries remain skipped. Local runtime checks used Windows.
The Linux cross-build verifies compilation and linking. Native Linux execution
awaits exact-commit CI.
Wrapper append arguments, direct append returns, general expression ownership,
async, and exception unwinding remain open.

Verify publication and both native CI jobs. Audit
`show(target += joinedThrice(source));` for proven wrappers of either Console
writer. Check release of the third join before the wrapper receives the
installed value, and preservation of the target and caller backing in ordinary
and module-entry compilation.
