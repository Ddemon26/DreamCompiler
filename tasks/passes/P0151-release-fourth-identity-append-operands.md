# P0151 — Release a fourth borrowed identity join after a complete append

- Date: 2026-12-11 UTC
- Task: T011
- Parent checkpoint: `cfd1b76970d39cb73b162e8f6b9a077440e4c2b6` (P0150)
- Commit lookup: exact `Pass-ID: P0151` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `target += joinedFourTimes(source);` on an owned scalar string
left the original fourth join live until shutdown. The complete statement now
uses the existing fourth-join factory proof. It evaluates the factory and its
arguments once, reads the current destination, installs the concatenation,
and releases the original fourth join. The factory releases the three
intermediate joins, and the caller keeps its backing.

The [Dream fixture](../../tests/basics/memory/owned_fourth_identity_join_append.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover an argument that
replaces the target, once-only evaluation, null input, and independent caller
backing. The module-entry case imports the factories. The earlier third-join
fixture checks the new release in its complete fourth-join append. The new
fixture checks ordinary emission in a `for` update, a direct Console append
expression, and a complete append with a fifth join. See the
[complete append rule](../../docs/development/string-ownership.md#complete-appends-with-a-fourth-join-from-an-identity-call-p0151).

## Validation

- The clean, attached checkout matched fetched P0150. Both
  [P0150 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48635419166)
  passed at that SHA.
- On P0150, both new Go mode checks found the release block missing (1.032s,
  `-count=1`). Both allocation probes measured 145 releases and 16 live joins
  after 16 appends per mode (10.664s).
- From `codex/go`, `go test -count=1 -json -run
  '^TestCompiler_AppendedStrings$' .` passed 158 subtests (117.812s). Each new
  mode verified 100,021 releases and zero live allocations before shutdown
  following 10,000 repeated appends, the destination replacement, and the
  null case. Both modes matched five output lines with the checked and
  normally linked executables, and both checked programs cross-linked for Linux.
- Selecting `fourth_identity_parameter_join_append_operand` from `CASES` in
  `codex/python/owned_result_audit.py` passed both probes (2.204s). Each measured
  161 releases and zero live joins after 16 appends.
- `zig build test` discovered 229 entries. **211 passed**, **18 skipped**,
  and zero failed or errored (67.97s). The new fixture matched five lines.
  All 228 prior outcomes matched P0150 by status, expected and actual output,
  and error text.
  Report `test_results_20261210_190700_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups (303.392s, `-count=1`),
  including all 158 append subtests.
- With Zig 0.17.1 and re2c 3.0, the Windows build and Linux cross-build
  (`-Dtarget=x86_64-linux-gnu --prefix build/linux`) passed 15/15 steps each.
  `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  all five tests (0.045s).
- Go formatting, 13 changed local links and anchors, all 151 pass index links,
  and diff checks passed. Logs are in `build/P0151-*.log`.

## Limits and handoff

Eighteen Dream entries lack test annotations. Runtime checks ran on Windows.
General expression and argument ownership, async, and exception unwinding
remain open.

Verify publication and both exact-commit CI jobs. Then audit
`string snapshot = (target += joinedFourTimes(source));` in ordinary and module
entry sources. Check post-argument destination reads, release of the original
join, and independent ownership of the snapshot and updated target.
