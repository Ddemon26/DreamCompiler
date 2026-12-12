# P0157 — Release a selected factory join paired with a borrowed identity result

- Date: 2026-12-12 UTC
- Task: T011
- Parent checkpoint: `6f50cc9bf75a5058d3c16036d0530232d10c3d9d` (P0156)
- Commit lookup: exact `Pass-ID: P0157` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (target += (test ? factory(source) : identity(backing)));`, the
ordinary append left the owned factory result and other eligible locals live
until shutdown. A synchronous return outside exception regions now qualifies a
single conditional with a proven factory call and a proven identity call on
an owned scalar local or unchanged string parameter. The condition chooses the
append helper and evaluates only the selected operand. The owned helper releases
the factory result after concatenation. With the borrowed branch, the usual
backing lifetime applies. Both paths release other eligible locals and transfer
the installed concatenation.

The [Dream fixture](../../tests/basics/memory/owned_mixed_fourth_identity_join_return.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) exercise either branch
order, a factory argument that overwrites the target, a borrowed alias of the
target, caller backing, null input, and an unproven branch that uses ordinary
append emission. See the
[ownership rule](../../docs/development/string-ownership.md#direct-append-returns-with-a-mixed-conditional-operand-p0157).

## Validation

- The clean, attached checkout matched the fetched remote at P0156. The
  [P0156 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/48950459868)
  passed on Windows and Ubuntu at the parent SHA.
- The new Go regression failed before the fix in both modes at the missing
  branch-specific generated append (0.872s, `-count=1`). Both baseline probes
  recorded 73 releases and 40 live allocations after 16 returns (10.313s).
- Four focused Go groups passed in both modes (10.310s, `-count=1`). The new
  checked programs each recorded 27 releases with five returned strings live
  before shutdown. Both programs cross-linked for Linux.
- The mixed allocation probe recorded 97 releases with 16 returned strings live
  in each mode. Both P0156 conditional probes still recorded 161 releases
  and 16 live strings. All four probes passed (4.548s).
- `zig build test` discovered 235 entries on Windows. **217 passed**,
  **18 skipped**, and zero failed or errored (74.24s). The new fixture matched
  ten lines. All 234 prior outcomes matched P0156 by status, expected and actual
  output, and error text. Report `test_results_20261212_071626_windows.json`.
- The Windows `build_and_test.ps1 quick` protocol from `codex/go` passed
  all 43 groups, including 176 append subtests (245.750s, `-count=1`).
- Python runner tests passed 5/5 (0.046s). The Windows build and Linux
  cross-build (`zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`)
  passed 15/15 steps each with Zig 0.17.1 and re2c 3.0.
- Go formatting, diff checks, 12 changed local links and anchors, and all
  157 pass-index links passed.

## Limits and handoff

Eighteen Dream entries lack test annotations. Local runtime checks ran on
Windows. The mixed case qualifies one conditional. General expression and
argument ownership, async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs. Audit a direct append return
with two levels of conditional selection among proven factory and identity
calls. Check selected-branch evaluation, release, and result transfer in both modes.
