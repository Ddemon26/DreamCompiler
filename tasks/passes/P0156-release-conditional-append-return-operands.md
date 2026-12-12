# P0156 — Release the selected factory join in a direct append return

- Date: 2026-12-12 UTC
- Task: T011
- Parent checkpoint: `fef459a78da793db5cbf5aa1ad544ca9feeeb31d` (P0155)
- Commit lookup: exact `Pass-ID: P0156` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `return (target += (test ? first(source) : second(source)));`, the selected
fourth join and the source local could remain live until shutdown. The
synchronous string return path now uses the owned append helper when both
branches of a single conditional meet the existing factory proof. The condition
and selected factory call run once. The helper reads the destination after
those effects, installs the concatenation, and releases the selected join
before return cleanup. The installed value reaches the caller.

The [Dream fixture](../../tests/basics/memory/owned_conditional_fourth_identity_join_return.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover both branches with
ordinary and imported factories, evaluation order, target replacement, null
input, local cleanup, and caller lifetimes. The mixed borrowed and owned
conditional still emits the ordinary append helper. See the [ownership
rule](../../docs/development/string-ownership.md#direct-append-returns-with-a-conditional-factory-operand-p0156).

## Validation

- The clean, attached checkout matched the fetched remote at P0155.
  Both [P0155 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48917060716)
  passed at the parent SHA on Windows and Ubuntu.
- The new Go regression failed before the fix in both modes at the missing
  owned append (0.836s, `-count=1`). Both baseline probes recorded 129 releases
  and 48 live allocations after 16 returns (5.426s).
- Three focused Go subtest groups passed in both modes (7.502s, `-count=1`).
  In both new checked programs, 33 releases left four returned strings live.
  The checked programs also cross-linked for Linux.
- The `conditional_fourth_identity_parameter_join_append_return` case in
  `codex/python/owned_result_audit.py` passed both probes (2.371s).
  Each recorded 161 releases with only the 16 returned strings live.
- `zig build test` discovered 234 entries on Windows. **216 passed**,
  **18 skipped**, and zero failed or errored (98.90s). The new fixture matched
  ten output lines. All 233 prior outcomes matched P0155 by status, expected
  and actual output, and error text. Report `test_results_20261212_010105_windows.json`.
- The Windows `build_and_test.ps1 quick` protocol from `codex/go` passed
  all 43 groups, including 173 append subtests (280.644s, `-count=1`).
- Python runner tests passed 5/5 (0.047s). The Windows build and Linux
  cross-build (`zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`)
  passed 15/15 steps each with Zig 0.17.1 and re2c 3.0.
- Go formatting, diff checks, 14 changed local links and anchors, and all
  156 pass-index links passed.

## Limits and handoff

Eighteen Dream entries lack test annotations. Runtime checks ran on Windows.
An operand with mixed ownership, an unproven factory, or nested conditionals
stays outside the conditional factory proof. General expression and argument
ownership, async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs. Audit a direct append return
that selects between a proven fourth-join factory and a proven borrowed identity
result. Check selective release, caller backing, and return transfer in both modes.
