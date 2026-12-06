# P0131 - Release the second borrowed identity join after a complete append

- Date: 2026-12-06 UTC
- Task: T011
- Parent checkpoint: `588597b47ece36269bceadcb049795ac205ec8ad` (P0130)
- Commit lookup: exact `Pass-ID: P0131` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete `target += joinedTwice(source);` statement on an owned scalar
string left the factory's original second join live. The statement now uses
the proof for one enclosing join over the borrowed identity append. The call
and arguments finish once before appending to the current target. The statement
releases the original second join after the append installs the concatenation.
The caller keeps its backing.

The [Dream fixture](../../tests/basics/memory/owned_second_identity_join_append.dr)
and [Go checks](../../codex/go/indexed_strings_test.go) cover ordinary and
imported factories, argument evaluation that replaces the target, and null
inputs. Emission controls cover snapshots, direct Console append expressions,
`for` updates, and a third join over the identity call. See the
[ownership rule](../../docs/development/string-ownership.md#complete-appends-with-a-second-join-from-an-identity-call-p0131).

## Validation

- The existing local schedule and attached checkout both point to the approved
  project directory. The clean checkout matched fetched P0130 and
  `git ls-remote`. Both [P0130 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47563684858)
  passed at the exact parent SHA.
- On the unchanged compiler, the new Go cases failed on the missing release
  block in both modes (0.726s). An isolated allocation audit measured 81
  releases and 16 live allocations after 16 appends per mode (4.878s).
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compilers
  (`zig build --summary all`, 15/15 steps each).
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^second_borrowed_identity_join_operand$' .`
  passed both modes (2.640s). Each mode cross-linked its checked program for
  Linux, checked 60,013 releases and zero live allocations before shutdown
  after 10,000 repeated appends and the extra cases, and matched five output
  lines with both checked and normally linked programs.
- The full `TestCompiler_AppendedStrings` group passed 128 subtests,
  including 84 compilation-mode checks (87.774s, `-count=1`).
- `zig build test` discovered **219** entries. **201 passed**, **18 skipped**,
  and zero failed or errored (54.61s). The new fixture matched five output
  lines and all 218 prior outcomes matched P0130 by status, expected and actual
  output, and reported reason. Report `test_results_20261205_190426_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (196.275s, `-count=1`).
- `python codex/python/owned_result_audit.py` passed all **182** probes
  (184.876s). The two new probes measured 97 releases and zero live
  allocations after 16 appends per mode. All 180 earlier measurements
  matched P0130.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`
  passed 15/15 steps.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.043s).
- Go formatting, 14 changed local links and anchors, 131 pass records,
  staged diff review, and `git diff --check` passed. Logs are in
  `build/P0131-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Appends of the second join inside snapshot initializers, Console
arguments, wrappers, and returns still require separate coverage. Deeper joins,
general expression ownership, async, and exception unwinding remain open.

Verify P0131 publication and both exact-commit CI jobs. Then audit
`string snapshot = (target += joinedTwice(source));` in both compilation modes,
checking release of the original second join and independent ownership of the
updated target and snapshot.
