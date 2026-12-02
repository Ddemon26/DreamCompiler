# P0117 - Adopt borrowed identity append joins in complete assignments

- Date: 2026-12-02 UTC
- Task: T011
- Parent checkpoint: `2465b4c86a91c231dcffc51589c310402cd6d8e8` (P0116)
- Commit lookup: exact `Pass-ID: P0117` trailer
- Delivery branch: `origin/codex/compiler-stabilization`

## Objective and result

A complete assignment copied the join returned by a function that appended an
identity call on an unchanged string parameter. The original allocation stayed
live until shutdown. Complete assignments to owned scalar strings now use the
P0116 factory proof and save the original join in the existing RHS temporary.
The RHS can borrow the destination's old backing or replace it during argument
evaluation. Assignment releases the current destination only after the call
finishes, then stores the join. See the
[assignment rule](../../docs/development/string-ownership.md#complete-assignments-that-adopt-a-join-from-an-identity-call-p0117).

## Validation

- The clean attached checkout matched the fetched P0116 SHA. Both
  [P0116 CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/46839974425)
  passed at that SHA on Windows and Ubuntu.
- Against P0116, both modes failed the emitted C and original-allocation release
  assertions. During development, the checked harness initially expected the
  concatenator to receive a null pointer. It now checks empty text at that
  boundary, where the generated append helper normalizes null.
- Zig 0.17.1 and re2c 3.0 passed the Windows build and the Linux cross-build
  (`zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`).
  The checked harness was also cross-linked for Linux in both compilation modes.
- From `codex/go`, `go test -count=1 -v -run '^TestCompiler_OwnedCall(Assignment|Initializer)$' .`
  passed 38 assignment and 86 initializer subtests (8.368s). The new checked
  case repeated three assignments 10,000 times per mode, using a module import
  in module-entry mode. Each repetition checked all three original join
  allocations, the old and current destination identities, null, three
  argument increments, eight ordered releases, peak live storage of three,
  and zero survivors. Header updates, nested assignments, borrowed destinations,
  and nested factory operands kept their prior emission.
- `zig build test` discovered 213 entries. **195 passed**, **18 skipped**, and
  zero failed or errored (50.90s). All 212 other outcomes matched P0116. The
  [expanded fixture](../../tests/basics/memory/owned_call_assignment.dr)
  matched nine lines in report `test_results_20261202_070402_windows.json`.
- The Windows Go quick protocol passed all **43** groups (175.195s, `-count=1`).
  `python -m unittest discover -s codex/python -p test_test_manager.py` passed
  **5/5** (0.044s).
- `python codex/python/owned_result_audit.py` passed all **154** probes (146.055s).
  All 152 earlier measurements matched P0116. The new case in each mode
  checked eight assignments, 17 releases, and zero live references before
  shutdown.
- Go formatting, local links and anchors, all 117 index entries, diff review,
  and `git diff --check` passed. Logs are in `build/P0117-*.log`.

## Limits and handoff

The same 18 unannotated Dream entries remain skipped. Local execution was on
Windows. Standalone calls, other consumers, nested borrowed-append adoption,
general expression and argument ownership, async, and exception unwinding
remain open.

Verify P0117 publication and both exact-commit CI jobs, then audit standalone
calls to the same qualified function. Check release of the original join and
preservation of caller backing in ordinary and module-entry compilation.
