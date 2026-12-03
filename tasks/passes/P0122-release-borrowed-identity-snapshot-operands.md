# P0122 - Release borrowed identity joins in snapshot initializers

- Date: 2026-12-03 UTC
- Task: T011
- Parent checkpoint: `f79f474d61fdcff70c41adee125edabb23c66a91` (P0121)
- Commit lookup: exact `Pass-ID: P0122` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

In `string snapshot = (target += joined(source));`, the original factory
join stayed live until shutdown when the factory appended an identity call on
an unchanged string parameter. The scalar initializer now uses the existing
factory proof for that operand. The call and arguments evaluate once. The
append reads the current target, installs the concatenation, and releases the
factory join. The initializer copies the installed value before the snapshot
and target go through their own cleanup.

The [Dream fixture](../../tests/basics/memory/owned_identity_parameter_append_initializer.dr)
checks the snapshot after target replacement and the target after snapshot
cleanup. The [Go regression](../../codex/go/indexed_strings_test.go) covers
the imported factory, const and zero-iteration loop-header declarations,
a target replacement during argument evaluation, null inputs, and an identity
call that borrows the target itself. See the
[snapshot rule](../../docs/development/string-ownership.md#snapshot-initializers-with-a-join-from-an-identity-call-p0122).

## Validation

- The local schedule points to the existing checkout. The clean, attached
  branch matched the fetched remote and `git ls-remote`. Both
  [P0121 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47125354023)
  passed at the verified parent SHA.
- On the P0121 compiler, the new Go regression failed on missing ownership
  emission in both modes (1.150s). The isolated baseline audit measured 41
  releases and eight live joins after eight initializers per mode (7.233s).
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compilers
  in 15/15 steps each with `zig build --summary all`. The first sandboxed
  baseline build could not locate the installed Zig SDK. The approved command
  used the installed SDK and normal caches. The Linux cross-build also passed
  15/15 steps with `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- From `codex/go`,
  `go test -count=1 -v -run '^TestCompiler_AppendedStrings$/^(borrowed_identity_join_(initializer|operand)|fourth_join_initializer)$' .`
  passed (10.342s). In each mode the new case checks 60,018 releases of live
  allocations at reference count one and an empty registry before shutdown.
  Checked and normally linked Windows programs matched nine output lines. The
  two checked harnesses cross-linked for Linux.
- `zig build test` discovered 215 entries. **197 passed**, **18 skipped**,
  and zero failed or errored (85.56s). The new fixture matched nine output lines
  in `test_results_20261203_130045_windows.json`. All 214 prior statuses,
  outputs, and skip reasons matched P0121.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups (261.244s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **164** probes
  (254.015s). The new probes measured 49 releases and zero live allocations
  per mode. All 162 prior measurements matched P0121.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.055s).
- Go formatting, 13 local links and anchors, all 122 pass index entries,
  diff review, and `git diff --check` passed. Logs are in `build/P0122-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Console arguments and returns with this operand, nested factory joins
of this shape, general expression and argument ownership, async, and exception
unwinding remain open.

Verify publication and both exact-commit CI jobs, then audit
`Console.Write(target += joined(source));` and its `WriteLine` counterpart.
Check release of the factory join, once-only argument evaluation, exact output,
and continued use of the updated target in ordinary and module-entry compilation.
