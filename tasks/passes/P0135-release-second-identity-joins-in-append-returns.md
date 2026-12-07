# P0135 - Release a second borrowed identity join in a direct append return

- Date: 2026-12-07 UTC
- Task: T011
- Parent checkpoint: `fe0e1e50877e229e267c31610d0148a227fb5ee3` (P0134)
- Commit lookup: exact `Pass-ID: P0135` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

`return (target += joinedTwice(source));` left the second join and other
locals live until shutdown. The return emitter now uses the existing factory
proof for the operand when a synchronous string function appends to an owned
scalar local outside an active exception scope. The call and its arguments run
once. The append reads the updated target, installs the concatenation, and
releases the original second join. Return cleanup releases other eligible
locals, leaving the concatenation alive for the caller.

The [Dream fixture](../../tests/basics/memory/owned_second_identity_join_return.dr)
and [Go regression](../../codex/go/indexed_strings_test.go) check an unbraced
return, replacement of the target during argument evaluation, null input and
target, and survival of the returned concatenation and caller backing. The
module-entry case imports the returning functions and factories. Generated C
checks cover the borrowed identity base case and the return fallback for an
operand that is a third join. See the
[append return rule](../../docs/development/string-ownership.md#direct-append-returns-with-a-second-join-from-an-identity-call-p0135).

## Validation

- The active schedule uses the existing local checkout. The checkout was clean
  and attached to the fetched branch.
  Both [P0134 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/47696068486)
  passed at the exact parent SHA.
- On the unchanged compiler, both new Go subtests failed on the expected
  owned-append emission (1.083s). The isolated baseline audit matched the
  expected runtime output but found 65 releases and 48 live allocations
  after 16 calls per mode (6.021s).
- Zig 0.17.1 and re2c 3.0 built the baseline and patched Windows compilers with
  `zig build --summary all` (15/15 steps each). The Linux cross-build passed
  15/15 with `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`.
- From `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_AppendedStrings$/^(second_borrowed_identity_join_(return|wrapper_append)|borrowed_identity_join_return|fourth_join_return)$' .`
  passed four cases in both compilation modes (11.988s). The new case checked
  20 releases and three live returned concatenations before shutdown. Both
  checked programs cross-linked for Linux. The checked and normally linked
  Windows programs produced all six expected lines per mode.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (83.94s). All 222 prior outcomes matched P0134 by
  status, expected and actual output, and reported error text. The new fixture
  matched six lines. Report `test_results_20261206_190112_windows.json`.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick` passed all **43** groups (242.013s, `-count=1`).
  Its `TestCompiler_AppendedStrings` group passed 140 subtests (108.31s).
- `python codex/python/owned_result_audit.py` passed all **190** probes
  (264.137s). The new probes measured 97 releases and 16 live returned strings
  after 16 calls per mode, down from 48 live allocations. All 188 prior
  measurements matched P0134.
- `python -m unittest discover -s codex/python -p test_test_manager.py`
  passed 5/5 (0.052s).
- Go formatting, 12 changed local links and anchors, 135 indexed pass records,
  staged diff review, and `git diff --check` passed. Logs are in `build/P0135-*.log`.

## Limits and handoff

Eighteen unannotated Dream entries remain skipped. Local runtime checks used
Windows. Caller adoption of the third join, general expression and argument
ownership, async, and exception unwinding remain open.

Verify P0135 publication and both exact-commit CI jobs. Then audit direct
scalar initialization from a two-statement factory that appends the second
join and returns the resulting third join. Check original-pointer adoption,
release of both intermediate joins, and survival of caller backing in
ordinary and module-entry compilation.
