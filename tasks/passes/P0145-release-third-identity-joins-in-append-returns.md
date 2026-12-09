# P0145 — Release a third borrowed identity join in a direct append return

- Date: 2026-12-09 UTC
- Task: T011
- Parent checkpoint: `6867ff4ddfca1fc437899814ca1f8f53cb8e685f` (P0144)
- Commit lookup: exact `Pass-ID: P0145` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

`return (target += joinedThrice(source));` could leave the original third join
and other owned locals live until shutdown. The return emitter now applies the
[third-join factory proof](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-third-join-from-an-identity-call-p0136)
when a synchronous string function appends to an owned scalar local outside
an active exception scope. The call and its arguments evaluate once. The
append reads the updated target, installs the concatenation, and releases
the operand. Return cleanup releases other eligible locals and preserves
the concatenation for the caller.

The [Dream fixture](../../tests/basics/memory/owned_third_identity_join_return.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover an unbraced return,
target replacement during argument evaluation, null input and target, and
survival of the returned concatenation and caller backing. The module-entry
case imports the factories and returning functions. The prior second-join
regression now expects owned emission for its third-join control. The new
regression checks ordinary emission for a fourth-join operand. See the
[return rule](../../docs/development/string-ownership.md#direct-append-returns-with-a-third-join-from-an-identity-call-p0145).

## Validation

- The clean, attached checkout matched fetched P0144. Both
  [P0144 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48259739034)
  passed at the exact parent SHA.
- On the baseline compiler, both new Go modes failed on missing owned
  emission (0.802s, `-count=1`). The two isolated baseline allocation probes
  matched the expected output and measured 97 releases and 48 live allocations
  after 16 calls per mode (4.652s).
- Fourteen focused Go mode checks passed after the patch (16.592s,
  `-count=1`). The two new cases checked exact output, Linux cross-linking,
  26 releases, and three final joins live before shutdown per mode.
- The two focused allocation probes passed (2.427s). Each measured
  129 releases and 16 live allocations after 16 calls. Only the returned
  concatenations survived at that checkpoint.
- `zig build test` discovered 228 entries. 210 passed, 18 were skipped, and
  zero failed or errored (70.79s). All 227 prior outcomes matched P0144 by
  status, expected and actual output, and error text. The new fixture matched
  six lines. Report `test_results_20261209_070357_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups (229.022s, `-count=1`).
- Baseline and patched `zig build --summary all` and the patched
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps with Zig 0.17.1 and re2c 3.0.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.042s).
- Go formatting, 15 changed local links and anchors, all 145 indexed
  pass records, staged diff review, and `git diff --check` passed.

## Limits and handoff

Eighteen unannotated entries remain skipped. Local runtime checks used Windows.
The Linux cross-build and focused cross-link checks verify compilation and
linking. Native Linux execution awaits exact-commit CI. The allocation audit
selected the two P0145 probes. General expression and argument ownership,
async, and exception unwinding remain open.

Verify publication and both native CI jobs. Audit direct scalar initialization
from a fourth join over a borrowed identity result. Check adoption of the
original allocation, cleanup of the three intermediate joins, and survival
of caller backing in both compilation modes.
