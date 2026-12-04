# P0123 - Release borrowed identity joins in appends printed by Console

- Date: 2026-12-04 UTC
- Task: T011
- Parent checkpoint: `2ba12fe0ca9a3c3429cc63edd5dc1f4ca2a58df4` (P0122)
- Commit lookup: exact `Pass-ID: P0123` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `Console.Write(target += joined(source));` and its `WriteLine` counterpart,
the original factory join stayed live until shutdown when the factory appended
an identity call on an unchanged string parameter. The direct Console statement
now applies the existing factory proof to its append operand. The factory call
and its arguments evaluate once. The append reads the current target, installs
the concatenation, and releases the original join. The writer reads the newly
installed value, which stays owned by the target.

The [Dream fixture](../../tests/basics/memory/owned_identity_parameter_append_console.dr)
checks both writers and continued use of the target. The
[Go regression](../../codex/go/indexed_strings_test.go) also checks the imported
factory, replacement of the target during argument evaluation, null inputs,
and a direct identity call that borrows the target itself. See the
[Console append rule](../../docs/development/string-ownership.md#console-output-of-appends-with-a-join-from-an-identity-call-p0123).

## Validation

- The local schedule points to the existing checkout. The clean, attached
  checkout matched the fetched branch and `git ls-remote`.
  Both [P0122 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47193088488)
  passed at the parent SHA. The initial restricted fetch could not resolve
  GitHub, and the approved fetch succeeded.
- The new Go regression failed on the P0122 compiler in both modes because
  the expected ownership emission was missing (1.046s). The isolated baseline
  audit measured 41 releases and 16 live joins after 16 appends per mode (7.714s).
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compilers
  in 15/15 steps each with `zig build --summary all`. The Linux cross-build
  also passed 15/15 steps with
  `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(borrowed_identity_join_(console|initializer|operand)|fourth_join_console_append)$' .`
  passed (13.273s). The new case checked 40,016 live-allocation releases at
  reference count one and an empty registry before shutdown per mode. Checked
  and normally linked Windows programs matched nine output lines. Both checked
  harnesses cross-linked for Linux. An intermediate assertion expected two C
  statements to be adjacent across source directives. The final test checks
  both statements and matches the same exact output and lifetime counts.
- `zig build test` discovered 216 entries. **198 passed**, **18 skipped**,
  and zero failed or errored (84.07s). The new fixture matched nine output lines
  in `test_results_20261203_190603_windows.json`. All 215 earlier statuses,
  outputs, and skip reasons matched P0122.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups (286.373s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **166** probes
  (228.166s). The new probes measured 57 releases and zero live allocations
  after 16 appends per mode. All 164 earlier measurements matched P0122.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.071s).
- Go formatting, 11 local links and anchors, 123 pass index entries, diff review,
  and `git diff --check` passed. Logs are in `build/P0123-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Wrapper arguments, return expressions, and nested factory joins of
this shape remain open, along with general expression and argument ownership,
async, and exception unwinding.

Verify publication and both exact-commit CI jobs, then audit
`view(target += joined(source));` in proven wrappers for `Console.Write` and
`Console.WriteLine`. Check release of the original join, once-only argument
evaluation, and continued target use in ordinary and module-entry compilation.
