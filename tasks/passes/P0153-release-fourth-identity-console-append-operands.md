# P0153 — Release a fourth borrowed identity join before printing an append

- Date: 2026-12-11 UTC
- Task: T011
- Parent checkpoint: `e28c16322eb0b8f93ca87c288262310e7767934e` (P0152)
- Commit lookup: exact `Pass-ID: P0153` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `Console.Write(target += joinedFourTimes(source));` or
`Console.WriteLine(target += joinedFourTimes(source));` retained the original
fourth join until shutdown. Direct Console append emission now uses the existing
fourth-join factory proof and owned append helper. The factory and its arguments
run once. The helper reads the current target, installs the concatenation, and
releases the original join before the writer receives the installed value.

The [Dream fixture](../../tests/basics/memory/owned_fourth_identity_join_console.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover both writers,
ordinary and imported factories, an argument that replaces the target,
null input, reuse of the updated target, and live caller backing. The generated-C
checks verify both writer calls, the release inside the append helper, and ordinary
emission for a direct borrowed operand or a fifth join. Two earlier regression
fixtures already contain direct Console appends whose fourth join now qualifies.
Their C assertions expect the owned helper, and their runtime checks are unchanged.
See the [ownership rule](../../docs/development/string-ownership.md#console-output-of-appends-with-a-fourth-join-from-an-identity-call-p0153).

## Validation

- The clean, attached checkout matched fetched P0152. Both
  [P0152 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48742548324)
  passed at the parent SHA.
- On P0152, both new Go modes reported the missing owned append (0.719s,
  `-count=1`). Both baseline allocation probes measured 145 releases and
  16 live joins after 16 direct Console appends (8.789s). The first baseline
  probe invocation could not access the Zig installation in the sandbox.
  Compiler checks using that SDK ran with escalation.
- Three focused Go groups passed in both modes (6.241s, `-count=1`).
  Each new mode checked 32 releases, zero live allocations before shutdown,
  and seven output lines in both checked and normally linked programs.
  Both checked programs cross-linked for Linux.
- Selecting `fourth_identity_parameter_join_append_console` from `CASES` in
  `codex/python/owned_result_audit.py` passed both probes (1.796s).
  Each measured 161 releases and zero live joins after 16 direct Console appends.
- `zig build test` discovered 231 entries. **213 passed**, **18 skipped**,
  and zero failed or errored (55.50s). The new fixture matched seven lines.
  All 230 prior outcomes matched P0152 by status, expected and actual output,
  and error text. Report `test_results_20261211_070756_windows.json`.
- From `codex/go`, the Windows `build_and_test.ps1 quick` protocol passed all
  43 groups, including 164 append subtests (199.412s, `-count=1`).
- With Zig 0.17.1 and re2c 3.0, the Windows build and Linux cross-build
  (`-Dtarget=x86_64-linux-gnu --prefix build/linux`) passed 15/15 steps each.
  `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed all five tests (0.042s).
- Go formatting, diff checks, 13 changed local links and anchors, and all
  153 pass-index links passed.

## Limits and handoff

Eighteen Dream entries lack test annotations. Runtime checks ran on Windows.
General expression and argument ownership, async, and exception unwinding
remain open.

Verify publication and both exact-commit CI jobs. Then audit
`view(target += joinedFourTimes(source));` for proven wrappers around both
Console writers in ordinary and module entry sources. Check post-argument target
reads, release before wrapper entry, and survival of the target and caller backing.
