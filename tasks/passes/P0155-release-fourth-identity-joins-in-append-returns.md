# P0155 — Release a fourth borrowed identity join in a direct append return

- Date: 2026-12-12 UTC
- Task: T011
- Parent checkpoint: `82ada2a0afe3b53125aae5f73eae490200f2d21f` (P0154)
- Commit lookup: exact `Pass-ID: P0155` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (target += joinedFourTimes(source));`, the original fourth join
and other owned locals could remain live until shutdown. The synchronous
string return path now accepts the existing fourth-join proof. It evaluates
the factory once, appends to the target as it exists after argument evaluation,
and releases the fourth join. Return cleanup releases other eligible locals
and transfers the installed concatenation to the caller.

The [Dream fixture](../../tests/basics/memory/owned_fourth_identity_join_return.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover ordinary and
imported factories, an unbraced conditional return, an argument that replaces
the destination, a source local released after concatenation, null input, and
caller backing and result lifetimes. A direct borrowed identity result and an
operand that is already a fifth join use ordinary append emission. The
earlier third-join regression also checks generated C for a fourth operand.
Its assertion now expects the owned helper, and its runtime expectations
are unchanged. See the
[ownership rule](../../docs/development/string-ownership.md#direct-append-returns-with-a-fourth-join-from-an-identity-call-p0155).

## Validation

- The clean, attached checkout matched the approved remote at P0154. Both
  [P0154 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48865218782)
  passed at the parent SHA.
- On P0154 the new Go regression failed at the missing owned append in both
  modes (0.889s, `-count=1`). Both allocation probes measured 129 releases
  and 48 live allocations after 16 returns (9.885s).
- Three focused Go groups passed in both modes (7.299s, `-count=1`). Each new
  checked program measured 32 releases and three returned joins live before
  shutdown. Both checked programs cross-linked for Linux.
- Selecting `fourth_identity_parameter_join_append_return` from `CASES` in
  `codex/python/owned_result_audit.py` passed both probes (1.994s). Each recorded
  161 releases with only the 16 returned strings live before shutdown.
- `zig build test` discovered 233 Dream entries on Windows. **215 passed**,
  **18 skipped**, and zero failed or errored (67.06s). The new fixture matched
  six output lines. All 232 prior outcomes matched P0154 by status, expected
  and actual output, and error text. Report
  `test_results_20261211_190134_windows.json`.
- From `codex/go`, the Windows `build_and_test.ps1 quick` protocol passed all
  43 groups, including 170 append subtests (211.273s, `-count=1`).
- Zig 0.17.1 and re2c 3.0 passed the Windows build and Linux cross-build
  (`-Dtarget=x86_64-linux-gnu --prefix build/linux`), 15/15 steps each.
  `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  five tests (0.057s).
- Go formatting, diff checks, 13 changed local links and anchors, and all
  155 pass-index links passed.

## Limits and handoff

Eighteen Dream entries lack test annotations. Runtime checks ran on Windows.
The proof for consuming a factory result still ends at four joins, so a
caller may retain a returned fifth join until shutdown. General expression
and argument ownership, async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs. Audit a direct append
return with a conditional operand that selects between two proven
fourth-join factories. Check selected-branch evaluation, release before local
cleanup, and transfer of the installed concatenation in both modes.
