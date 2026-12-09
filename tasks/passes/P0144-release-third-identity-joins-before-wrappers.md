# P0144 — Release a third borrowed identity join before a Console wrapper receives an append

- Date: 2026-12-09 UTC
- Task: T011
- Parent checkpoint: `7d6954cce161510b02b6e781415d5b921f22f0b2` (P0143)
- Commit lookup: exact `Pass-ID: P0144` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

`show(target += joinedThrice(source));` left the original third join live
until shutdown when `show` was a proven wrapper for either Console writer.
The statement emitter now uses the existing
[third-join factory proof](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-third-join-from-an-identity-call-p0136)
for this append. It evaluates the factory once, appends to the target's value
after argument evaluation, and releases the original third join before the
wrapper receives the installed value.

The [Dream fixture](../../tests/basics/memory/owned_third_identity_join_wrapper.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover both writers,
a target replaced during argument evaluation, once-only side effects, null
input, and continued use of the target and caller backing. The module-entry
case imports the factories and wrappers. The earlier second-join fixture
and wrapper context test now expect owned emission for their third-join
controls. The new fixture checks ordinary emission for directly borrowed
results, a fourth join, and a wrapper with an extra statement. See the
[wrapper append rule](../../docs/development/string-ownership.md#console-wrapper-append-arguments-with-a-third-join-from-an-identity-call-p0144).

## Validation

- The clean local checkout matched fetched P0143 with zero commits ahead or
  behind. Both [P0143 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48210701096)
  passed at that exact SHA.
- Against P0143, both new Go cases failed on the missing ownership emission
  (1.365s, `-count=1`). Both allocation probes measured 105 releases and 16
  live joins after 16 wrapped appends per mode, with exact output (8.804s).
- Sixteen focused Go mode checks passed (32.750s, `-count=1`). Both new
  cases checked 26 releases, zero live allocations before shutdown, exact
  output, and Linux cross-linking. Generated C verifies the release occurs
  before the wrapper receives the installed value.
- `zig build test` discovered 227 entries. 209 passed, 18 were skipped, and
  zero failed or errored (116.42s). All 226 prior outcomes matched P0143, and
  the new fixture matched seven lines. Report `test_results_20261209_010156_windows.json`.
- Both focused allocation probes passed (5.042s). Each measured 121 releases
  and zero live allocations after 16 wrapped appends. This audit run selected
  the two P0144 probes.
- The first Windows Go quick run failed only the two wrapper context checks
  (462.748s). They still expected ordinary append emission for an eligible
  third join. With that expectation corrected, both focused context checks
  passed (1.012s, `-count=1`).
- The complete Windows Go quick rerun passed all 43 groups (478.312s, `-count=1`).
- Baseline and patched `zig build --summary all` and the patched
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps with Zig 0.17.1 and re2c 3.0.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.071s).
- Go formatting, 16 changed local links and anchors, all 144 indexed pass
  records, and `git diff --check` passed.

## Limits and handoff

Eighteen unannotated entries remain skipped. Local runtime checks used Windows.
The Linux cross-build verifies compilation and linking. Native Linux execution
awaits exact-commit CI. Direct append returns, general expression ownership,
async, and exception unwinding remain open.

Verify publication and both native CI jobs. Audit
`return (target += joinedThrice(source));` from a synchronous function with
an owned scalar local. Check release of the third join, survival of the
returned concatenation, and preservation of caller backing in ordinary and
module-entry compilation.
