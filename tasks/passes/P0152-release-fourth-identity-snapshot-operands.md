# P0152 — Release a fourth borrowed identity join in a snapshot initializer

- Date: 2026-12-11 UTC
- Task: T011
- Parent checkpoint: `25fb918efaf5c370bec33fd7d3baa98740b37393` (P0151)
- Commit lookup: exact `Pass-ID: P0152` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A direct `string snapshot = (target += joinedFourTimes(source));`
initializer retained the original fourth join until shutdown. The
initializer now uses the existing fourth-join factory proof and owned
append helper. It evaluates the factory and its arguments once, appends
to the current owned scalar target, releases the original join after
installing the concatenation, and copies the installed value into
independent snapshot storage.

The [Dream fixture](../../tests/basics/memory/owned_fourth_identity_join_initializer.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover ordinary and
imported factories, const and `for`-header snapshots, argument replacement
of the target, null input, and live independent caller backing. The
snapshot survives target replacement, and the target survives snapshot
cleanup. A direct borrowed result and a fifth join still use the ordinary
copied-append path. The third-join regression now expects the existing
fourth-join example to release its operand. See the
[snapshot initializer rule](../../docs/development/string-ownership.md#snapshot-initializers-with-a-fourth-join-from-an-identity-call-p0152).

## Validation

- The clean, attached checkout matched fetched P0151. Both
  [P0151 native CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48696325260)
  passed at that SHA.
- On P0151, both new Go mode checks found the owned append missing
  (0.750s, `-count=1`). The focused baseline probes measured 177 releases
  and 16 live joins after 16 snapshots per mode (9.964s).
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^(third|fourth)_borrowed_identity_join_initializer$' .`
  passed both initializer groups in both modes (5.150s). Each new mode
  checked 120,034 releases, zero live allocations before shutdown, and
  eight output lines in both the checked and normally linked executables.
  Both new checked programs cross-linked for Linux.
- Selecting `fourth_identity_parameter_join_snapshot` from `CASES` in
  `codex/python/owned_result_audit.py` passed both probes (1.998s). Each
  checked 193 releases and zero live joins after 16 snapshots.
- `zig build test` discovered 230 entries. **212 passed**, **18 skipped**,
  and zero failed or errored (64.72s). The new fixture matched eight lines.
  All 229 prior outcomes matched P0151 by status, expected and actual
  output, and error text.
  Report `test_results_20261211_010618_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all 43 groups (231.379s, `-count=1`),
  including all 161 append subtests.
- With Zig 0.17.1 and re2c 3.0, the Windows build and Linux cross-build
  (`-Dtarget=x86_64-linux-gnu --prefix build/linux`) passed 15/15 steps each.
  `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  all five tests (0.034s).
- Go formatting, 13 changed local links and anchors, all 152 pass-index
  links, and diff checks passed. Logs are in `build/P0152-*.log`.

## Limits and handoff

Eighteen Dream entries lack test annotations. Runtime checks ran on Windows.
General expression and argument ownership, async, and exception unwinding
remain open.

Verify publication and both exact-commit CI jobs. Then audit direct
`Console.Write(target += joinedFourTimes(source));` and
`Console.WriteLine(target += joinedFourTimes(source));` in ordinary and
module entry sources. Check post-argument destination reads, release of
the original fourth join before output, and survival of target and caller backing.
