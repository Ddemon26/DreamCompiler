# P0121 - Release borrowed identity joins after complete appends

- Date: 2026-12-03 UTC
- Task: T011
- Parent checkpoint: `6f22373b8c2380b946569e39582fab9bde4f39ae` (P0120)
- Commit lookup: exact `Pass-ID: P0121` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `target += joined(source);` kept the factory's original join live
until shutdown when the factory appended the result of an identity call on an
unchanged scalar string parameter. The statement now applies the existing
factory proof. It evaluates the call and arguments once, appends to the current
target, and releases the original join after the append installs its new value.
Independent caller backing stays live. See the
[append rule](../../docs/development/string-ownership.md#complete-appends-with-a-join-from-an-identity-call-p0121).

## Validation

- The attached checkout was clean and matched fetched P0120 and `git ls-remote`.
  Both [P0120 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47064780292)
  passed at that SHA. The active schedule uses the existing local checkout.
- On P0120, the new Go regression failed on the missing release block in both
  modes (0.744s). The isolated audit passed with baseline expectations of 25
  releases and eight live allocations after eight appends in each mode (4.544s).
- From `codex/go`, `go test -count=1 -v -run '^TestCompiler_AppendedStrings$' .`
  passed 113 subtests, including 76 compilation-mode checks (77.866s). In each
  mode the new case ran 10,000 repeated appends and verified 40,010 releases
  and zero live allocations before shutdown. Checked and normally linked
  programs matched six output lines, including a target replacement during
  argument evaluation, one counter increment, borrowed self-append, and null
  target and backing. The module-entry case imports the factory and identity
  function. Both checked harnesses cross-linked for Linux.
- Zig 0.17.1 and re2c 3.0 passed the unchanged and patched Windows builds
  (`zig build --summary all`, 15/15 steps each).
- `zig build test` discovered 214 entries. **196 passed**, **18 skipped**, and
  zero failed or errored (60.07s). The
  [new Dream fixture](../../tests/basics/memory/owned_identity_parameter_append.dr)
  matched six output lines in `test_results_20261203_070718_windows.json`.
  All 213 prior statuses, outputs, and skip reasons matched P0120.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`
  passed all **43** groups (172.907s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **162** probes
  (155.202s). The new probes measured 33 releases and zero live allocations
  in each mode. All 160 earlier measurements matched P0120.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.042s).
- Go formatting, 10 local links and anchors, all 121 pass index entries, diff
  review, and `git diff --check` passed. Logs are in `build/P0121-*.log`.

## Limits and handoff

The same 18 unannotated Dream entries remain skipped. Local runtime checks ran
on Windows. The rule covers complete append statements. Appends that initialize
a snapshot, feed Console output, or return a result need their own proof for this
factory shape. Nested borrowed-append adoption, general expression and argument
ownership, async, and exception unwinding remain open.

Verify P0121 publication and both exact-commit CI jobs. Then audit
`string snapshot = (target += joined(source));` in ordinary and module-entry
compilation. Check the post-argument target, release of the original factory
join, and independent ownership of the target and snapshot.
