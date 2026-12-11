# P0154 — Release a fourth borrowed identity join before a Console wrapper runs

- Date: 2026-12-11 UTC
- Task: T011
- Parent checkpoint: `9b425c6614383f5577ebb5336e9f8700f5e4474d` (P0153)
- Commit lookup: exact `Pass-ID: P0154` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete call such as `view(target += joinedFourTimes(source));` left the
original fourth join live until shutdown. An append passed to a proven wrapper
for either Console writer now uses the existing fourth-join factory proof and
owned append helper. The factory and its arguments run once. The helper reads
the current owned scalar target, installs the concatenation, and releases the
fourth join before entering the wrapper. The target keeps the installed value.

The [Dream fixture](../../tests/basics/memory/owned_fourth_identity_join_wrapper.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover both writers,
ordinary and imported factories and wrappers, a factory argument that replaces
the target, null input, continued target use, and live caller backing. Emission
checks retain the ordinary path for a directly borrowed operand, a fifth join,
and a wrapper with an extra statement. The earlier third-join fixture already
tested the fourth join in generated C. Its assertion now expects the owned
helper, and its runtime expectations are unchanged. See the
[ownership rule](../../docs/development/string-ownership.md#console-wrapper-append-arguments-with-a-fourth-join-from-an-identity-call-p0154).

## Validation

- The clean, attached checkout matched the approved remote at P0153. Both
  [P0153 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48799762558)
  passed at the parent SHA.
- Against P0153, the new Go regression failed at the missing owned append in
  both modes (0.766s, `-count=1`). Both allocation probes measured 145 releases
  and 16 live joins after 16 wrapper appends (8.68s).
- Three focused Go groups passed in both modes (6.416s, `-count=1`). Each new
  checked program measured 32 releases and zero live allocations before
  shutdown. Both checked programs cross-linked for Linux.
- Selecting `fourth_identity_parameter_join_wrapper_append` from `CASES` in
  `codex/python/owned_result_audit.py` passed both probes (1.830s). Each
  measured 161 releases and zero live joins after 16 wrapper appends.
- `zig build test` discovered 232 Dream entries on Windows. **214 passed**,
  **18 skipped**, and zero failed or errored (56.89s). The new fixture matched
  seven output lines. All 231 prior outcomes matched P0153 by status, expected
  and actual output, and error text. Report
  `test_results_20261211_130155_windows.json`.
- From `codex/go`, the Windows `build_and_test.ps1 quick` protocol passed all
  43 groups, including 167 append subtests (210.172s, `-count=1`).
- Zig 0.17.1 and re2c 3.0 built the Windows compiler and passed the Linux
  cross-build (`-Dtarget=x86_64-linux-gnu --prefix build/linux`), 15/15 steps each.
  `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  all five tests (0.040s).
- Go formatting, diff checks, 13 changed local links and anchors, and all
  154 pass-index links passed.

## Limits and handoff

Eighteen Dream entries lack test annotations. Runtime checks ran on Windows.
General expression and argument ownership, async, and exception unwinding
remain open.

Verify publication and both exact-commit CI jobs. Then audit
`return (target += joinedFourTimes(source));` in ordinary and module entry
sources for post-argument target reads, release before local cleanup, transfer
of the installed concatenation, and borrowed backing lifetime.
