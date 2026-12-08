# P0142 — Release a third borrowed identity join in a snapshot initializer

- Date: 2026-12-08 UTC
- Task: T011
- Parent checkpoint: `ad17a48605f0a442b2f84e3606adb8c9790ca2e1` (P0141)
- Commit lookup: exact `Pass-ID: P0142` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `string snapshot = (target += joinedThrice(source));`, the initializer
left the factory's original third join live until shutdown. The declaration
emitter now applies the existing
[third-join factory proof](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-third-join-from-an-identity-call-p0136)
when an append to an owned scalar string initializes a snapshot. It uses the
existing append helper to install the concatenation and release the third
join before copying the installed value. The call and its arguments evaluate
once, and the helper reads the target after argument evaluation.

The [Dream fixture](../../tests/basics/memory/owned_third_identity_join_initializer.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover 10,000 repeated
snapshots, target replacement during argument evaluation, const and
`for`-header declarations, null input, and caller backing. They check that
the snapshot survives target replacement and that the target survives
snapshot cleanup. The module-entry case imports the factories. Controls
check ordinary append emission for a directly borrowed result and a fourth
join. The earlier second-join fixture now expects the third join to be
released in its uncalled control function. See the
[snapshot initializer rule](../../docs/development/string-ownership.md#snapshot-initializers-with-a-third-join-from-an-identity-call-p0142).

## Validation

- The approved checkout was clean and attached, with no unpublished pass.
  Fetch matched P0141. Both [Windows and Ubuntu jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48078883489)
  passed at that exact SHA.
- Against P0141, both new Go cases reported the missing ownership emission
  (0.922s, `-count=1`). Two checked allocation probes measured 145 releases
  and 16 live joins after 16 snapshots per mode (10.896s).
- With the fix, the six focused `TestCompiler_AppendedStrings` snapshot mode
  checks passed (8.714s, `-count=1`). Both new cases checked 100,028 releases,
  zero live allocations before shutdown, exact output, and Linux cross-linking.
- `zig build test` discovered 225 entries. 207 passed, 18 were skipped, and
  zero failed or errored (80.07s). The new fixture matched eight lines. All
  224 prior outcomes matched P0141. Report `test_results_20261208_130654_windows.json`.
- The Windows Go quick protocol passed all 43 groups (240.234s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all 204 probes
  (239.556s). The two new probes each measured 161 releases and zero live
  joins after 16 snapshots. All 202 prior measurements matched P0141.
- `zig build --summary all` and `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps each with Zig 0.17.1 and re2c 3.0.
- `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  5/5 tests (0.043s).
- `gofmt -l` found no changes. Local link validation covered 15 changed links
  and anchors and all 142 indexed pass records. `git diff --check` passed.

## Limits and handoff

The change covers scalar snapshot declarations for the existing bounded
factory proof. Direct Console output of these appends, wrapper append arguments,
and direct append returns have separate ownership rules. General expression
ownership, async, and exception unwinding remain open. Windows validation ran
locally. The Linux cross-build and checked-program cross-links verify compilation
and linking, with native Linux execution pending exact-commit CI.

Verify publication and both native CI jobs. Then audit
`Console.Write(target += joinedThrice(source))` and
`Console.WriteLine(target += joinedThrice(source))` in ordinary and module-entry
compilation, checking release before each writer and preservation of the target
and caller backing.
