# P0141 - Release a third borrowed identity join after a complete append

- Date: 2026-12-08 UTC
- Task: T011
- Parent checkpoint: `0591b808cf82810f4eac78ae7281f783f5a5fd38` (P0140)
- Commit lookup: exact `Pass-ID: P0141` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `target += joinedThrice(source);` on an owned scalar string
left the factory's original third join live until shutdown. Complete append
statements now use the existing
[third-join factory proof](../../docs/development/string-ownership.md#scalar-initializers-that-adopt-a-third-join-from-an-identity-call-p0136).
The statement evaluates the factory and its arguments once, reads the current
target, installs the concatenation, and releases the original third join.
The factory releases the two intermediate joins. The caller keeps its backing.

The [Dream fixture](../../tests/basics/memory/owned_third_identity_join_append.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover ordinary and
imported factories, an argument that replaces the destination, and null input.
Controls cover `for` updates, direct Console append expressions, and a fourth
join. The earlier second-join fixture still checks ordinary emission in a
`for` update. Its complete third-join append now expects a release.
See the [complete append rule](../../docs/development/string-ownership.md#complete-appends-with-a-third-join-from-an-identity-call-p0141).

## Validation

- The approved checkout was clean and attached. It matched fetched P0140,
  and the [Windows and Ubuntu CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/48016946194)
  passed at that SHA.
- Against P0140, both new Go cases found the release block missing (0.825s).
  Allocation probes measured 113 releases and 16 live joins after 16 appends
  per mode (10.567s). The first probe attempt was retried with access to
  the installed Zig SDK after the sandboxed invocation failed to locate it.
- With the fix, the new Go cases passed. The existing second-join cases
  initially still expected fallback for a complete third-join append. After
  updating that emission assertion, the focused `TestCompiler_AppendedStrings`
  run covering first, second, and third join operands passed all six mode
  checks (8.125s, `-count=1`). Both new cases cross-linked the checked program
  for Linux, checked 80,017 releases and zero live allocations before
  shutdown, and matched five output lines with both checked and normal builds.
- `zig build test` discovered **224** entries. **206 passed**, **18 skipped**,
  and zero failed or errored (71.65s). The new fixture matched five lines.
  All 223 prior outcomes matched P0140 by status, expected and actual output,
  and error text. Report `test_results_20261208_070445_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (229.624s, `-count=1`).
  The append group passed all 143 subtests.
- `python codex/python/owned_result_audit.py` passed all **202** probes
  (235.325s). The two new probes measured 129 releases and zero live joins
  after 16 appends per mode. All 200 prior allocation measurements matched P0140.
- Zig 0.17.1 and re2c 3.0 passed 15/15 steps each for the Windows
  `zig build --summary all` and Linux
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
  The Python runner tests passed 5/5 (0.051s)
  with `python -m unittest discover -s codex/python -p test_test_manager.py`.
- Go formatting, 15 changed local links and anchors, all 141 indexed pass
  records, staged diff review, and `git diff --check` passed. Logs are in
  `build/P0141-*.log`.

## Limits and handoff

This change applies to complete append statements on owned scalar strings.
Appends of the third join inside snapshot initializers, Console arguments,
wrappers, and returns still need separate coverage. A fourth join over the
borrowed identity call, general expression and argument ownership, async, and
exception unwinding remain open.
Eighteen Dream entries remain skipped because they lack test annotations.
Local runtime checks used Windows. The compiler was cross-built and checked
programs were cross-linked for Linux.

Verify P0141 publication and both exact-commit CI jobs. Then audit
`string snapshot = (target += joinedThrice(source));` in both compilation modes,
checking release of the original third join and independent ownership of the
updated target and snapshot.
