# P0124 - Release borrowed identity joins in Console wrapper appends

- Date: 2026-12-04 UTC
- Task: T011
- Parent checkpoint: `1dcd1d28189f049fda9e1349593f9b529b8b4430` (P0123)
- Commit lookup: exact `Pass-ID: P0124` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `view(target += joined(source));`, the original factory join stayed live
until shutdown when the factory appended an identity call on an unchanged
string parameter. The append argument to a proven Console wrapper now applies
the existing factory proof. It evaluates the factory and its arguments once,
reads the current target, installs the concatenation, and releases the factory
join. The target owns the value passed to the wrapper and keeps it afterward.

The [Dream fixture](../../tests/basics/memory/owned_identity_parameter_append_wrapper.dr)
and [Go regression](../../codex/go/indexed_strings_test.go) cover wrappers for both
writers, replacement of the target during argument evaluation, null inputs,
continued target use, and a direct identity call that borrows the target. The Go
test imports the factory and wrappers in module-entry mode. A wrapper with a
second statement uses the fallback path and leaves its original join live until
shutdown. See the [wrapper rule](../../docs/development/string-ownership.md#console-wrapper-append-arguments-with-a-join-from-an-identity-call-p0124).

## Validation

- The active local schedule points to the existing checkout. The clean, attached
  checkout matched the fetched branch and `git ls-remote`. Both
  [P0123 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47250221069)
  passed at the parent SHA. The restricted fetch and Zig build initially failed
  to access GitHub and the installed SDK respectively. Both commands succeeded
  with approved access.
- The new Go regression failed on the P0123 compiler in both modes at its
  owned-append emission check (0.701s). The baseline allocation audit measured
  41 releases and 16 live joins after 16 wrapper calls per mode (4.469s).
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compilers in
  15/15 steps each with `zig build --summary all`. The Linux cross-build passed
  15/15 with `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(borrowed_identity_join_(wrapper_append|console|initializer|operand)|fourth_join_wrapper_append)$' .`
  passed (9.680s). In each mode the new case checked 40,019 releases of live
  allocations at reference count one and one live join from the fallback call
  before shutdown. Checked and normally linked Windows programs matched 12
  output lines. Checked harnesses also cross-linked for Linux.
- `zig build test` discovered 217 entries. **199 passed**, **18 skipped**,
  and zero failed or errored (50.62s). The new fixture matched 12 output lines
  in `test_results_20261204_010202_windows.json`. All 216 earlier statuses,
  outputs, and skip reasons matched P0123.
- From `codex/go`,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups (173.453s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **168** probes
  (150.574s). The new probes measured 57 releases and zero live allocations
  after 16 wrapper calls per mode. All 166 earlier measurements matched P0123.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.043s).
- Go formatting, 13 local links and anchors, 124 pass index records, staged
  diff review, and `git diff --check` passed. Logs are in `build/P0124-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. The wrapper proof requires a resolved synchronous function with a
single scalar string parameter and one statement that prints it directly.
Directly returned appends, nested factory joins of this shape, general expression
and argument ownership, async, and exception unwinding remain open.

Verify publication and both exact-commit CI jobs, then audit
`return (target += joined(source));` for an owned scalar local target in a
synchronous string function. Check release of the original operand, once-only
argument evaluation, and caller use of the returned concatenation in ordinary
and module-entry compilation.
