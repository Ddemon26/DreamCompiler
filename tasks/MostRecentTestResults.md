# Most Recent Test Results - DreamCompiler

**Date:** December 12, 2026 UTC

**Pass:** P0157 — release a selected factory join paired with a borrowed identity result

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0156 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48950459868)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **235** entries. **217 passed**, **18 skipped**,
  and zero failed or errored (74.24s). The new fixture matched ten lines.
  All 234 prior outcomes matched P0156.
  Report `test_results_20261212_071626_windows.json`.
- Four focused Go groups passed in both modes (10.310s, `-count=1`).
  The new checked programs each recorded 27 releases and five returned strings
  live before shutdown. Both programs cross-linked for Linux.
- Four allocation probes passed (4.548s). Both mixed-operand probes recorded
  97 releases and only the 16 returned strings live, down from 40 live
  allocations at P0156. Both factory-only probes matched their P0156 results.
- The Windows Go quick protocol passed all **43** groups, including
  **176** append subtests (245.750s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.046s).

See the [P0157 record](passes/P0157-release-mixed-conditional-append-return-operands.md).

---

## Historical P0156 checkpoint

**Date:** December 12, 2026 UTC

**Pass:** P0156 — release the selected factory join in a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0155 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48917060716)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **234** entries. **216 passed**, **18 skipped**,
  and zero failed or errored (98.90s). The new fixture matched ten lines.
  All 233 prior outcomes matched P0155.
  Report `test_results_20261212_010105_windows.json`.
- Three focused Go subtest groups passed in both modes (7.502s, `-count=1`).
  The new checked programs each recorded 33 releases and four returned strings
  live before shutdown. Both programs cross-linked for Linux.
- Both allocation probes passed (2.371s). Each recorded 161 releases with
  only 16 returned strings live after 16 returns, down from 48 live allocations.
- The Windows Go quick protocol passed all **43** groups, including
  **173** append subtests (280.644s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.047s).

See the [P0156 record](passes/P0156-release-conditional-append-return-operands.md).

---

## Historical P0155 checkpoint

**Date:** December 12, 2026 UTC

**Pass:** P0155 — release a fourth borrowed identity join in a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0154 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48865218782)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **233** entries. **215 passed**, **18 skipped**,
  and zero failed or errored (67.06s). The new fixture matched six lines.
  All 232 prior outcomes matched P0154.
  Report `test_results_20261211_190134_windows.json`.
- Three focused Go groups passed in both modes (7.299s, `-count=1`).
  Each new checked program recorded 32 releases and three returned joins live
  before shutdown. Both checked programs cross-linked for Linux.
- Both allocation probes passed (1.994s). Each measured 161 releases and 16
  live allocations after 16 returns, down from 48 live allocations on P0154.
  The live allocations are the returned strings.
- The Windows Go quick protocol passed all **43** groups, including
  **170** append subtests (211.273s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.057s).

See the [P0155 record](passes/P0155-release-fourth-identity-joins-in-append-returns.md).

---

## Historical P0154 checkpoint

**Date:** December 11, 2026 UTC

**Pass:** P0154 — release a fourth borrowed identity join before a Console wrapper runs

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0153 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48799762558)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **232** entries. **214 passed**, **18 skipped**,
  and zero failed or errored (56.89s). The new fixture matched seven lines.
  All 231 prior outcomes matched P0153.
  Report `test_results_20261211_130155_windows.json`.
- Three focused Go groups passed in both modes (6.416s, `-count=1`).
  Each new checked program recorded 32 releases and zero live allocations
  before shutdown. Both checked programs cross-linked for Linux.
- Both allocation probes passed (1.830s). Each measured 161 releases and
  zero live joins after 16 wrapper appends, down from 16 live joins on P0153.
- The Windows Go quick protocol passed all **43** groups, including
  **167** append subtests (210.172s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.040s).

See the [P0154 record](passes/P0154-release-fourth-identity-wrapper-append-operands.md).

---

## Historical P0153 checkpoint

**Date:** December 11, 2026 UTC

**Pass:** P0153 — release a fourth borrowed identity join before printing an append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0152 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48742548324)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **231** entries. **213 passed**, **18 skipped**,
  and zero failed or errored (55.50s). The new fixture matched seven lines.
  All 230 prior outcomes matched P0152.
  Report `test_results_20261211_070756_windows.json`.
- Three focused Go groups passed in both modes (6.241s, `-count=1`).
  Each new checked program recorded 32 releases and zero live allocations
  before shutdown. Both checked programs cross-linked for Linux.
- Both allocation probes passed (1.796s). Each measured 161 releases and
  zero live joins after 16 direct Console appends, down from 16 live joins
  on P0152.
- The Windows Go quick protocol passed all **43** groups, including
  **164** append subtests (199.412s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.042s).

See the [P0153 record](passes/P0153-release-fourth-identity-console-append-operands.md).

---

## Historical P0152 checkpoint

**Date:** December 11, 2026 UTC

**Pass:** P0152 — release a fourth borrowed identity join in a snapshot initializer

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0151 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48696325260)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **230** entries. **212 passed**, **18 skipped**,
  and zero failed or errored (64.72s). The new fixture matched eight lines.
  All 229 prior outcomes matched P0151.
  Report `test_results_20261211_010618_windows.json`.
- Both initializer-focused Go groups passed in both modes (5.150s,
  `-count=1`). The new cases checked independent snapshot and target
  lifetimes, post-argument reads, once-only evaluation, and null input.
  Both checked programs cross-linked for Linux.
- Both allocation probes passed (1.998s). Each measured 193 releases and
  zero live joins after 16 snapshots, down from 16 live joins on P0151.
- The Windows Go quick protocol passed all **43** groups, including **161**
  append subtests (231.379s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.034s).

See the [P0152 record](passes/P0152-release-fourth-identity-snapshot-operands.md).

---

## Historical P0151 checkpoint

**Date:** December 11, 2026 UTC

**Pass:** P0151 — release a fourth borrowed identity join after a complete append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0150 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48635419166)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **229** entries. **211 passed**, **18 skipped**,
  and zero failed or errored (67.97s). The new fixture matched five lines.
  All 228 prior outcomes matched P0150.
  Report `test_results_20261210_190700_windows.json`.
- All **158** append-focused Go subtests passed (117.812s, `-count=1`).
  The new cases verified post-argument reads, once-only evaluation, null input,
  and zero live allocations after ordinary and imported calls. Both checked
  programs cross-linked for Linux.
- Both allocation probes passed (2.204s). Each measured 161 releases and
  zero live joins after 16 appends, down from 16 live joins on P0150.
- The Windows Go quick protocol passed all **43** groups
  (303.392s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.045s).

See the [P0151 record](passes/P0151-release-fourth-identity-append-operands.md).

---

## Historical P0150 checkpoint

**Date:** December 10, 2026 UTC

**Pass:** P0150 — release a fourth borrowed identity join after proven Console wrappers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0149 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48563987696)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **228** entries. **210 passed**, **18 skipped**,
  and zero failed or errored (52.65s). The extended fixture matched 44 lines.
  All 227 other outcomes matched P0149. Report
  `test_results_20261210_125936_windows.json`.
- All **153** focused Go subtests passed (14.272s, `-count=1`). The
  lifetime checks covered both wrappers, once-only evaluation, original
  pointer release, null input, and caller backing in ordinary and imported
  calls. Both harnesses cross-linked for Linux.
- Both focused allocation probes passed (1.720s). Each measured 129 releases
  and zero live joins after 16 wrapper calls, down from 16 live joins on P0149.
- The Windows Go quick protocol passed all **43** groups
  (186.695s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.041s).

See the [P0150 record](passes/P0150-release-fourth-identity-join-wrappers.md).

---

## Historical P0149 checkpoint

**Date:** December 10, 2026 UTC

**Pass:** P0149 — release a fourth borrowed identity join after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0148 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48502109168)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **228** entries. **210 passed**, **18 skipped**,
  and zero failed or errored (52.09s). All 227 other outcomes matched P0148.
  The extended Console fixture matched 41 lines.
  Report `test_results_20261210_065949_windows.json`.
- All **153** focused Go subtests passed (14.139s, `-count=1`). The Console
  harnesses checked both writers with original-pointer release order,
  once-only evaluation, null input, and caller backing. Both cross-linked
  for Linux.
- Both focused allocation probes passed (1.715s). Each measured 129 releases
  and zero live joins after 16 output calls, down from 16 live joins on P0148.
- The Windows Go quick rerun passed all **43** groups (188.356s, `-count=1`).
  The first run identified an existing fixture that now needs to check the
  fourth-join release. Both updated return cases passed with their
  expected output and the new allocation counts.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.038s).

See the [P0149 record](passes/P0149-print-fourth-identity-joins.md).

---

## Historical P0148 checkpoint

**Date:** December 10, 2026 UTC

**Pass:** P0148 — release a fourth borrowed identity join after a standalone call

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0147 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48454277789)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **228** entries. **210 passed**, **18 skipped**,
  and zero failed or errored (63.97s). All 227 other outcomes matched P0147.
  The extended discard fixture matched 15 lines.
  Report `test_results_20261210_010605_windows.json`.
- All **148** focused Go subtests passed (13.203s, `-count=1`). The discard
  harnesses checked original-pointer release order, once-only evaluation,
  null input, and caller backing in ordinary and imported calls.
- Both focused allocation probes passed (1.840s). Each measured 129 releases
  and zero live joins after 16 calls, down from 16 live joins on P0147.
- The Windows Go quick protocol passed all **43** groups
  (208.778s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.052s).

See the [P0148 record](passes/P0148-discard-fourth-identity-joins.md).

---

## Historical P0147 checkpoint

**Date:** December 10, 2026 UTC

**Pass:** P0147 — adopt a fourth borrowed identity join in a complete assignment

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0146 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48395039592)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **228** entries. **210 passed**, **18 skipped**,
  and zero failed or errored (58.61s). All 227 other outcomes matched P0146.
  The extended assignment fixture matched 15 lines.
  Report `test_results_20261209_190521_windows.json`.
- All **56** assignment and **88** initializer Go subtests passed (11.13s,
  `-count=1`). The assignment harnesses checked original-pointer adoption,
  release order, null input, and backing lifetime. Both cross-linked for Linux.
- The two P0147 allocation probes passed (1.779s). Each measured 145 releases
  and zero live joins after 16 assignments, down from 16 live joins on P0146.
- The Windows Go quick protocol passed all **43** groups
  (236.892s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.039s).

See the [P0147 record](passes/P0147-adopt-fourth-identity-join-in-assignments.md).

---

## Historical P0146 checkpoint

**Date:** December 9, 2026 UTC

**Pass:** P0146 — adopt a fourth borrowed identity join in scalar initializers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0145 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48320277472)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **228** entries. **210 passed**, **18 skipped**,
  and zero failed or errored (60.52s). All 227 other outcomes matched P0145.
  The extended initializer fixture matched 23 lines.
  Report `test_results_20261209_130845_windows.json`.
- All **88** focused Go subtests passed (6.434s, `-count=1`). The ordinary
  and imported-module harnesses checked original-pointer release, once-only
  evaluation, null input, and backing lifetime. Both cross-linked for Linux.
- The two P0146 allocation probes passed (1.814s). Each measured
  129 releases and zero live joins after 16 declarations, down from 16 live
  joins on the baseline compiler.
- The Windows Go quick protocol passed all **43** groups
  (203.917s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.036s).

See the [P0146 record](passes/P0146-adopt-fourth-identity-join-in-initializers.md).

---

## Historical P0145 checkpoint

**Date:** December 9, 2026 UTC

**Pass:** P0145 — release a third borrowed identity join in a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0144 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48259739034)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **228** entries. **210 passed**, **18 skipped**,
  and zero failed or errored (70.79s). All 227 prior outcomes matched P0144.
  Report `test_results_20261209_070357_windows.json`.
- Fourteen focused Go mode checks passed (16.592s, `-count=1`). Both new
  cases checked exact output, Linux cross-linking, 26 releases and three live
  returned concatenations before shutdown.
- The two focused P0145 allocation probes passed (2.427s), each measuring
  129 releases and 16 live returned concatenations after 16 calls.
- The Windows Go quick protocol passed all **43** groups
  (229.022s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.042s).

See the [P0145 record](passes/P0145-release-third-identity-joins-in-append-returns.md).

---

## Historical P0144 checkpoint

**Date:** December 9, 2026 UTC

**Pass:** P0144 — release a third borrowed identity join before calling a Console wrapper with an append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0143 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48210701096)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **227** entries. **209 passed**, **18 skipped**,
  and zero failed or errored (116.42s). All 226 prior outcomes matched P0143.
  Report `test_results_20261209_010156_windows.json`.
- Sixteen focused Go mode checks passed (32.750s, `-count=1`). Both new
  cases checked 26 releases and zero live allocations before shutdown, exact
  output, and Linux cross-linking.
- The two focused P0144 allocation probes passed (5.042s), each measuring
  121 releases and zero live allocations after 16 wrapped appends.
- The complete Windows Go quick rerun passed all **43** groups
  (478.312s, `-count=1`).
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.071s).

See the [P0144 record](passes/P0144-release-third-identity-joins-before-wrappers.md).

---

## Historical P0143 checkpoint

**Date:** December 9, 2026 UTC

**Pass:** P0143 — release a third borrowed identity join before printing an append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0142 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48151674257)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **226** entries. **208 passed**, **18 skipped**,
  and zero failed or errored (63.18s). All 225 prior outcomes matched P0142.
  Report `test_results_20261208_190106_windows.json`.
- Fourteen focused Go mode checks passed (15.394s, `-count=1`). Both new
  cases checked 26 releases and zero live allocations before shutdown, exact
  output, and Linux cross-linking.
- The Windows Go quick protocol passed all **43** groups (200.369s, `-count=1`).
- All **206** allocation probes passed (213.658s). Both new probes measured
  121 releases and zero live allocations after 16 printed appends per mode.
  All 204 prior measurements matched P0142.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.042s).

See the [P0143 record](passes/P0143-print-appends-with-third-identity-joins.md).

---

## Historical P0142 checkpoint

**Date:** December 8, 2026 UTC

**Pass:** P0142 — release a third borrowed identity join in a snapshot initializer

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0141 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48078883489)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **225** entries. **207 passed**, **18 skipped**,
  and zero failed or errored (80.07s). All 224 prior outcomes matched P0141.
  Report `test_results_20261208_130654_windows.json`.
- Six focused Go mode checks passed (8.714s, `-count=1`). The new cases
  checked 100,028 releases and zero live allocations before shutdown in each
  mode, with exact output and Linux cross-linking.
- The Windows Go quick protocol passed all **43** groups (240.234s, `-count=1`).
- All **204** allocation probes passed (239.556s). Both new cases measured
  161 releases and zero live joins after 16 snapshots per mode. All 202 prior
  measurements matched P0141.
- The Windows build and Linux cross-build passed **15/15** steps each. Python
  runner tests passed **5/5** (0.043s).

See the [P0142 record](passes/P0142-release-third-identity-snapshot-operands.md).

---

## Historical P0141 checkpoint

**Date:** December 8, 2026 UTC

**Pass:** P0141 - release a third borrowed identity join after a complete append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0140 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/48016946194)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **224** entries. **206 passed**, **18 skipped**,
  and zero failed or errored (71.65s). All 223 prior outcomes matched P0140.
  Report `test_results_20261208_070445_windows.json`.
- Six focused Go mode checks passed (8.125s, `-count=1`). The new cases
  checked 80,017 releases and zero live allocations before shutdown in each
  mode, with exact output and Linux cross-linking.
- The Windows Go quick protocol passed all **43** groups (229.624s, `-count=1`).
- All **202** allocation probes passed (235.325s). Both new cases measured
  129 releases and zero live joins after 16 appends per mode. All 200 prior
  measurements matched P0140.
- The Windows build and Linux cross-build passed **15/15** steps each. Python runner tests passed
  **5/5** (0.051s).

See the [P0141 record](passes/P0141-release-third-identity-append-operands.md).

---

## Historical P0140 checkpoint

**Date:** December 8, 2026 UTC

**Pass:** P0140 - release a third borrowed identity join after proven Console wrappers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0139 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47969405091)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (78.73s). The argument fixture matched 37 lines.
  All 222 other outcomes matched P0139. Report
  `test_results_20261208_010034_windows.json`.
- **147** focused Go ownership subtests passed (19.337s, `-count=1`). Both
  compilation modes verified the original third join at each wrapper's writer,
  release before the next statement, once-only arguments, and live backing.
  The checked programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (240.654s, `-count=1`).
- All **200** allocation probes passed (250.951s). Both wrapper probes
  measured 97 releases and zero live joins after 16 calls per mode.
  All 198 earlier measurements matched P0139.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.037s).

See the [P0140 record](passes/P0140-release-third-identity-join-wrappers.md).

---

## Historical P0139 checkpoint

**Date:** December 8, 2026 UTC

**Pass:** P0139 - release a third borrowed identity join after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0138 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47908817127)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (74.92s). The argument fixture matched 34 lines.
  All 222 other outcomes matched P0138. Report
  `test_results_20261207_190255_windows.json`.
- **147** focused Go ownership subtests passed (18.526s, `-count=1`). Both
  compilation modes checked that both writers receive the original third
  join, release it before the next statement, and preserve caller backing.
  The checked programs cross-linked for Linux.
- Both focused return-fixture cases passed (3.656s, `-count=1`). They
  measured one additional release and two other live joins at shutdown.
- The Windows Go quick rerun passed all **43** groups (240.070s, `-count=1`).
- All **198** allocation probes passed (243.712s). The new probes measured
  97 releases and zero live joins after 16 output calls in each mode.
  All 196 earlier measurements matched P0138.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.047s).

See the [P0139 record](passes/P0139-print-third-identity-joins.md).

---

## Historical P0138 checkpoint

**Date:** December 7, 2026 UTC

**Pass:** P0138 - release a third borrowed identity join after a standalone call

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0137 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47839472358)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (74.68s). The discard fixture matched 13 lines
  and all 222 other outcomes matched P0137. Report
  `test_results_20261207_130430_windows.json`.
- Four focused Go discard subtests and two initializer consumer subtests
  passed (3.531s and 0.579s, `-count=1`). Both compilation modes checked
  original-pointer release order, once-only evaluation, and backing survival.
  The checked programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (243.892s, `-count=1`).
- All **196** allocation probes passed (243.158s). The new cases measured
  97 releases and zero live joins after 16 calls in each mode, down from
  16 live joins. All 194 prior measurements matched P0137.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.047s).

See the [P0138 record](passes/P0138-discard-third-identity-joins.md).

---

## Historical P0137 checkpoint

**Date:** December 7, 2026 UTC

**Pass:** P0137 - adopt a third borrowed identity join in complete assignments

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0136 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47778529720)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (75.41s). The assignment fixture matched 13 lines
  and all 222 other outcomes matched P0136. Report
  `test_results_20261207_070045_windows.json`.
- The focused Go assignment group passed **50** subtests (5.646s, `-count=1`).
  Both modes verified that the assignment releases the current destination
  after argument evaluation and adopts the original third join. The checked
  programs cross-linked for Linux.
- The Windows Go quick rerun passed all **43** groups (240.275s, `-count=1`).
- All **194** allocation probes passed (247.138s). The two new probes measured
  113 releases and zero retained joins after 16 assignments in each mode.
  All 192 prior measurements matched P0136.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.046s).

See the [P0137 record](passes/P0137-adopt-third-identity-join-in-assignments.md).

---

## Historical P0136 checkpoint

**Date:** December 7, 2026 UTC

**Pass:** P0136 - adopt a third borrowed identity join in scalar initializers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0135 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47733771303)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (77.77s). The initializer fixture matched 21
  lines and all 222 other outcomes matched P0135. Report
  `test_results_20261207_010607_windows.json`.
- The focused Go initializer group passed **88** subtests (8.186s,
  `-count=1`). The third-join probe ran 10,000 times plus one null-input
  call per mode and verified release of the original join at scope exit.
  Both checked programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (228.383s, `-count=1`).
- All **192** allocation probes passed (230.029s). The two new probes measured
  97 releases and zero live joins after 16 declarations in each mode. All 190
  prior measurements matched P0135.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.051s).

See the [P0136 record](passes/P0136-adopt-third-identity-join-in-initializers.md).

---

## Historical P0135 checkpoint

**Date:** December 7, 2026 UTC

**Pass:** P0135 - release a second borrowed identity join in a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0134 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47696068486)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **223** entries. **205 passed**, **18 skipped**,
  and zero failed or errored (83.94s). The new fixture matched six output
  lines and all 222 prior outcomes matched P0134. Report
  `test_results_20261206_190112_windows.json`.
- Four focused Go append cases passed in both compilation modes (11.988s,
  `-count=1`). The new case checked 20 releases and three live returned
  concatenations before shutdown per mode. Both checked programs cross-linked
  for Linux.
- The Windows Go quick protocol passed all **43** groups (242.013s, `-count=1`),
  including 140 append subtests.
- All **190** allocation probes passed (264.137s). The new probes measured 97
  releases and 16 live returned strings after 16 calls per mode, down from 48
  live allocations. All 188 prior measurements matched P0134.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.052s).

See the [P0135 record](passes/P0135-release-second-identity-joins-in-append-returns.md).

---

## Historical P0134 checkpoint

**Date:** December 6, 2026 UTC

**Pass:** P0134 - release a second borrowed identity join before a Console wrapper call

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0133 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47659180303)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **222** entries. **204 passed**, **18 skipped**,
  and zero failed or errored (56.83s). The new fixture matched seven output
  lines and all 221 prior outcomes matched P0133. Report
  `test_results_20261206_130344_windows.json`.
- Three focused Go append cases passed in both compilation modes (6.556s,
  `-count=1`). The new wrapper cases checked 20 releases and zero live allocations
  before shutdown in each mode. Both checked programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (218.680s, `-count=1`),
  including 137 append subtests.
- All **188** allocation probes passed (193.695s). The new probes went from 16
  live allocations to zero after 16 wrapped appends per mode. All 186 prior
  measurements matched P0133.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.042s).

See the [P0134 record](passes/P0134-release-second-identity-joins-before-wrappers.md).

---

## Historical P0133 checkpoint

**Date:** December 6, 2026 UTC

**Pass:** P0133 - release a second borrowed identity join before printing an append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0132 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47626710071)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **221** entries. **203 passed**, **18 skipped**,
  and zero failed or errored (57.76s). The new fixture matched seven output
  lines and all 220 prior outcomes matched P0132. Report
  `test_results_20261206_070204_windows.json`.
- The focused Go append checks passed four cases in both compilation modes
  (9.192s, `-count=1`). The new Console cases checked 20 releases and zero live
  allocations before shutdown in each mode. Both checked programs cross-linked
  for Linux.
- The Windows Go quick protocol passed all **43** groups (207.714s, `-count=1`),
  including 134 append subtests.
- All **186** allocation probes passed (198.013s). The two new probes measured
  89 releases and zero live allocations after 16 printed appends per mode, down
  from 16 live allocations. All 184 prior measurements matched P0132.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.047s).

See the [P0133 record](passes/P0133-release-second-identity-joins-before-console.md).

---

## Historical P0132 checkpoint

**Date:** December 6, 2026 UTC

**Pass:** P0132 - release a second borrowed identity join in a snapshot initializer

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0131 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47597072263)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **220** entries. **202 passed**, **18 skipped**,
  and zero failed or errored (57.04s). The new fixture matched eight output
  lines and all 219 prior outcomes matched P0131. Report
  `test_results_20261206_010553_windows.json`.
- The focused Go snapshot and complete-append checks passed in both ordinary
  and module-entry compilation (4.535s, `-count=1`). The new snapshot test
  checked 80,022 releases and zero live allocations before shutdown after
  10,000 repeated initializers and the additional cases per mode. Both
  checked snapshot programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (196.337s, `-count=1`),
  including 131 append subtests.
- All **184** allocation probes passed (178.471s). The two new probes measured
  129 releases and zero live allocations after 16 snapshots per mode, down
  from 16 live allocations. All 182 earlier measurements matched P0131.
- The Windows build and Linux cross-build each passed **15/15** steps.
  Python runner tests passed **5/5** (0.045s).

See the [P0132 record](passes/P0132-release-second-identity-snapshot-operands.md).

---

## Historical P0131 checkpoint

**Date:** December 6, 2026 UTC

**Pass:** P0131 - release a second borrowed identity join after a complete append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0130 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47563684858)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **219** entries. **201 passed**, **18 skipped**,
  and zero failed or errored (54.61s). The new append fixture matched five
  lines and all 218 prior outcomes matched P0130. Report
  `test_results_20261205_190426_windows.json`.
- The focused Go append group passed **128** subtests (87.774s, `-count=1`).
  The new Go cases checked 60,013 releases and zero live allocations before
  shutdown after 10,000 repeated appends and the additional cases in each mode.
  Both checked programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (196.275s, `-count=1`).
- All **182** allocation probes passed (184.876s). The two new probes measured
  97 releases and zero live allocations after 16 appends per mode, down from
  16 live allocations. All 180 earlier measurements matched P0130.
- The Windows build and Linux cross-build each passed **15/15** steps.
  Python runner tests passed **5/5** (0.043s).

See the [P0131 record](passes/P0131-release-second-identity-append-operands.md).

---

## Historical P0130 checkpoint

**Date:** December 5, 2026 UTC

**Pass:** P0130 - release a second borrowed identity join after a Console wrapper

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0129 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47529378535)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (52.87s). The argument fixture matched 30 lines,
  and all 217 other outcomes matched P0129. Report
  `test_results_20261205_130210_windows.json`.
- All **141** focused Go argument, discard, assignment, and initializer subtests
  passed (14.820s, `-count=1`). Both output modes traced the original joins
  and caller backing across 10,000 dynamic input iterations and one null input
  iteration each. Both checked output programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (181.893s, `-count=1`).
- All **180** allocation probes passed (166.119s). The two new probes measured
  65 releases and zero live allocations per mode after 16 wrapper calls, down
  from 16 live allocations. All 178 earlier measurements matched P0129.
- The Windows build and Linux cross-build each passed **15/15** steps.
  Python runner tests passed **5/5** (0.043s).

See the [P0130 record](passes/P0130-release-second-identity-join-wrappers.md).

---

## Historical P0129 checkpoint

**Date:** December 5, 2026 UTC

**Pass:** P0129 - release a second borrowed identity join after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0128 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47497824331)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (54.35s). The argument fixture matched 27 lines
  and all 217 other outcomes matched P0128. Report
  `test_results_20261205_070336_windows.json`.
- All **141** focused Go argument, discard, assignment, and initializer subtests
  passed (14.727s, `-count=1`). Both output modes traced the original joins
  and caller backing across 10,000 dynamic input iterations and one null input
  iteration each. Both checked output programs cross-linked for Linux.
- Both return-fixture cases passed (2.692s, `-count=1`) with the exact
  lifetime counts and generated release for `Console.Write(combineEmpty(absent))`.
- The Windows Go quick protocol passed all **43** groups (191.280s, `-count=1`).
- All **178** allocation probes passed (171.325s). The two new probes measured
  65 releases and zero live allocations per mode after 16 output calls, down
  from 16 live allocations. All 176 earlier measurements matched P0128.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.045s).

See the [P0129 record](passes/P0129-print-second-identity-joins.md).

---

## Historical P0128 checkpoint

**Date:** December 5, 2026 UTC

**Pass:** P0128 - release a second borrowed identity join after a standalone call

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0127 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47465769566)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (52.44s). The discard fixture matched 11 lines and
  all 217 other outcomes matched P0127. Report `test_results_20261205_010458_windows.json`.
- All **136** focused Go discard, assignment, and initializer subtests passed
  (10.625s, `-count=1`). Each discard mode checked both original joins and
  caller backing over 10,000 dynamic input calls and one null input call.
  Both checked discard programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (186.002s, `-count=1`).
- All **176** allocation probes passed (161.193s). The two new probes measured
  65 releases and zero live allocations after 16 calls per mode, down from
  16 live allocations on the unchanged compiler. All 174 earlier measurements
  matched P0127.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.044s).

See the [P0128 record](passes/P0128-discard-second-identity-joins.md).

---

## Historical P0127 checkpoint

**Date:** December 5, 2026 UTC

**Pass:** P0127 - adopt a second borrowed identity join in complete assignments

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0126 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47416536960)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (56.26s). The assignment fixture matched 11
  lines and all 217 other outcomes matched P0126. Report
  `test_results_20261204_190153_windows.json`.
- All **132** focused Go assignment and initializer subtests passed (9.890s,
  `-count=1`). Both assignment modes traced original joins and release order
  across 10,000 calls with independent dynamic backing and one null call.
  Both checked assignment programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (188.119s, `-count=1`).
- All **174** allocation probes passed (172.618s). Each new probe measured
  81 releases and zero live allocations after 16 complete assignments.
  The unchanged compiler left 16 allocations live, and all 172 prior
  measurements matched P0126.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.046s).

See the [P0127 record](passes/P0127-adopt-second-identity-join-in-assignments.md).

---

## Historical P0126 checkpoint

**Date:** December 4, 2026 UTC

**Pass:** P0126 - adopt a second borrowed identity join in scalar initializers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0125 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47351781879)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (61.31s). The initializer fixture matched 19
  lines and all 217 other outcomes matched P0125. Report
  `test_results_20261204_130730_windows.json`.
- All **88** focused Go initializer subtests passed (7.326s, `-count=1`).
  Both modes checked the exact second join pointer at release and caller
  backing over 10,000 dynamic calls and one null call each. Both checked
  programs cross-linked for Linux.
- The Windows Go quick protocol passed all **43** groups (201.456s, `-count=1`).
- All **172** allocation probes passed (165.969s). Each new probe measured
  65 releases and zero live allocations after 16 initializers. The unchanged
  compiler left 16 allocations live. All 170 earlier probes matched P0125.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.051s).

See the [P0126 record](passes/P0126-adopt-second-identity-join-in-initializers.md).

---

## Historical P0125 checkpoint

**Date:** December 4, 2026 UTC

**Pass:** P0125 - release borrowed identity joins in direct append returns

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0124 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47294938061)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **218** entries. **200 passed**, **18 skipped**,
  and zero failed or errored (83.35s). Report
  `test_results_20261204_070502_windows.json`. The new return fixture matched
  six output lines. All 217 earlier outcomes matched P0124.
- Five focused Go append cases passed in both compilation modes (21.460s,
  `-count=1`). The new case checked **14** releases and three live returned
  concatenations per mode. It covered once-only arguments, target replacement,
  cleanup of another owned local, and caller use of the returned value.
- The Windows Go quick protocol passed all **43** groups (283.140s, `-count=1`).
- All **170** allocation probes passed (200.687s). Each new probe measured
  65 releases and 16 live returned concatenations after 16 calls, compared
  with 33 releases and 48 live allocations on the baseline. All 168 prior
  measurements matched P0124.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.067s).

See the [P0125 record](passes/P0125-release-borrowed-identity-joins-in-append-returns.md).

---

## Historical P0124 checkpoint

**Date:** December 4, 2026 UTC

**Pass:** P0124 - release borrowed identity joins in Console wrapper appends

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0123 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47250221069)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **217** entries. **199 passed**, **18 skipped**,
  and zero failed or errored (50.62s). Report
  `test_results_20261204_010202_windows.json`. The new wrapper fixture matched
  12 output lines. All 216 earlier outcomes matched P0123.
- Five focused Go append cases passed in both compilation modes (9.680s,
  `-count=1`). The new case checked **40,019** releases per mode. It covered
  both writers, once-only factory arguments, target replacement, continued
  target use, and one retained join from the fallback wrapper.
- The Windows Go quick protocol passed all **43** groups (173.453s, `-count=1`).
- All **168** allocation probes passed (150.574s). The new probes measured
  57 releases and zero live allocations after 16 wrapper calls per mode. All
  166 earlier measurements matched P0123.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.043s).

See the [P0124 record](passes/P0124-release-borrowed-identity-joins-in-wrapper-appends.md).

---

## Historical P0123 checkpoint

**Date:** December 4, 2026 UTC

**Pass:** P0123 - release borrowed identity joins in appends printed by Console

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0122 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47193088488)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **216** entries. **198 passed**, **18 skipped**,
  and zero failed or errored (84.07s). Report
  `test_results_20261203_190603_windows.json`. The new Console fixture matched
  nine output lines. All 215 earlier outcomes matched P0122.
- Four focused Go append cases passed in both compilation modes (13.273s,
  `-count=1`). The new case checked **40,016** releases and an empty registry
  before shutdown in each mode. Tests covered both writers, target replacement
  during once-only argument evaluation, and the target's continued use.
- The Windows Go quick protocol passed all **43** groups (286.373s, `-count=1`).
- All **166** allocation probes passed (228.166s). After 16 appends per mode,
  the new probes measured 57 releases and zero live allocations. All 164 prior
  measurements matched P0122.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.071s).

See the [P0123 record](passes/P0123-print-appends-with-borrowed-identity-joins.md).

---

## Historical P0122 checkpoint

**Date:** December 3, 2026 UTC

**Pass:** P0122 - release borrowed identity joins in snapshot initializers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0121 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47125354023)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **215** entries. **197 passed**, **18 skipped**,
  and zero failed or errored (85.56s). Report
  `test_results_20261203_130045_windows.json`. The new snapshot fixture matched
  nine output lines. All 214 previous outcomes matched P0121.
- Three focused Go append subtests passed in both compilation modes (10.342s,
  `-count=1`). In each mode, the snapshot case checked **60,018** releases
  and an empty registry before shutdown. Tests used mutable, const, and loop-header
  snapshots and checked independent target storage and once-only arguments.
- The Windows Go quick protocol passed all **43** groups (261.244s, `-count=1`).
- All **164** allocation probes passed (254.015s). After eight initializers
  per mode the new probes measured 49 releases and zero live allocations.
  All 162 prior measurements matched P0121.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.055s).

See the [P0122 record](passes/P0122-release-borrowed-identity-snapshot-operands.md).

---

## Historical P0121 checkpoint

**Date:** December 3, 2026 UTC

**Pass:** P0121 - release borrowed identity joins after complete appends

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0120 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47064780292)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **214** entries. **196 passed**, **18 skipped**,
  and zero failed or errored (60.07s). Report
  `test_results_20261203_070718_windows.json`. The new append fixture matched
  six lines of exact output. All 213 previous outcomes matched P0120.
- The focused Go append group passed **113** subtests (77.866s, `-count=1`).
  In ordinary and imported module-entry compilation, the new case checked
  **40,010** releases and an empty allocation registry before shutdown. It
  exercised destination replacement, a once-only side effect, null operands,
  independent caller backing, and a borrowed self-append.
- The Windows Go quick protocol passed all **43** groups (172.907s, `-count=1`).
- All **162** allocation probes passed (155.202s). The new probes measured 33
  releases and zero live allocations per mode. All 160 earlier measurements
  matched P0120.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.042s).

See the [P0121 record](passes/P0121-release-borrowed-identity-append-operands.md).

---

## Historical P0120 checkpoint

**Date:** December 3, 2026 UTC

**Pass:** P0120 - release borrowed identity append joins after Console wrapper calls

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0119 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/47019900198)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **213** entries. **195 passed**, **18 skipped**,
  and zero failed or errored (82.95s). Report
  `test_results_20261203_010411_windows.json`. All 212 other outcomes matched
  P0119. The expanded Console fixture matched 23 lines of exact output.
- Focused Go argument, discard, assignment, and initializer groups passed
  **133** subtests (22.141s, `-count=1`). In each mode, 10,000 repetitions
  checked that the writers and wrappers read the original joins, release them
  after returning, evaluate each argument once, and preserve the caller's
  backing at reference count one.
- The Windows Go quick protocol passed all **43** groups (258.026s, `-count=1`).
- All **160** allocation probes passed (240.629s). The two new wrapper probes
  checked 17 releases and zero live allocations before shutdown. All 158
  earlier measurements matched P0119.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.069s).

See the [P0120 record](passes/P0120-release-borrowed-identity-append-wrappers.md).

---

## Historical P0119 checkpoint

**Date:** December 3, 2026 UTC

**Pass:** P0119 - release borrowed identity append joins after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0118 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46963656232)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **213** entries. **195 passed**, **18 skipped**,
  and zero failed or errored (84.87s). Report
  `test_results_20261202_191314_windows.json`. All 212 other outcomes matched
  P0118. The expanded Console fixture matched 22 lines of exact output.
- Focused Go argument, discard, assignment, and initializer groups passed
  **133** subtests (19.285s, `-count=1`). In each mode, 10,000 repetitions
  verified both writers read and release the original joins, evaluate each
  argument once, and preserve the caller's backing at reference count one.
- The five append-return fixtures affected by the earlier release passed in
  both modes (18.055s, `-count=1`). Each checks one more real release and one
  fewer live allocation before shutdown.
- The Windows Go quick protocol passed all **43** groups (267.352s, `-count=1`).
- All **158** allocation probes passed (207.698s). Both new probes checked 17
  releases and zero live allocations before shutdown. All 156 earlier
  measurements matched P0118.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.048s).

See the [P0119 record](passes/P0119-print-borrowed-identity-appends.md).

---

## Historical P0118 checkpoint

**Date:** December 2, 2026 UTC

**Pass:** P0118 - release borrowed identity append joins after standalone calls

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0117 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46899773149)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **213** entries. **195 passed**, **18 skipped**,
  and zero failed or errored (154.78s). Report
  `test_results_20261202_131442_windows.json`. All 212 other outcomes matched
  P0117. The expanded discard fixture matched nine lines of exact output.
- The focused Go discard, assignment, and initializer groups passed **128**
  subtests (35.207s, `-count=1`). Each mode repeated a nonnull call and a null
  call 10,000 times, verifying immediate release of each original join, both
  argument effects, and survival of the caller backing at reference count one.
- The Windows Go quick protocol passed all **43** groups (519.380s, `-count=1`).
- All **156** allocation probes passed (237.021s). Both new probes checked
  17 releases and zero live references before shutdown. All 154 earlier
  measurements matched P0117.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.147s).

See the [P0118 record](passes/P0118-discard-borrowed-identity-appends.md).

---

## Historical P0117 checkpoint

**Date:** December 2, 2026 UTC

**Pass:** P0117 - adopt borrowed identity append joins in complete assignments

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0116 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46839974425)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **213** entries. **195 passed**, **18 skipped**,
  and zero failed or errored (50.90s). Report
  `test_results_20261202_070402_windows.json`. All 212 other entries matched
  P0116's outcomes. The expanded fixture matched nine lines of exact output.
- The focused Go assignment and initializer groups passed **124** subtests
  (8.368s, `-count=1`). Each mode repeated the three new assignments 10,000
  times, checking exact allocation identity, RHS and release order, argument
  effects, null, and zero remaining live allocations per repetition.
- The Windows Go quick protocol passed all **43** groups (175.195s, `-count=1`).
- All **154** allocation probes passed (146.055s). Both new probes checked
  17 releases and zero live references before shutdown. All 152 earlier
  measurements matched P0116.
- The Windows build and Linux cross-build passed. Python runner tests passed
  **5/5** (0.044s).

See the [P0117 record](passes/P0117-adopt-borrowed-identity-append-assignments.md).

---

## Historical P0116 checkpoint

**Date:** December 2, 2026 UTC

**Pass:** P0116 - adopt borrowed identity append joins in scalar initializers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0115 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46793285377)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **213** entries. **195 passed**, **18 skipped**,
  and zero failed or errored (48.54s). Report
  `test_results_20261202_011142_windows.json`. All 212 other entries matched
  P0115's outcomes. The expanded fixture matched 17 lines of exact output.
- The focused Go initializer group passed **86** subtests (5.059s, `-count=1`).
  Each mode checked 10,000 joins against the exact original pointer, plus one
  null input. The caller's backing stayed live through each call, and every
  join was released at caller scope exit.
- The Windows Go quick protocol passed all **43** groups (162.038s, `-count=1`).
- All **152** allocation probes passed (128.088s). Both new probes released
  18 allocations and had zero live at shutdown. The caller read both inputs
  after each adopted join left scope. All 150 earlier measurements matched P0115.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.041s).

See the [P0116 record](passes/P0116-adopt-borrowed-identity-append-initializers.md).

---

## Historical P0115 checkpoint

**Date:** December 2, 2026 UTC

**Pass:** P0115 - clean up locals when a directly appended identity call borrows a parameter

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0114 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46733977176)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **213** entries. **195 passed**, **18 skipped**,
  and zero failed or errored (73.21s). Report
  `test_results_20261201_190545_windows.json`. All 212 previous outcomes matched
  P0114. The new fixture matched five lines of exact output.
- Five focused Go regressions passed in ordinary and module-entry compilation
  (14.065s, `-count=1`). The new case checked 11 releases and five live
  allocations per mode, including the rebound control's retained local.
- The Windows Go quick protocol passed all **43** groups (221.798s, `-count=1`).
- All **150** allocation probes passed (137.157s). Both new probes released
  eight old destinations and eight spare locals, preserved the caller's
  backing through all eight appends, and kept eight returned joins live.
  All 148 prior measurements matched P0114.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.059s).

See the [P0115 record](passes/P0115-clean-up-identity-parameter-append-returns.md)
for baseline and handoff details.

---

## Historical P0114 checkpoint

**Date:** December 1, 2026 UTC

**Pass:** P0114 - clean up locals when a conditional identity call borrows a parameter

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0113 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46666455173)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **212** entries. **194 passed**, **18 skipped**,
  and zero failed or errored (48.78s). Report
  `test_results_20261201_130102_windows.json`. All 211 previous outcomes matched
  P0113. The new fixture matched six lines of exact output.
- Four focused Go regressions passed in ordinary and module-entry compilation
  (7.943s, `-count=1`). The new case checked 12 releases and seven live
  allocations per mode, including retained locals for the rebound control.
- The Windows Go quick protocol passed all **43** groups (162.669s, `-count=1`).
- All **148** allocation probes passed (128.69s). Both new probes released
  eight old destinations and eight spare locals, preserved the caller's
  backing through all eight appends, and kept eight returned joins live.
  All 146 prior measurements matched P0113.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.045s).

See the [P0114 record](passes/P0114-clean-up-conditional-identity-parameter-append-returns.md)
for baseline and handoff details.

---

## Historical P0113 checkpoint

**Date:** December 1, 2026 UTC

**Pass:** P0113 - release locals after conditional identity-call appends

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0112 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46605925626)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **211** entries. **193 passed**, **18 skipped**,
  and zero failed or errored (75.21s). Report
  `test_results_20261201_071111_windows.json`. All 210 previous outcomes matched
  P0112. The new fixture matched six lines of exact output.
- The focused Go regressions passed in ordinary and module-entry compilation
  (6.062s, `-count=1`). The new case checked 13 releases and seven live
  allocations per mode, including retained locals for the unproven callee.
- The Windows Go quick protocol passed all **43** groups (260.013s, `-count=1`).
- All **146** allocation probes passed (282.429s). Each new probe released
  eight old destinations and eight suffix locals and preserved eight returned
  joins. All 144 prior allocation measurements matched P0112.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.052s).

See the [P0113 record](passes/P0113-clean-up-conditional-identity-append-returns.md)
for baseline and handoff details.

---

## Historical P0112 checkpoint

**Date:** December 1, 2026 UTC

**Pass:** P0112 - append conditional borrowed string parameters

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0111 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46559138897)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **210** entries. **192 passed**, **18 skipped**,
  and zero failed or errored (102.75s). Report
  `test_results_20261201_011107_windows.json`. All 209 previous outcomes matched
  P0111. The new fixture matched eight lines of exact output.
- The focused Go regression passed in ordinary and module-entry compilation
  (5.888s, `-count=1`). Each mode checked 17 releases and eight live allocations,
  including retained locals for the conservative rebound case.
- The Windows Go quick protocol passed all **43** groups (263.399s, `-count=1`).
- All **144** allocation probes passed (165.783s). Both new probes released
  eight old destinations and eight spare locals, then released the caller's
  backing in its own scope. Each probe preserved eight joins. All 142 prior
  measurements matched P0111.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.137s).

See the [P0112 record](passes/P0112-clean-up-conditional-parameter-append-returns.md)
for baseline and handoff details.

---

## Historical P0111 checkpoint

**Date:** December 1, 2026 UTC

**Pass:** P0111 - clean up owned locals after a conditional append on return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0110 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46503419630)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **209** entries. **191 passed**, **18 skipped**,
  and zero failed or errored (54.77s). Report
  `test_results_20261130_190422_windows.json`. All 208 previous outcomes
  matched P0110. The new fixture matched three lines of exact output.
- All 16 selected Go append subtests passed (37.090s, `-count=1`). The new
  case checked 12 releases and three live return values per mode, covering
  a named operand, conditional self-append, and a literal branch.
- The Windows Go quick protocol passed all **43** groups (192.122s, `-count=1`).
- All **142** allocation probes passed (150.744s). Eight calls per mode released
  all eight separate operands and all eight old destinations. All eight joins
  stayed live for their callers. All 140 prior measurements matched P0110.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.068s).

See the [P0111 record](passes/P0111-clean-up-conditional-local-append-returns.md)
for baseline and handoff details.

---

## Historical P0110 checkpoint

**Date:** November 30, 2026 UTC

**Pass:** P0110 - clean up owned locals after a literal-only conditional append on return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0109 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46436158380)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **208** entries. **190 passed**, **18 skipped**,
  and zero failed or errored (54.27s). Report
  `test_results_20261130_130511_windows.json`. All 207 previous outcomes
  matched P0109. The new fixture matched three lines of exact output.
- All 15 selected Go append subtests passed (32.139s, `-count=1`). The new
  case checked 11 releases and three live return values per mode, with
  short-circuit evaluation and both nested branches.
- The Windows Go quick protocol passed all **43** groups (187.207s, `-count=1`).
- All **140** allocation probes passed (143.589s). Eight calls per mode made
  16 releases. The eight spare locals and eight old destinations were released,
  and all eight returned joins stayed live. All 138 previous measurements
  matched P0109.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.042s).

See the [P0110 record](passes/P0110-clean-up-conditional-literal-append-returns.md)
for baseline and handoff details.

---

## Historical P0109 checkpoint

**Date:** November 30, 2026 UTC

**Pass:** P0109 - clean up owned locals after appending a literal on return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0108 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46379818410)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **207** entries. **189 passed**, **18 skipped**,
  and zero failed or errored (90.59s). Report
  `test_results_20261130_070206_windows.json`. All 206 previous outcomes
  matched P0108. The new fixture matched three lines of exact output.
- Ten focused Go append-return cases passed (35.820s, `-count=1`). The new
  case checked eight releases and three live return values in each mode.
- The Windows Go quick protocol passed all **43** groups (296.289s, `-count=1`).
- All **138** allocation probes passed (195.348s). Eight calls per mode made
  16 releases, up from eight at P0108. The eight spare locals were released
  and all eight joins stayed live for callers. All 136 previous measurements
  matched P0108.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.078s).

See the [P0109 record](passes/P0109-clean-up-literal-append-returns.md)
for baseline and handoff details.

---

## Historical P0108 checkpoint

**Date:** November 30, 2026 UTC

**Pass:** P0108 - clean up owned locals after appending a borrowed parameter on return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0107 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46339529375)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **206** entries. **188 passed**, **18 skipped**,
  and zero failed or errored (55.56s). Report
  `test_results_20261130_010629_windows.json`. All 205 previous outcomes
  matched P0107. The new fixture matched six lines of exact output.
- Nine focused Go append return cases passed (18.878s, `-count=1`). The new
  case checked seven releases and five live allocations per mode, covering
  both branches, a null operand, the caller's argument, and a rebound parameter.
- The Windows Go quick protocol passed all **43** groups (176.260s, `-count=1`).
- All **136** allocation probes passed (137.224s). Eight calls per mode made
  17 releases, up from nine at P0107. The eight spare locals were released,
  the caller could still use the argument, and all eight joins stayed live
  for the caller. All 134 previous measurements matched P0107.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.050s).

See the [P0108 record](passes/P0108-clean-up-parameter-append-returns.md)
for baseline and handoff details.

---

## Historical P0107 checkpoint

**Date:** November 30, 2026 UTC

**Pass:** P0107 - clean up a named owned operand on a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0106 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46305269440)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **205** entries. **187 passed**, **18 skipped**,
  and zero failed or errored (58.30s). Report
  `test_results_20261129_190657_windows.json`. All 204 previous outcomes
  matched P0106. The new fixture matched five lines of exact output.
- Eight focused Go append return cases passed (19.786s, `-count=1`). The new
  case checked nine releases and four live return values per mode, including
  a self-append and an append with a borrowed parameter.
- The Windows Go quick protocol passed all **43** groups (187.797s, `-count=1`).
- All **134** allocation probes passed (151.598s). Eight direct append returns
  per mode made 16 releases, up from eight at P0106. The eight operands were
  released and the eight concatenations stayed live for callers. All 132
  previous measurements matched P0106.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.044s).

See the [P0107 record](passes/P0107-clean-up-named-append-returns.md)
for baseline and handoff details.

---

## Historical P0106 checkpoint

**Date:** November 29, 2026 UTC

**Pass:** P0106 - clean up borrowed local backing on a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0105 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46271281012)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **204** entries. **186 passed**, **18 skipped**,
  and zero failed or errored (59.17s). Report
  `test_results_20261129_130424_windows.json`. All 203 previous outcomes
  matched P0105. The new fixture matched five lines of exact output.
- Seven focused Go append return cases passed (16.461s, `-count=1`). The new
  case checked eight releases and five live allocations per mode, including
  the use of a borrowed operand from an imported callee.
- The Windows Go quick protocol passed all **43** groups (191.380s, `-count=1`).
- All **132** allocation probes passed (291.709s). Eight direct append returns
  per mode made 16 releases, up from eight at P0105. The eight backing locals
  were released and the eight concatenations stayed live for callers. All
  130 previous measurements matched P0105.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.045s).

See the [P0106 record](passes/P0106-clean-up-borrowed-append-returns.md)
for baseline and handoff details.

---

## Historical P0105 checkpoint

**Date:** November 29, 2026 UTC

**Pass:** P0105 - clean up other owned strings on a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0104 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46241139309)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **203** entries. **185 passed**, **18 skipped**,
  and zero failed or errored (57.60s). Report `test_results_20261129_070325_windows.json`.
  All 202 previous entries matched P0104. The new fixture matched three
  lines of exact output.
- Six focused Go append return cases passed (14.843s, `-count=1`). The new case
  checked 14 releases and two live returned strings per mode, including calls
  to an imported factory.
- The Windows Go quick protocol passed all **43** groups (189.371s, `-count=1`).
- All **130** allocation probes passed (147.217s). Eight direct append returns
  per mode made 88 releases, up from 80 at P0104. The eight second locals
  were released and the eight concatenations remained live for callers.
  All 128 previous measurements matched.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.049s).

See the [P0105 record](passes/P0105-clean-up-locals-on-append-return.md)
for baseline and handoff details.

---

## Historical P0104 checkpoint

**Date:** November 29, 2026 UTC

**Pass:** P0104 - release four returned appends in a direct append return

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0103 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46214643772)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **202** entries. **184 passed**, **18 skipped**,
  and zero failed or errored (52.43s). Report `test_results_20261129_010138_windows.json`.
  The new direct append return fixture matched all six output lines. All
  201 previous entries matched P0103's statuses, outputs, and skip or error messages.
- Focused Go append cases passed (10.680s, `-count=1`). The new case
  checked 26 releases and five expected live strings per mode, including
  calls to an imported factory.
- The Windows Go quick protocol passed all **43** groups (167.054s, `-count=1`).
- All **128** allocation probes passed (131.644s). Eight direct append returns
  per mode made 80 releases and left zero fourth joins live, down from eight
  at P0103. The eight fifth results stayed live for the caller. All 126 previous
  measurements matched.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.046s).

See the [P0104 record](passes/P0104-return-appends-with-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0103 checkpoint

**Date:** November 29, 2026 UTC

**Pass:** P0103 - release four returned appends before a Console wrapper

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0102 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46185640061)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **201** entries. **183 passed**, **18 skipped**,
  and zero failed or errored (59.41s). Report `test_results_20261128_190457_windows.json`.
  The new wrapper fixture matched all ten output lines. All 200 previous entries
  matched P0102's statuses, outputs, and skip or error messages.
- Focused Go append cases passed (8.363s, `-count=1`). The new case checked
  37 releases per mode and confirmed the extra-statement wrapper's operand
  was the sole live entry before shutdown. The separate focused argument group
  passed (3.401s, `-count=1`).
- The Windows Go quick protocol passed all **43** groups (208.462s, `-count=1`).
- All **126** allocation probes passed (151.04s). For each writer and mode,
  eight appends made 88 releases and left zero fourth joins live, down from
  eight at P0102. All 122 previous measurements matched.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.050s).

See the [P0103 record](passes/P0103-wrap-appends-with-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0102 checkpoint

**Date:** November 28, 2026 UTC

**Pass:** P0102 - release four returned appends before printing an append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0101 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46153526292)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **200** entries. **182 passed**, **18 skipped**,
  and zero failed or errored (84.37s). Report `test_results_20261128_130315_windows.json`.
  The new Console append fixture matched exact output. All 199 previous entries
  matched P0101's statuses, outputs, and diagnostic or skip messages.
- Both focused Go tests passed (5.458s, `-count=1`). The new Console append
  fixture verified 27 live releases per mode and an empty registry before shutdown.
- The Windows Go quick protocol passed all **43** groups (259.461s, `-count=1`)
  after the direct Console emission assertion was updated.
- All **122** allocation probes passed (225.992s). For each writer and mode,
  eight appends made 88 releases and left zero fourth joins live, down from
  eight at P0101. All 118 previous measurements matched.
- The Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.053s).

See the [P0102 record](passes/P0102-print-appends-with-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0101 checkpoint

**Date:** November 28, 2026 UTC

**Pass:** P0101 - release four returned appends in snapshot initializers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0100 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46124891497)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **199** entries. **181 passed**, **18 skipped**,
  and zero failed or errored (67.57s). Report `test_results_20261128_070518_windows.json`.
  The new snapshot fixture matched exact output. All 198 previous entries
  matched P0100's statuses, outputs, and skip reasons.
- Both focused Go tests passed (6.210s, `-count=1`). For the snapshot fixture,
  the harness verified 130,027 live releases in each mode and an empty registry
  before shutdown.
- The Windows Go quick protocol passed all **43** groups (247.270s, `-count=1`).
- All **118** allocation probes passed (164.331s). In each mode, eight snapshot
  initializers made 104 releases and left zero fourth joins live, down from
  eight at P0100. All 116 previous measurements matched.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.049s).

See the [P0101 record](passes/P0101-initialize-from-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0100 checkpoint

**Pass:** P0100 - release four returned appends after a complete append statement

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0099 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46097089086)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **198** entries. **180 passed**, **18 skipped**,
  and zero failed or errored (67.24s). Report `test_results_20261128_010833_windows.json`.
  The new append fixture matched exact output. All 197 previous entries matched
  P0099's statuses, outputs, and skip reasons.
- The focused Go test passed in both modes (3.267s, `-count=1`). The harness
  verified 110,013 live releases per mode and an empty registry before shutdown.
- The Windows Go quick protocol passed all **43** groups (180.507s, `-count=1`).
- All **116** allocation probes passed (147.110s). Eight complete appends per
  mode left zero fourth joins live, down from eight at P0099. All 114 previous
  measurements matched.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.059s).

See the [P0100 record](passes/P0100-append-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0099 checkpoint

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0098 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46061777001)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **197** entries. **179 passed**, **18 skipped**,
  and zero failed or errored (64.76s). Report `test_results_20261127_190827_windows.json`.
  The wrapper fixture adds one output line and reports four argument evaluations.
  The other 196 entries matched P0098's statuses, outputs, and skip reasons.
- The focused Go tests passed (17.980s, `-count=1`). In each mode, 10,000 groups
  verified once-only arguments and original-pointer release for two direct and
  two wrapper calls per group.
- The Windows Go quick protocol passed all **43** groups (175.945s, `-count=1`).
- All **114** allocation probes passed (137.943s). Eight calls per wrapper and
  mode left zero fourth joins live, down from eight at P0098. All 110 prior
  measurements matched.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.050s).

See the [P0099 record](passes/P0099-wrap-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0098 checkpoint

**Date:** November 27, 2026 UTC

**Pass:** P0098 - release four returned appends after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0097 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/46013496222)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **197** entries. **179 passed**, **18 skipped**,
  and zero failed or errored (63.88s). Report `test_results_20261127_130110_windows.json`.
  The Console fixture added two expected lines. The other 196 entries matched
  P0097's statuses, outputs, and skip reasons.
- The focused Go tests passed (18.539s, `-count=1`). In each mode, 10,000 paired
  calls verified once-only argument evaluation and release of the original
  fourth join after either writer observed it.
- The Windows Go quick retry passed all **43** groups (174.044s, `-count=1`)
  after the existing return fixture was updated to require the additional
  release. Its expected output stayed the same.
- All **110** allocation probes passed (136.866s). Eight calls per writer and
  mode left zero live fourth joins, down from eight at P0097. The other 106
  measurements matched P0097.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.054s).

See the [P0098 record](passes/P0098-print-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0097 checkpoint

**Date:** November 27, 2026 UTC

**Pass:** P0097 - discard the final join from four returned appends

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0096 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/45963647397)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **197** entries. **179 passed**, **18 skipped**,
  and zero failed or errored (66.00s). Report `test_results_20261127_070424_windows.json`.
  The discard fixture printed one new expected argument count. The other 196
  entries matched P0096's statuses, outputs, and skip reasons.
- The focused Go tests passed (16.372s, `-count=1`). In each mode the discard
  harness ran 10,000 fourth-join calls and verified once-only arguments,
  original-pointer release at reference count one, and an empty registry.
- The Windows Go quick protocol passed all **43** groups (175.573s, `-count=1`).
- All **108** allocation probes passed (132.007s). Eight standalone calls per
  mode left zero original joins live, down from eight at P0096. All 106 prior
  measurements matched.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner tests passed **5/5** (0.033s).

See the [P0097 record](passes/P0097-discard-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0096 checkpoint

**Date:** November 27, 2026 UTC

**Pass:** P0096 - adopt four returned appends in complete scalar assignments

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0095 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/45927057532)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **197** entries. **179 passed**, **18 skipped**,
  and zero failed or errored (68.22s). Report `test_results_20261127_010426_windows.json`.
  The assignment fixture printed the fourth join and its argument count. The
  other 196 entries matched P0095's statuses, outputs, and skip reasons.
- The focused Go tests passed (12.485s, `-count=1`). In each mode, the harness
  ran 10,000 paired assignments and verified once-only arguments, release of the
  current destination after the call, and an empty registry at scope exit.
- The Windows Go quick protocol passed all **43** groups (178.724s, `-count=1`).
- All **106** allocation probes passed (124.685s). Eight assignments per mode
  left zero original joins live, down from eight at P0095. All 104 prior
  measurements matched.
- The Windows build and Linux cross-build passed **15/15** steps each. Python
  runner tests passed **5/5** (0.049s).

See the [P0096 record](passes/P0096-assign-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0095 checkpoint

**Date:** November 27, 2026 UTC

**Pass:** P0095 - adopt four returned appends in scalar initializers

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0094 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/45888665473)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **197** entries. **179 passed**, **18 skipped**,
  and zero failed or errored (64.94s). Report `test_results_20261126_190729_windows.json`.
  The initializer fixture printed two new expected lines. All other statuses,
  outputs, and skip reasons matched P0094.
- The focused Go tests passed (67.475s, `-count=1`). Ordinary and imported
  factory calls verified original pointer identity, once-only argument
  evaluation, and an empty registry after 10,000 independent scope exits each.
- The Windows Go quick protocol passed all **43** groups (170.749s, `-count=1`).
- All **104** allocation probes passed (129.14s). Eight direct scalar
  initializers per mode left zero joins live, down from eight at P0094.
  All 102 prior measurements matched.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner unit tests passed **5/5** (0.047s).

See the [P0095 record](passes/P0095-adopt-four-returned-appends.md)
for baseline and handoff details.

---

## Historical P0094 checkpoint

**Date:** November 26, 2026 UTC

**Pass:** P0094 - release three-append factory operands in direct append returns

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0093 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/45835953349)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **197** entries. **179 passed**, **18 skipped**,
  and zero failed or errored (66.85s). Report `test_results_20261126_130004_windows.json`.
  All 196 prior statuses, outputs, and skip reasons matched P0093.
- The focused Go regressions passed in ordinary and module-entry modes
  (5.864s, `-count=1`). The new fixture counted 32 releases and verified
  six expected live results before shutdown. Both modes exercised
  destination replacement, once-only argument evaluation, and caller use.
- The Windows Go quick protocol passed all **43** groups (210.808s Go suite
  time, `-count=1`).
- All **102** allocation probes passed (150.499s). Eight direct append returns
  per mode left eight live results, down from 16 live joins at P0093. All 100
  prior measurements matched P0093.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner unit tests passed **5/5** (0.051s).

See the [P0094 record](passes/P0094-return-appends-with-three-returned-appends.md)
for baseline and handoff details.

---

## Historical P0093 checkpoint

**Date:** November 26, 2026 UTC

**Pass:** P0093 - release three-append factory operands before Console wrapper calls

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0092 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/45781591416)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **196** entries. **178 passed**, **18 skipped**,
  and zero failed or errored (59.69s). Report `test_results_20261126_070216_windows.json`.
  All 195 prior statuses, passing outputs, and skip reasons matched P0092.
- The focused Go regressions passed in ordinary and module-entry modes (3.403s,
  `-count=1`). Each checked fixture counted 22 releases and verified an empty
  registry before shutdown cleanup. Both wrappers printed the updated destination.
- The Windows Go quick protocol passed all **43** groups (170.493s Go suite
  time, `-count=1`).
- All **100** allocation probes passed (116.527s). Eight appends per wrapper
  and mode left zero live joins, down from eight at P0092. All 96 prior
  measurements matched P0092.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner unit tests passed **5/5** (0.047s).

See the [P0093 record](passes/P0093-wrap-appends-with-three-returned-appends.md)
for baseline and handoff details.

---

## Historical P0092 checkpoint

**Date:** November 26, 2026 UTC

**Pass:** P0092 - release three-append factory operands before Console prints an append

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0.

- [P0091 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/45740317726)
  passed on Windows and Ubuntu at the verified parent SHA.
- `zig build test` discovered **195** entries. **177 passed**, **18 skipped**, and
  zero failed or errored (71.66s). Report `test_results_20261126_010640_windows.json`.
  All 194 prior entry statuses, passing outputs, and skip reasons matched P0091.
- The focused Go regression passed in ordinary and module-entry modes (3.110s,
  `-count=1`). Each checked harness counted 22 releases and verified an empty
  registry before shutdown cleanup. Both writers produced exact output with
  once-only argument evaluation and the current destination value.
- All **96** allocation probes passed (112.586s). Eight appends per writer
  and mode left zero live joins, down from eight at P0091. All 92 previous
  measurements matched P0090.
- The Windows Go quick protocol passed all **43** groups (164.229s Go suite
  time, `-count=1`).
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Python runner unit tests passed **5/5** (0.048s).

See the [P0092 record](passes/P0092-print-appends-with-three-returned-appends.md)
for baseline and handoff details.

---

## Historical P0091 checkpoint

**Date:** November 26, 2026 UTC

**Pass:** P0091 - provision re2c in a required Windows CI step

**Platform/toolchain:** Windows with Zig 0.17.1 and re2c 3.0 built from upstream source.

- [P0090 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/45691819027)
  passed on Ubuntu. The Windows job stopped before testing because Chocolatey
  failed to install re2c and Zig could not start the lexer generator.
- The corrected Windows setup verified the upstream archive, built re2c with
  CMake and Visual Studio, and published the directory of the working executable.
  Checksum corruption and a native command failure each stopped the step before
  it could publish a PATH entry. `actionlint` passed.
- A clean-cache Windows build passed **15/15** steps with the newly built re2c.
  `zig build test` passed **176**, skipped **18**, and reported zero failures or
  errors (63.27s). All 194 entry statuses, passing outputs, and skip reasons
  matched P0090. Report `test_results_20261125_190358_windows.json` uses local time.
- The Windows Go quick protocol passed all **43** groups (166.996s Go suite
  time, `-count=1`). The cached Linux cross-build passed **15/15** steps.
- Python runner unit tests passed **5/5** (0.043s).

See the [P0091 record](passes/P0091-windows-ci-re2c.md) for the checks and handoff.

---

## Historical P0090 checkpoint

**Date:** November 25, 2026 UTC

**Pass:** P0090 - release the final join from three returned appends in an append initializer

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0089 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0089 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45630310875).
- `zig build test` discovered **194** entries. **176 passed**, **18 skipped**,
  with zero failures or errors (54.79s). Report
  `test_results_20261125_130206_windows.json` verifies exact output for the new
  fixture and the same statuses and skip reasons for all 193 prior entries.
- The focused Go append initializer regression passed in ordinary and module-entry
  modes (3.107s, `-count=1`). The checked harness made 110,023 single-reference
  releases per mode and verified an empty registry before shutdown cleanup.
  It checked independent snapshot storage, destination replacement during
  operand evaluation, and a once-only argument increment.
- The Windows Go quick protocol passed all **43** groups (146.884s Go suite
  time, `-count=1`).
- All **92** allocation audit probes passed (99.092s). Eight append initializers
  per mode made 88 releases with zero live final joins, down from eight live
  joins on P0089. All 90 prior measurements matched P0089.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Native Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.041s).

See the [P0090 record](passes/P0090-initialize-from-three-returned-appends.md) for scope and limits.

---

## Historical P0089 checkpoint

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0088 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0088 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45573508995).
- `zig build test` discovered **193** entries. **175 passed**, **18 skipped**,
  with zero failures or errors (55.10s). Report
  `test_results_20261125_070047_windows.json` verifies exact output for the new
  fixture and the same statuses and skip reasons for all 192 prior entries.
- The focused Go append regression passed in ordinary and module-entry modes
  (2.851s, `-count=1`). The checked harness made 90,011 single-reference
  releases in each mode and verified an empty registry before shutdown
  cleanup. The arguments replaced the destination and incremented the counter once.
- The Windows Go quick protocol passed all **43** groups (143.078s Go suite
  time, `-count=1`).
- All **90** allocation audit probes passed (95.635s). Eight complete appends
  per mode made 72 releases with zero live final joins, down from eight live
  joins on P0088. All 88 prior measurements matched P0088.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Native Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.043s).

See the [P0089 record](passes/P0089-append-three-returned-appends.md) for scope and limits.

---

## Historical P0088 checkpoint

**Date:** November 25, 2026 UTC

**Pass:** P0088 - release the final join from three returned appends after Console wrapper calls

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0087 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0087 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45530946894).
- `zig build test` discovered **192** entries. **174 passed**, **18 skipped**,
  with zero failures or errors (69.33s). Report
  `test_results_20261125_010137_windows.json` verifies exact fixture output
  and the same entry statuses and skip reasons as P0087.
- Focused Go argument, initializer and discard regressions passed (14.213s,
  `-count=1`). Checked ordinary and imported paths ran each wrapper 10,000
  times. Each Console writer read the original final join at reference count
  one. The caller released that pointer after the wrapper returned, and the
  factory argument ran once.
- The Windows Go quick protocol passed all **43** groups (164.130s Go suite
  time, `-count=1`).
- All **88** allocation audit probes passed (105.656s). Eight calls per
  wrapper per mode made 56 releases and left zero live final joins, down
  from eight live joins on P0087. All 84 prior measurements matched P0087.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Native Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.033s).

See the [P0088 record](passes/P0088-wrap-three-returned-appends.md) for scope and limits.

---

## Historical P0087 checkpoint

**Date:** November 25, 2026 UTC

**Pass:** P0087 - release the final join from three returned appends after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0086 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0086 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45477398152).
- `zig build test` discovered **192** entries. **174 passed**, **18 skipped**,
  with zero failures or errors (52.48s). Report
  `test_results_20261124_190441_windows.json` verifies exact Console fixture
  output and the same entry statuses and skip reasons as P0086.
- Focused argument, initializer and discard Go checks passed (11.941s,
  `-count=1`). The checked harness ran each writer 10,000 times per mode
  and verified original-pointer identity, release after the writer, once-only
  argument evaluation, and an empty registry after each paired call.
- The Windows Go quick protocol passed all **43** groups (140.193s Go suite
  time, `-count=1`).
- All **84** allocation audit probes passed (101.143s). Eight calls per writer
  per mode made 56 releases and left zero final joins live, down from eight
  live on P0086. The other 80 measurements matched P0086.
- The native Windows build and Linux cross-build passed **15/15** steps each.
  Native Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.042s).

See the [P0087 record](passes/P0087-print-three-returned-appends.md) for scope and limits.

---

## Historical P0086 checkpoint

**Date:** November 24, 2026 UTC

**Pass:** P0086 - discard the final join from three returned appends

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0085 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0085 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45411129575).
- `zig build test` discovered **192** entries. **174 passed**, **18 skipped**,
  with zero failures or errors (50.90s). Report
  `test_results_20261124_130246_windows.json` verifies exact discard fixture
  output and the same entry statuses and skip reasons as P0085.
- The focused discard, assignment and initializer Go regressions passed
  (10.971s, `-count=1`). The checked harness verified 10,000 three-append
  calls per mode, including once-only argument evaluation, original-pointer
  release and an empty registry after each call.
- The Windows Go quick protocol passed all **43** groups (131.206s Go suite
  time, `-count=1`).
- All **80** allocation audit probes passed (83.517s). Eight standalone calls
  in each mode made 56 releases and left zero final joins live, down from eight
  on P0085. The other 78 measurements matched P0085.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.057s).

See the [P0086 record](passes/P0086-discard-three-returned-appends.md) for scope and limits.

---

## Historical P0085 checkpoint

**Date:** November 24, 2026 UTC

**Pass:** P0085 - adopt the final join from three returned appends in a complete scalar assignment

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0084 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0084 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45353940033).
- `zig build test` discovered **192** entries. **174 passed**, **18 skipped**,
  with zero failures or errors (57.48s). Report
  `test_results_20261124_070517_windows.json` confirms the new assignment output
  and the same entry statuses and skip reasons as P0084.
- The focused assignment and initializer Go checks passed (10.967s, `-count=1`).
  The lifetime harness repeated the paired assignments 10,000 times per mode
  and verified original-pointer release order and an empty registry after each call.
- The Windows Go quick protocol passed all **43** groups (156.826s Go suite time,
  `-count=1`).
- All **78** allocation audit probes passed (92.004s). Eight assignments in each
  mode made 64 releases and left zero final joins live, down from eight on P0084.
  The other 76 measurements matched P0084.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.051s).

See the [P0085 record](passes/P0085-assign-three-returned-appends.md) for scope and limits.

---

## Historical P0084 checkpoint

**Date:** November 24, 2026 UTC

**Pass:** P0084 - adopt the final join from three returned appends in a direct scalar initializer

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0083 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0083 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45309986340).
- `zig build test` discovered **192** entries. **174 passed**, **18 skipped**,
  with zero failures or errors (71.17s). Report
  `test_results_20261124_010058_windows.json` confirms exact output in the
  extended initializer fixture and the same statuses and skip reasons as P0083.
- The focused initializer and returned-append Go checks passed (9.477s and
  4.403s, `-count=1`). The lifetime harness released the original final join
  in 10,000 repetitions per mode. The updated return fixture had four live
  allocations before shutdown, down from five, with 25 releases per mode.
- The Windows Go quick rerun passed all **43** groups (171.245s Go suite time,
  `-count=1`).
- All **76** allocation audit probes passed (113.453s). Eight calls in each
  mode made 56 releases and left zero final joins live, down from eight on
  P0083. The other 74 measurements matched P0083.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.066s).

See the [P0084 record](passes/P0084-adopt-three-returned-appends.md) for scope and limits.

---

## Historical P0083 checkpoint

**Date:** November 24, 2026 UTC

**Pass:** P0083 - release the final join from two returned appends in a directly returned append

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0082 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0082 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45256716669).
- `zig build test` discovered **192** entries. **174 passed**, **18 skipped**,
  with zero failures or errors. Report `test_results_20261123_190115_windows.json`
  confirms exact fixture output and matching statuses and skip reasons for all
  191 earlier entries.
- Four focused Go groups passed (54.760s, `-count=1`). The new regression
  checked 25 nonnull releases and five still-registered allocations for each
  mode before shutdown. The caller read the concatenation after return, and
  the replacement argument's side effect ran once.
- Windows Go quick passed all **43** groups (146.671s Go suite time, `-count=1`).
- All **76** allocation audit probes passed (73.957s). Eight calls in each
  mode made 56 releases and left eight returned allocations live. P0082 made
  48 releases and left sixteen joins live per mode. All 74 earlier probes
  matched.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.061s).

See the [P0083 record](passes/P0083-return-appends-with-nested-joins.md) for scope and limits.

---

## Historical P0082 checkpoint

**Date:** November 23, 2026 UTC

**Pass:** P0082 - release the final join from two returned appends before a Console wrapper prints an append

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0081 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0081 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45194744940).
- `zig build test` discovered **191** entries. **173 passed**, **18 skipped**,
  with zero failures or errors. Report `test_results_20261123_130638_windows.json`
  confirms exact fixture output and the same statuses and skip reasons for all
  190 earlier entries.
- Four focused Go groups passed (44.732s, `-count=1`). Each checked binary
  made 22 nonnull releases for the new regression and retained only the join
  from the extra-statement wrapper before shutdown. Both proven wrappers
  printed the installed string, which remained readable afterward.
- Windows Go quick passed all **43** groups (144.218s Go suite time, `-count=1`).
- All **74** allocation audit probes passed (74.874s). Eight calls through each
  wrapper made 56 nonnull releases and left zero factory joins live in each
  mode. P0081 made 48 releases and left eight live. All 70 earlier probes
  matched.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.048s).

See the [P0082 record](passes/P0082-wrap-appends-with-nested-joins.md) for scope and limits.

---

## Historical P0081 checkpoint

**Date:** November 23, 2026 UTC

**Pass:** P0081 - release the final join from two returned appends before printing an append

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0080 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0080 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45142890890).
- `zig build test` discovered **190** entries. **172 passed**, **18 skipped**,
  with zero failures or errors. Report `test_results_20261123_072451_windows.json`
  confirms exact fixture output and the same statuses and skip reasons for all
  189 earlier entries.
- Four focused Go groups passed (38.045s, `-count=1`). Each checked binary
  made 16 nonnull releases for the new regression and left zero allocations
  live before shutdown. Both writers printed the installed string, which
  remained readable as the destination afterward.
- Windows Go quick passed all **43** groups (129.001s, `-count=1`).
- All **70** allocation audit probes passed (62.467s). Eight calls to each
  writer made 56 nonnull releases and left zero joins live in each mode.
  P0080 made 48 releases and left eight live. All 66 earlier probes matched.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.031s).

See the [P0081 record](passes/P0081-print-appends-with-nested-joins.md) for scope and limits.

---

## Historical P0080 checkpoint

**Date:** November 23, 2026 UTC

**Pass:** P0080 - release the final join from two returned appends in a snapshot initializer

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0079 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0079 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45092901302).
- `zig build test` discovered **189** entries. **171 passed**, **18 skipped**,
  with zero failures or errors. Report `test_results_20261123_015234_windows.json`
  confirms exact fixture output and the same statuses and skip reasons for all
  188 earlier entries.
- Four focused Go groups passed (40.859s, `-count=1`). The checked ordinary and
  module-entry executables each made 90,019 nonnull releases and left zero live
  allocations before shutdown. The snapshot remained readable after destination
  replacement, and the destination remained readable after snapshot cleanup.
- Windows Go quick passed all **43** groups (166.191s, `-count=1`).
- All **66** allocation audit probes passed (80.877s). Eight isolated
  initializers made 72 releases and left zero factory joins live in each mode.
  P0079 made 64 releases and left eight live. All 64 previous probes matched.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.045s).

See the [P0080 record](passes/P0080-initialize-from-nested-join-appends.md) for scope and limits.

---

## Historical P0079 checkpoint

**Date:** November 23, 2026 UTC

**Pass:** P0079 - release the final join from two returned appends after a complete append statement

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0078 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0078 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45058950909).
- `zig build test` discovered **188** entries. **170 passed**, **18 skipped**,
  with zero failures or errors (57.43s). Report
  `test_results_20261122_180443_windows.json` confirms exact output for the new
  fixture and the same statuses and skip reasons for all 187 earlier entries.
- Four focused Go groups passed (40.277s, `-count=1`). The checked ordinary and
  module-entry executables each made 70,009 releases, including the calls that
  exercised replacement during argument evaluation and borrowed self-append.
- Windows Go quick passed all **43** groups (136.797s, `-count=1`).
- All **64** allocation audit probes passed (71.254s). Eight isolated appends
  made 56 releases and left zero joins live in each mode, compared with 48
  releases and eight live joins on P0078. All 62 previous probes matched.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is tracked in CI.
- Python runner unit tests passed **5/5** (0.030s).

See the [P0079 record](passes/P0079-append-nested-returned-joins.md) for scope and limits.

---

## Historical P0078 checkpoint

**Date:** November 22, 2026 UTC

**Pass:** P0078 - release the final join from two returned appends after a Console wrapper returns

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0077 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0077 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/45026250607).
- `zig build test` discovered **187** entries. **169 passed**, **18 skipped**,
  with zero failures or errors (53.94s). Report
  `test_results_20261122_120313_windows.json` confirms exact wrapper output
  and the same statuses and unannotated skip paths as P0077.
- Both focused Go groups passed (9.501s, `-count=1`). Each writer read the
  original final join in 10,000 checked calls through its wrapper per mode.
- Windows Go quick passed all **43** groups (128.533s, `-count=1`).
- All **62** allocation audit probes passed (64.829s). Eight wrapper calls
  made 40 releases and left zero final joins live in each mode. P0077 made
  32 releases and left eight live. The other 60 measurements matched P0077.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.046s).

See the [P0078 record](passes/P0078-wrap-nested-returned-joins.md) for scope and limits.

---

## Historical P0077 checkpoint

**Date:** November 22, 2026 UTC

**Pass:** P0077 - release the final join from two returned appends after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0076 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0076 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44997427544).
- `zig build test` discovered **187** entries. **169 passed**, **18 skipped**,
  with zero failures or errors (66.04s). Report
  `test_results_20261122_060729_windows.json` confirms exact output for both
  writers and the same entry statuses, skip paths and reasons as P0076.
- Both focused Go groups passed (11.509s, `-count=1`). Each writer read
  the original final join before caller release in 10,000 checked calls per mode.
- Windows Go quick passed all **43** groups (155.605s, `-count=1`).
- All **62** allocation audit probes passed (77.149s). Eight direct writes
  left zero final joins live per mode, down from eight on P0076. The 58
  remaining P0076 measurements matched. Two new wrapper probes each left
  eight final joins live.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.067s).

See the [P0077 record](passes/P0077-print-nested-returned-joins.md) for scope and limits.

---

## Historical P0076 checkpoint

**Date:** November 22, 2026 UTC

**Pass:** P0076 - discard the final join from two returned appends

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0075 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0075 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44969995144).
- `zig build test` discovered **187** entries. **169 passed**, **18 skipped**,
  with zero failures or errors (162.29s). Report `test_results_20261122_000310_windows.json`
  confirms the discard fixture's exact output and the same skip paths and reasons
  as P0075.
- Windows Go quick passed all **43** groups (394.374s, `-count=1`). The
  focused assignment, discard, and initializer rerun passed (57.333s). The checked discard
  harness verified 10,000 two-append calls per mode with once-only argument
  evaluation and release of the original final pointer at reference count one.
- All **60** allocation audit probes passed (215.615s). Eight standalone calls
  left zero final joins live in each mode, down from eight on P0075. All 58
  earlier measurements matched P0075.
- Native Windows and Linux cross-builds passed **15/15** steps each. Native
  Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.121s).

See the [P0076 record](passes/P0076-discard-nested-returned-joins.md) for scope and limits.

---

## Historical P0075 checkpoint

**Date:** November 22, 2026 UTC

**Pass:** P0075 - adopt the final join from two returned appends in a scalar assignment

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0074 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0074 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44939209746).
- `zig build test` discovered **187** entries. **169 passed**, **18 skipped**,
  with zero failures or errors (56.26s). Report `test_results_20261121_180340_windows.json`
  shows identical skip paths and reasons to P0074.
- The focused Go assignment and initializer regressions passed (13.047s,
  `-count=1`). In each mode, 10,000 scopes checked the original pointers and
  release order for two assignments per scope, including RHS argument replacement.
- All **58** ownership audit probes passed (63.806s). Eight assignments left
  zero live joins in each mode, down from eight on P0074. The other 56
  measurements matched P0074.
- Windows Go quick passed all **43** groups (133.490s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.032s).

See the [P0075 record](passes/P0075-assign-nested-returned-joins.md) for scope and limits.

---

## Historical P0074 checkpoint

**Date:** November 21, 2026 UTC

**Pass:** P0074 - adopt the final join from two returned appends

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0073 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0073 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44907693639).
- `zig build test` discovered **187** entries. **169 passed**, **18 skipped**,
  with zero failures or errors (50.34s). Report `test_results_20261121_120323_windows.json`
  shows the same skip paths and reasons as P0073.
- The focused Go initializer and append regressions passed (29.915s, `-count=1`).
  Each of 10,000 nested initializer calls per mode released the original final
  join at reference count one and emptied the allocation registry. The existing
  append-return fixture made 49 releases per mode and left two unproven final
  results live before shutdown.
- All **56** ownership audit probes passed (56.143s). The eight calls went from
  eight live joins to zero in each mode. The other 54 measurements matched P0073.
- Windows Go quick passed all **43** groups (123.073s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.043s).

See the [P0074 record](passes/P0074-adopt-nested-returned-joins.md) for scope and limits.

---

## Historical P0073 checkpoint

**Date:** November 21, 2026 UTC

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0072 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0072 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44879397034).
- `zig build test` discovered **187** entries. **169 passed**, **18 skipped**,
  with zero failures or errors (53.81s). Report
  `test_results_20261121_060912_windows.json` confirms exact output for the
  new fixture and the same skip paths and reasons as P0072.
- The focused Go regression passed in ordinary and module-entry modes
  (2.930s, `-count=1`). Both checked and normally linked programs produced
  the expected output. Each mode made **49** checked releases and had **10**
  final results registered before shutdown.
- All **54** ownership audit probes passed (58.677s). In each new probe,
  eight calls went from 24 releases and 16 live allocations to 32 releases
  and eight final results. The other 52 measurements matched P0072.
- Windows Go quick passed all **43** groups (135.255s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.047s).

See the [P0073 record](passes/P0073-return-appends-with-returned-joins.md) for scope and limits.

---

## Historical P0072 checkpoint

**Date:** November 21, 2026 UTC

**Pass:** P0072 - release proven returned joins in appends passed to Console wrappers

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0071 CI passed on Windows and Ubuntu at the verified parent SHA.
  See the [P0071 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44848733343).
- `zig build test` discovered **186** entries. **168 passed**, **18 skipped**,
  with zero failures or errors (143.88s). Report
  `test_results_20261121_000614_windows.json` confirms exact output for the
  new fixture and the same skip paths and reasons as P0071.
- Four focused Go groups passed (104.574s, `-count=1`). Each mode checked
  10,000 repeated wrapper calls, 40,009 nonnull releases at reference count one,
  and zero live allocations before shutdown. The destination remained readable
  after the wrapper returned.
- All **52** ownership audit probes passed (138.854s). Eight qualified calls
  per mode went from 32 releases and eight live joins to 40 releases and
  zero live joins. The other 50 measurements matched the parent.
- Windows Go quick passed all **43** groups (349.757s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.153s).

See the [P0072 record](passes/P0072-wrap-appends-with-returned-joins.md) for scope and limits.

---

## Historical P0071 checkpoint

**Date:** November 21, 2026 UTC

**Pass:** P0071 - release proven returned joins in appends printed by Console

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0070 CI passed on Windows and Linux at the verified parent SHA.
  See the [P0070 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44799863088).
- `zig build test` discovered **185** entries. **167 passed**, **18 skipped**,
  with zero failures or errors (51.96s). Report
  `test_results_20261120_180917_windows.json` confirms the new fixture's exact
  output and the same skip paths and reasons as P0070.
- Four focused Go groups passed (34.786s, `-count=1`). The new regression
  verified both Console writers, 10,000 repeated writes, 40,009 checked releases,
  and zero live allocations before shutdown per mode. The updated destination
  remained readable after printing.
- All **48** ownership audit probes passed (54.564s). Eight printed appends per
  mode went from 32 releases and eight live joins to 40 releases and zero live
  joins. The other 46 measurements matched baseline.
- Windows Go quick passed all **43** groups (129.200s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.063s).

See the [P0071 record](passes/P0071-print-appends-with-returned-joins.md) for scope and limits.

---

## Historical P0070 checkpoint

**Date:** November 20, 2026 UTC

**Pass:** P0070 - release proven returned joins in append initializers

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0069 CI passed on Windows and Linux at the verified parent SHA.
  See the [P0069 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44741352440).
- `zig build test` discovered **184** entries. **166 passed**, **18 skipped**,
  with zero failures or errors (49.98s). Report
  `test_results_20261120_120858_windows.json` confirms exact output for the
  new initializer fixture and the same skip paths and reasons as P0069.
- Four focused Go groups passed (28.555s, `-count=1`). In each mode the new
  regression verified 10,000 repeated initializers, independent destination
  and snapshot lifetimes, 70,015 checked releases, and zero live allocations
  before shutdown.
- All **46** ownership audit probes passed (46.217s). Eight initializers per
  mode went from 48 releases and eight live joins to 56 releases and zero
  live joins. The other 44 measurements matched baseline.
- Windows Go quick passed all **43** groups (115.464s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.044s).

See the [P0070 record](passes/P0070-initialize-from-returned-join-appends.md) for scope and limits.

---

## Historical P0069 checkpoint

**Date:** November 20, 2026 UTC

**Pass:** P0069 - release proven returned joins after complete append statements

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0068 CI passed on Windows and Linux at the verified parent SHA.
  See the [P0068 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44693285083).
- `zig build test` discovered **183** entries. **165 passed**, **18 skipped**,
  with zero failures or errors (53.23s). Report
  `test_results_20261120_060253_windows.json` confirms exact output for the
  new append fixture and the same skip paths and reasons as P0068.
- Four focused Go groups passed (28.877s, `-count=1`). In each mode the new
  regression verified 10,000 repeated appends, post-argument destination
  reads, 50,007 checked releases and zero live allocations before shutdown.
- All **44** ownership audit probes passed (48.313s). Eight appends per mode
  went from 32 releases and eight live joins to 40 releases and zero live joins.
  The other 42 measurements matched baseline.
- Windows Go quick passed all **43** groups (127.214s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.
- Python runner unit tests passed **5/5** (0.038s).

See the [P0069 record](passes/P0069-append-returned-joins.md) for scope and limits.

---

## Historical P0068 checkpoint

**Date:** November 20, 2026 UTC

**Pass:** P0068 - release proven returned joins after Console wrapper calls

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0067 CI passed on Windows and Linux at the verified parent SHA.
  See the [P0067 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44653585390).
- `zig build test` discovered **182** entries. **164 passed**, **18 skipped**,
  with zero failures or errors (64.58s). Report
  `test_results_20261120_000920_windows.json` confirms exact output for the
  wrapper fixture and the same skip paths as P0067.
- Four focused Go groups passed (17.580s, `-count=1`). Each writer passed
  10,000 original-pointer checks through the wrapper per mode, with once-only
  argument evaluation and no retained joins.
- The ownership audit passed **42** probes (55.628s). Eight isolated wrapper
  calls per mode went from 16 releases and eight survivors to 24 releases
  and zero survivors. The other 40 measurements matched baseline.
- Python runner unit tests passed **5/5** (0.075s).
- Windows Go quick passed all **43** groups (144.413s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.

See the [P0068 record](passes/P0068-wrap-returned-joins.md) for scope and limits.

---

## Historical P0067 checkpoint

**Date:** November 20, 2026 UTC

**Pass:** P0067 - release proven returned joins after direct Console output

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0066 CI passed on Windows and Linux at the verified parent SHA.
  See the [P0066 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44645544287).
- `zig build test` discovered **182** entries. **164 passed**, **18 skipped**,
  with zero failures or errors (114.94s). Report
  `test_results_20261119_181621_windows.json` confirms exact output for the
  updated Console fixture and the same skip paths as P0066.
- Five focused Go groups passed (92.346s, `-count=1`). Each Console writer
  passed 10,000 original-pointer checks per mode with once-only argument
  evaluation and no retained joins.
- The ownership audit passed **40** probes (102.430s). Eight isolated Console
  calls per mode moved from 16 releases and eight survivors to 24 releases
  and zero survivors. The other 38 measurements matched the baseline.
- Python runner unit tests passed **5/5** (0.112s).
- Windows Go quick passed all **43** groups (496.996s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is checked separately by CI.

See the [P0067 record](passes/P0067-print-returned-joins.md) for scope and limits.

---

## Historical P0066 checkpoint

**Date:** November 20, 2026 UTC

**Pass:** P0066 - release proven returned joins after standalone calls

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0065 CI passed on Windows and Linux at the verified parent SHA.
  See the [P0065 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44595800169).
- `zig build test` discovered **182** entries. **164 passed**, **18 skipped**,
  with zero failures or errors (102.63s). Report
  `test_results_20261119_171916_windows.json` confirms the discard fixture
  passed and the skip paths match P0065.
- Focused Go discard, initializer, assignment, and argument groups passed
  (26.331s, `-count=1`). Ordinary and imported module calls each passed
  **10,000** checked discards, verifying once-only argument evaluation,
  release of the original join at reference count one, and an empty registry.
- The ownership audit passed **38** probes (64.188s). In each mode, eight
  isolated discards went from 16 releases and eight surviving joins to
  24 releases and zero survivors. The other 36 measurements matched baseline.
- Python runner unit tests passed **5/5** (0.065s).
- Windows Go quick passed all **43** groups (207.748s, `-count=1`).
- Windows native and Linux cross-builds passed **15/15** steps each.
  Native Linux execution is verified separately by CI.

See the [P0066 record](passes/P0066-discard-returned-joins.md) for scope and limits.

---

## Historical P0065 checkpoint

**Date:** November 19, 2026 UTC

**Pass:** P0065 - adopt proven returned joins in scalar string assignments

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0064 CI passed on Windows and Linux at the verified parent SHA.
  See the [P0064 CI run](https://github.com/Ddemon26/DreamCompiler/actions/runs/44530574682).
- `zig build test` discovered **182** entries. **164 passed**, **18 skipped**,
  with zero failures or errors (41.04s). Report
  `test_results_20261119_120914_windows.json`.
- Focused Go assignment, initializer and append regressions passed (19.207s).
  Ordinary and imported module calls each ran **10,000** checked scopes with
  two join assignments per scope. Each scope verified the exact allocation
  bases and release order, reference count one, a peak of four live
  allocations and an empty registry.
- The ownership audit passed **36** probes (31.375s). Eight isolated assignments
  in each mode made 32 releases, with survivors down from eight to zero.
- Python runner unit tests passed **5/5** (0.036s).
- Windows Go quick protocol passed all **43** groups (108.450s, `-count=1`).
- Windows native build and Linux cross-build passed **15/15** steps each.
  Native Linux runtime verification comes from CI.

See the [P0065 record](passes/P0065-assign-returned-joins.md) for scope and limits.

---

## Historical P0064 checkpoint

**Date:** November 19, 2026 UTC

**Pass:** P0064 - adopt proven returned joins in scalar string initializers

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0063 [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44477695219)
  passed on Windows and Linux at the verified parent SHA.
- `zig build test` discovered **182** entries. **164 passed**, **18 skipped**,
  with zero failures or errors (60.27s). Report
  `test_results_20261119_060528_windows.json`.
- Focused Go initializer and return-append regressions passed (7.550s).
  Ordinary and imported module calls each ran **10,000** checked declarations.
  Each declaration released the original join at reference count one and left
  the registry empty. Both checked and normally linked programs matched exact
  output. The P0063 return-append regression still measured 29 releases and
  12 survivors per mode.
- The ownership audit passed **34** probes (33.860s). Eight isolated calls in
  each mode had 24 releases, with survivors down from eight to zero.
- Python runner unit tests passed **5/5** (0.068s).
- Windows Go quick protocol passed all **43** groups (141.473s, `-count=1`).
- Windows native build and Linux cross-build passed **15/15** steps each.
  Native Linux runtime verification comes from CI.

See the [P0064 record](passes/P0064-adopt-returned-joins.md) for scope and limits.

---

## Historical P0063 checkpoint

**Date:** November 19, 2026 UTC

**Pass:** P0063 - release proven factory operands in direct append returns

**Platform/toolchain:** Windows with Zig 0.17.1.

- P0062 [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44434733409)
  passed on Windows and Linux at the verified parent SHA.
- `zig build test` discovered **182** entries. **164 passed**, **18 skipped**,
  with zero failures or errors (58.44s). Report
  `test_results_20261119_000727_windows.json`.
- Focused Go return-append regression passed in ordinary and module-entry modes
  (4.457s). Each mode verified exact output, **29** nonnull releases, and
  **12** live returned allocations before shutdown.
- The ownership audit passed **34 probes** (41.896s). The isolated eight-call
  return went from **16 releases and 16 survivors** to **24 releases and eight
  survivors** in each mode. The caller could read the join throughout.
- Python test-runner unit tests passed **5/5** (0.059s).
- Windows Go quick protocol passed **43** groups (164.436s, `-count=1`).
- Windows native build and Linux cross-build passed **15/15** build steps each.

See the [P0063 record](passes/P0063-owned-append-return.md) for the remaining
caller ownership limits. Native Linux runtime verification comes from CI.

---

## Historical P0062 checkpoint

**Date:** November 19, 2026 UTC

**Pass:** P0062 - restore CI Python setup on Ubuntu 26.04

**Platform/toolchain:** Windows, Zig 0.17.1, Python 3.13.17.

- P0061 [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44376422082)
  failed during Python 3.8 setup on Ubuntu 26.04. The Windows job was canceled.
- Updated workflow passed `actionlint` v1.7.11 with identical 43-group Go
  selectors in CI, Make, and PowerShell.
- `zig build test`: **181 discovered, 163 passed, 18 skipped, zero failures
  or errors** (58.35s). Report: `test_results_20261118_180634_windows.json`.
- Python test-runner unit tests: **5 passed** (0.047s).
- Windows Go quick protocol: **43 groups passed** (127.753s, `-count=1`).
- Linux cross-build: **15/15** build steps succeeded.

See the [P0062 record](passes/P0062-ci-python-setup.md). Native Linux validation
of P0062 comes from CI.

---

## Historical P0061 checkpoint

**Date:** November 18, 2026 UTC

**Pass:** P0061 - release proven factory operands in appends passed to Console wrappers

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0060 exact-parent native Linux and Windows [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44323725290)
  passed.
- `zig build test`: **181 discovered, 163 passed, 18 skipped, zero failures
  or errors** (51.75s). Report: `test_results_20261118_120053_windows.json`.
- Focused append, initializer, argument, and assignment Go groups: **four
  passed** (23.043s). The new regression checks 10,000 wrapper appends per mode,
  20,008 nonnull releases, zero allocations live before shutdown, and
  successful destination reuse after the wrapper returns.
- `python codex/python/owned_result_audit.py`: **32 probes passed** (34.977s).
  The isolated wrapper append moved from **16 releases and eight survivors**
  in P0060 to **24 releases and zero survivors** in each mode. The
  two-statement wrapper control retained one original in each mode.
- Python test-runner unit tests: **5 passed** (0.053s).
- Windows Go quick protocol: **43 groups passed** (116.625s, `-count=1`).
- Native build and Linux cross-build: **15/15** steps succeeded each. Native
  Linux runtime validation for P0061 is tracked in CI.

See the [P0061 record](passes/P0061-owned-append-wrapper.md) for details and
the remaining ownership cases.

---

## Historical P0060 checkpoint

**Date:** November 18, 2026 UTC

**Pass:** P0060 - release proven factory operands in printed string appends

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0059 exact-parent native Linux and Windows [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44315369022)
  passed.
- `zig build test`: **180 discovered, 162 passed, 18 skipped, zero failures
  or errors** (53.92s). Report: `test_results_20261118_072040_windows.json`.
- Focused append, initializer, argument, and assignment Go groups: **four
  passed** (21.628s). The new regression checks 10,000 printed appends per
  mode, 20,008 nonnull releases, zero allocations live before shutdown, and
  successful destination reuse after printing.
- `python codex/python/owned_result_audit.py`: **28 probes passed** (32.914s).
  The isolated printed append moved from **16 releases and eight survivors**
  in P0059 to **24 releases and zero survivors** in each mode.
- Python test-runner unit tests: **5 passed** (0.047s).
- Windows Go quick protocol: **43 groups passed** (120.827s, `-count=1`).
- Native build and Linux cross-build: **15/15** steps succeeded each. Native
  Linux runtime validation for P0060 is tracked in CI.

See the [P0060 record](passes/P0060-owned-append-console.md) for details and
the remaining ownership cases.

---

## Historical P0059 checkpoint

**Date:** November 18, 2026 UTC

**Pass:** P0059 - release proven factory operands in string append initializers

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0058 exact-parent native Linux and Windows [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44310991032)
  passed.
- `zig build test`: **179 discovered, 161 passed, 18 skipped, zero failures
  or errors** (55.29s). Report: `test_results_20261118_063302_windows.json`.
- Focused append, initializer, argument, and assignment Go groups: **four
  passed** (20.189s). The new regression checks 10,000 append initializers
  per mode, 50,013 nonnull releases, zero allocations live before shutdown,
  and independent destination/snapshot storage.
- `python codex/python/owned_result_audit.py`: **26 probes passed** (31.859s).
  The isolated initializer moved from **32 releases and eight survivors**
  in P0058 to **40 releases and zero survivors** in both modes.
- Python test-runner unit tests: **5 passed** (0.036s).
- Windows Go quick protocol: **43 groups passed** (128.677s, `-count=1`).
- Native build and Linux cross-build: **15/15** steps succeeded each. Native
  Linux runtime validation for P0059 is tracked in CI.

See the [P0059 record](passes/P0059-owned-append-initializer.md) for details and
the remaining ownership cases.

---

## Historical P0058 checkpoint

**Date:** November 18, 2026 UTC

**Pass:** P0058 - release proven factory operands after owned string append

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0057 exact-parent native Linux and Windows [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44298800009)
  passed.
- `zig build test`: **178 discovered, 160 passed, 18 skipped, zero failures
  or errors** (59.72s). Report: `test_results_20261118_060712_windows.json`.
- Focused append, initializer, argument, and assignment Go groups: **four
  passed** (17.051s). The new subtest checks 10,000 append repetitions per
  mode, 30,012 nonnull releases per mode, zero survivors before shutdown, exact
  generated C, and exact checked and normally linked output.
- `python codex/python/owned_result_audit.py`: **24 probes passed** (28.084s).
  The isolated append moved from **16 releases and eight survivors** at P0057
  to **24 releases and zero survivors** in each mode. The aggregate went from
  **six releases and one survivor** to **seven releases and zero survivors**.
- Python test-runner unit tests: **5 passed** (0.044s).
- Windows Go quick protocol: **43 groups passed** (131.950s, `-count=1`).
- Native build and Linux cross-build: **15/15** steps succeeded each. Native
  Linux runtime validation for P0058 is tracked in CI.

See the [P0058 record](passes/P0058-owned-call-append.md) for the remaining
ownership cases and validation evidence.

---

## Historical P0057 checkpoint

**Date:** November 18, 2026 UTC

**Pass:** P0057 - release proven factory results after direct Console output

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0056 exact-parent native Linux and Windows [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44259186333)
  passed.
- `zig build test`: **177 discovered, 159 passed, 18 skipped, zero failures
  or errors** (57.21s). Report: `test_results_20261118_044750_windows.json`.
- Focused Go argument, discard and indexed Console groups: **three passed**
  (7.009s). The checked identity harness exercised **10,000 direct calls per
  writer and 10,000 wrapper calls per mode**. It observed the original
  allocation at reference count one and zero survivors after each release.
  Generated-C, exact-output and Linux harness cross-link checks passed.
- `python codex/python/owned_result_audit.py`: **22 probes passed** (26.942s).
  Each direct writer went from **0 releases/8 live** at P0056 to **8/0** in
  both modes. The aggregate went from **5/2** to **6/1**.
- Python test-runner unit tests: **5 passed** (0.052s).
- Windows Go quick protocol: **43 groups passed** on rerun (124.747s,
  `-count=1`). The initial run exposed a Console emission expectation in the
  initializer fixture, which now checks the complete release sequence.
- Native build and Linux cross-build: **15/15** steps succeeded each. The
  local Linux check was a cross-build.

See the [P0057 record](passes/P0057-direct-console-ownership.md) for the rules
and the remaining ownership cases.

---

## Historical P0056 checkpoint

**Date:** November 18, 2026 UTC

**Pass:** P0056 - release proven factory arguments after Console wrappers

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0055 exact-parent native Linux and Windows [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/44213186405)
  passed.
- `zig build test`: **177 discovered, 159 passed, 18 skipped, zero failures
  or errors** (58.96s). Report: `test_results_20261118_002529_windows.json`.
- Focused Go wrapper and parser recovery groups: **both passed** (4.608s).
  The native checked harness verifies **10,000 calls per mode**. The factory
  original stays readable through Console output, releases at reference count
  one and never leaves more than one live allocation. Generated-C checks,
  normal linking, Linux harness cross-links and exact output passed.
- `python codex/python/owned_result_audit.py`: **18 probes passed** (20.912s).
  Per mode, the isolated wrapper now has **8 releases/0 live** before
  shutdown and the aggregate has **5/2**. The static field and sibling
  controls still each have **0/1**.
- Python test-runner unit tests: **5 passed** (0.055s).
- Windows Go quick protocol: **43 groups passed** (119.340s, `-count=1`).
- Native build and Linux cross-build: **15/15** steps succeeded each. The
  local Linux check was a cross-build.

See the [P0056 record](passes/P0056-owned-call-argument.md) for the rules and
the remaining ownership cases.

---

## Historical P0055 checkpoint

**Date:** November 18, 2026 UTC

**Pass:** P0055 - audit proven factory results passed as arguments

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0054 exact-parent [CI 44193733124](https://github.com/Ddemon26/DreamCompiler/actions/runs/44193733124)
  passed natively on Linux and Windows.
- `zig build --summary all`: **15/15 succeeded**.
- `python codex/python/owned_result_audit.py`: **18 probes passed** (23.658s).
  Per mode, eight isolated `view(owned())` calls left **zero nonnull releases
  and eight live originals** before shutdown. The static-store and sibling
  controls each left **zero releases and one live original**. Existing
  initializer, assignment, discard, and aggregate counts were unchanged.
  Generated-C and exact stdout checks, native UBSan execution, normal linking
  and Windows-to-Linux harness cross-links passed in both modes.
- Reused P0054's November 17 full Dream suite (**158 passed, 18 skipped,
  zero failures or errors**), **42 Go quick groups**, **five Python runner
  tests**, and **15/15 Linux cross-build steps**. Those suites and the full
  cross-build were not rerun in this audit.

See the [argument contract](../docs/development/owned-call-argument.md) and
[P0055 record](passes/P0055-owned-call-argument-audit.md). Compiler emission is
unchanged. Release after the selected wrapper returns remains to be implemented.

---

## Historical P0054 checkpoint

**Date:** November 17, 2026 UTC

**Pass:** P0054 - release discarded proven factory results

**Platform/toolchain:** Windows, Zig 0.17.1.

- P0053 exact-parent native Linux and Windows [CI 44155266595](https://github.com/Ddemon26/DreamCompiler/actions/runs/44155266595)
  passed.
- Baseline `zig build test`: **175 discovered, 157 passed, 18 skipped, zero failures
  or errors** (66.82s, `test_results_20261117_154217_windows.json`).
- Before the fix, eight isolated discarded calls added eight live originals
  and zero nonnull releases in each mode. The focused Go test failed the expected
  generated-C release gates in both modes (0.643s).
- Focused Go ownership groups: **90 subtests passed** (11.602s, `-count=1`).
  The new group verifies 10,000 original-pointer releases per mode at reference
  count one and peak live count one. No survivor remains after any call. Checked
  and normally linked execution produce identical output for the scoped fixture.
- Ownership audit: **12 probes passed** (13.901s). Per mode, isolated discard
  reached **8 releases/0 live** and the aggregate other-consumer case **4/3**.
  Prior assignment and initializer cases retain their measured counts.
- Final `zig build test`: **176 discovered, 158 passed, 18 skipped, zero failures
  or errors** (57.49s, `test_results_20261117_154619_windows.json`).
- Python test-runner unit tests: **5 passed** (0.042s).
- Windows Go quick protocol: **42 groups passed** (122.767s, `-count=1`).
- Linux cross-build: **15/15 steps succeeded**. Native P0054 Linux runtime
  verification is tracked by CI.

See [P0054](passes/P0054-owned-call-discard.md) for exact commands and scope.
Append, Console output and argument consumption still retain results in the
aggregate case. The next audit starts with `view(owned())`.

---

## Historical P0052 checkpoint

**Date:** November 17, 2026 UTC

**Pass:** P0052 - adopt complete-statement owned factory assignments

**Platform/toolchain:** Windows; Zig 0.17.1.

- Parent P0051 native Linux/Windows [CI 44036460739](https://github.com/Ddemon26/DreamCompiler/actions/runs/44036460739)
  passed. Clean approved checkout/attached branch/origin equals fetched parent.
- Baseline `zig build test`: **174 discovered/156 passed/18 skipped/zero failures
  or errors**, **48.11s**, `test_results/test_results_20261117_060416_windows.json`.
- Pre-fix ten-probe audit: **10.564s**, both isolated assignment modes retain
  **three originals/four nonnull releases**. Focused pre-fix test fails both
  adoption C gates, **0.793s**; excluded context controls pass.
- Final two focused groups: **86 subtests pass, 7.771s** (12 assignment, 74
  initializer). Existing 28 definition controls in each mode additionally check
  assignment fallback. Each mode executes 100,000 replacements across 10,000 calls,
  original-pointer release order/refcount one, peak live two, empty after each call.
  Separate return identity and main **19 copies/19 releases** pass with exact output,
  native UBSan, Linux cross-link and normal linking. Prior initializer evidence is
  unchanged. Only eligible assignment C expectations migrate.
- Final ten-probe audit: **10.197s**, isolated assignment **4 releases/0 live**,
  other consumers **3/4** (previous 3/5); owned initializers **6/0**, borrowed **7/0**,
  mixed **4/1** unchanged, per mode. No other consumer assertion changes.
- Final `zig build test`: **175 discovered/157 passed/18 skipped/zero failures or
  errors**, **44.56s**, `test_results/test_results_20261117_060815_windows.json`.
- Python runner unittest command: **five pass, 0.032s**.
- Supported Windows Go quick protocol: **41 groups pass, 96.283s**, `-count=1`.
- Linux cross-build: **15/15 steps pass**. Cross-building/linking does not prove
  native Linux P0052 execution; inspect exact-commit CI after publication.
- Documentation/path, UTF-8, selectors, 52-pass index, BOM, gofmt, Python syntax and
  diff review pass. Checked 254 local Markdown paths and 19 UTF-8 pass files.
  Logs: ignored `build/P0052-*.log`. See [P0052](passes/P0052-owned-call-assignment.md)
  for environment/initial expectation/helper corrections and limits.

The eighteen skips persist. General assignment expressions, remaining consumers,
mixed/method results, nested owned arguments, aliases/containers/destructors/fields,
pointer/class transfer and async/exception unwinding remain separate. Top-level
storage retains program lifetime. Next verify publication/native CI, then audit
complete discarded factory-call statements before implementing another consumer.

---

# Historical P0050 checkpoint

# Most Recent Test Results - DreamCompiler

**Date:** November 17, 2026 UTC

**Pass:** P0050 - adopt proven owned free-function string initializers

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4.

- Approved clean checkout/attached branch/origin equals published P0049
  `f31b174eb5bad57334c915b769d3c7f63cb3ff66`. Exact-parent
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43993419794)
  passed build, Python, quick and full suite. One registered worktree; available
  chats show no competing active project writer. Schedule uses local approved cwd.
- Baseline `zig build test`: **173 discovered, 155 passed, 18 skipped, zero
  failures/errors**, **61.36s**, `test_results/test_results_20261116_192137_windows.json`.
- Corrected pre-fix both-mode regression fails the exact adoption C assertions,
  **0.702s** package time. The C gate stops before runtime. Initial new fixture
  corrections and existing grammar/semantic limits are explained in
  [P0050](passes/P0050-owned-call-initializer.md); no prior assertion is weakened.
- Final focused `go test -count=1 -v -run '^TestCompiler_OwnedCallInitializer$' .`:
  **74 subtests pass**, **6.829s** package time. Each mode checks 10,000 original
  pointer releases/refcount one, peak live count one, zero survivors after each
  call, a separate string-transfer probe, native UBSan, Linux harness cross-link
  and checked/directly linked exact output. Main fixture: **16 copies/15 scoped
  releases** ordinary, **17/16** module (one borrowed import copy). Only the exact
  original top-level global remains at shutdown with refcount one, then none.
- Both modes cover actual forward/imported definitions and same-spelled borrowed
  versus owned factories, snapshots/replacement, absent/typed-null/escaped/empty/
  const/grouped calls, scopes/headers/loops/jumps/returns/collisions. Fifty-six
  emission-only definition controls, four consumer/primitive-positive controls
  and twelve artifact-free unresolved/shadow/binding/null/async rejections pass.
- Supported Windows Go quick protocol: **all 40 groups pass, 151.212s**;
  external compiler tests use `-count=1`. The final focused rerun follows a
  test-only imported-definition discrimination addition; compiler and all other
  group inputs were unchanged. P0037-P0048 fixture/count/refcount assertions
  remain unchanged and pass; no genuine prior fixture migration was required.
- Final `zig build test`: **174 discovered, 156 passed, 18 skipped, zero failures/
  errors**, **80.83s**, `test_results/test_results_20261116_193319_windows.json`
  (local date in result filenames).
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five pass, 0.081s**.
- `python codex/python/owned_result_audit.py`: **eight probes pass, 12.184s**.
  Per mode owned initializers now **6 releases/0 live** (P0049: 6/5); borrowed
  **7/0**, mixed **4/1** and other consumers **3/5** remain unchanged. Checked
  release operands/refcounts, exact C/output, native UBSan and Linux cross-links
  pass. Only eligible C/live counts supersede the measured P0049 checkpoint.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **15/15 steps pass**. Cross-build/cross-linking does not prove native Linux
  P0050 execution; inspect exact-commit CI after publication.
- Final review: **243 local Markdown paths**, **18 UTF-8 pass files**, 50-pass
  index continuity, equal quick/CI selectors matched to all 40 passing groups,
  PowerShell BOM, gofmt, Python syntax and diff checks pass. Existing lifetime
  fixtures/harness/assertions are unchanged. Logs: ignored `build/P0050-*.log`.

The eighteen skips and previous grammar/operator/shape limits persist. This is
only direct declaration adoption from the two-statement proven factory. Top-level
storage keeps program lifetime. General/mixed/method results, nested owned argument
temporaries, other consumers, aliases/containers/destructors/fields, pointer/class
transfer and async/exception unwinding remain separate. Next verify publication/CI,
then audit plain assignment from the same factories into already-owned scalar slots.

---

# Historical P0049 checkpoint - DreamCompiler

**Date:** November 17, 2026 UTC

**Pass:** P0049 - owned string call-result audit and adoption contract

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4.

- Approved clean checkout/attached branch/origin matches P0048
  `7f356d9ab1e2145f0f10fe31142f3db34a09072b`. Its exact-head
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43935983779)
  passed build, runner, Go quick and full Dream suite. One registered worktree;
  available chats show no competing active writer. Schedule uses local approved cwd.
- `zig build test`: **173 discovered, 155 passed, 18 skipped, zero failures/errors**,
  **49.46s**, `test_results/test_results_20261116_180209_windows.json` (local date).
  Compiler sources are unchanged; this is the final compiler checkpoint as well.
- `python codex/python/owned_result_audit.py`: **eight probes pass, 9.439s**,
  ordinary/module-entry modes. Per mode, owned initializer originals: **6 releases /
  5 live**; borrowed initializer controls: **7 / 0**; mixed-provenance initializers:
  **4 / 1**; other consumers: **3 / 5**. Final survivors have original reference
  counts and shutdown empties the registry. These counts measure existing debt,
  not adoption acceptance. Exact C/output, live release operands/refcounts, native
  UBSan, Linux harness cross-link and normally linked output pass. Original allocation
  identities and peak storage are not measured by this audit.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five pass, 0.056s**.
- Supported Windows Go quick protocol: **all 39 groups pass, 101.704s**;
  external compiler tests use `-count=1`. Prior ownership assertions are unchanged.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **15/15 steps pass**. Cross-build/cross-link success is not native Linux audit
  execution. Python syntax and documentation/diff checks are in
  [P0049](passes/P0049-owned-call-result-audit.md). Logs: ignored `build/P0049-*.log`.

Restricted network/Zig access initially failed; approved normal accesses succeeded
without toolchain/cache/configuration changes. Two initial helper/validation launch
path errors occurred before tests ran and were corrected; details are in the pass.
The same eighteen skips and grammar/operator/shape limits persist. Caller adoption
is not implemented. Next verify publication/CI and implement only the
[proven free-function initializer slice](../docs/development/owned-call-result-consumption.md).

---

# Historical P0048 checkpoint - DreamCompiler

**Date:** November 16, 2026 UTC

**Pass:** P0048 - conditional read-only static string-field return cleanup

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4.

- Clean approved checkout/attached branch/origin equals published P0047
  `f06e6c84dfadfeeb93db39cd999145d126b8f16a`; exact-parent
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43874515506)
  passed build, Python, quick and full-suite steps. One registered worktree, no
  competing active writer found. Schedule uses local execution/approved cwd.
- Restricted fetch failed DNS and restricted baseline could not locate Zig's
  installation. Approved normal network/toolchain access succeeded without cache,
  configuration or permission changes.
- Baseline `zig build test`: **172 discovered, 154 passed, 18 skipped, zero failures/
  errors**, **46.94s**; `test_results/test_results_20261116_115736_windows.json`.
- Pre-fix full regression in both ordinary/module-entry modes fails the exact
  capture/cleanup C assertion, **0.535s**. No pre-fix runtime result is claimed:
  the intact assertion stops execution before the checked allocator.
- Final `go test -count=1 -v -run '^TestCompiler_ConditionalStaticReturn$' .` from
  `codex/go`: **246 subtests pass**, **9.247s**. Each lifetime mode checks **67
  nonnull releases** (one receiver, 66 strings), **35 output lines**, live release
  operands/refcounts, native UBSan, Linux harness cross-linking, directly linked
  exact output and **four original-reference owned survivors** until shutdown;
  storage is empty afterward. Independent allocation tally is in the test.
- Mixed static/instance/parameter/local/literal leaves, inherited/hidden owners,
  managed/literal/empty/typed-null backing, scope/header/loop/switch paths,
  collisions, free/static/instance readers, caller/snapshot survival and no-local
  readers are checked. Borrowed static backing is cleared before caller cleanup.
  The other 244 controls check body/leaf/shape barriers and async/exception exits.
  Former eligible static fallbacks migrate to exact positive C; existing lifetime
  assertions remain unchanged. Unsafe mutation/alias/shape sources never run.
- Initial four-group run passes prior member/conditional-member/static groups and
  both new lifetime modes, but fails one new module unselected-call expectation
  (36.343s). Corrected its existing lowered free-function symbol; no compiler,
  grammar, lifetime assertion or semantic change was needed. Native rebuild passed.
- `zig build test`: **173 discovered, 155 passed, 18 skipped, zero failures/errors**,
  **47.26s**; `test_results/test_results_20261116_120305_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five pass**, **0.036s**.
- Supported Windows Go quick protocol: **all 39 groups pass**, **93.816s**,
  conditional static **7.61s**, conditional member **6.97s**, direct member **6.62s**,
  direct static **7.90s**. External compiler tests use `-count=1`; quick/CI selectors
  equal the actual passing groups. Previous ownership/allocator checks pass.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **15/15 steps pass**. Cross-building/cross-linking does not prove native P0048
  Linux runtime behavior; inspect CI after publication.
- Documentation/encoding/BOM/index/annotation/gofmt/diff checks are recorded in
  [P0048](passes/P0048-conditional-static-return.md). Logs: ignored `build/P0048-*.log`.

The same eighteen skips and prior shape/operator/grammar limits persist. Static
value leaves require an unshadowed class qualifier, actual scalar static field/
owner and the unchanged whole-body read-only proof. Valid incoming backing remains
a caller precondition. Other static qualifiers, static pointer/array emission,
caller consumption/retained owned-result accumulation, aliases/containers/
destructors/fields, pointer/class result transfer and async/exception unwinding
remain separate. Next verify publication/native CI, then audit caller consumption
of owned string results before choosing the next bounded implementation slice.

---

# Historical P0047 checkpoint - DreamCompiler

**Date:** November 16, 2026 UTC

**Pass:** P0047 - direct read-only static string-field return cleanup

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4.

- Clean approved checkout/attached branch/origin matched published P0046
  `3e1db012b833c7060217120533d82321d05a9df9`; exact-parent
  [Linux/Windows native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43821203292)
  passed build, Python, quick and full suite. One registered worktree, no competing
  active writer found. Schedule already uses local execution/approved cwd.
- Restricted fetch/CI requests failed network access and restricted baseline could
  not locate Zig's installation. Approved normal network/toolchain access succeeded
  without changing toolchain configuration, caches or permissions.
- Baseline `zig build test`: **171 discovered, 153 passed, 18 skipped, zero failures/
  errors**, **48.75s**; `test_results/test_results_20261116_060710_windows.json`.
- Before fix, `go test -count=1 -v -run '^TestCompiler_StaticMemberReturn$' .` from
  `codex/go`: **both modes failed** the empty pre-shutdown registry assertion,
  **2.637s** (group 2.20s). Native rebuild passed; initial both-mode lifetime check
  then passed, **2.860s** (group 2.43s).
- Final static group: **252 subtests passed**, **9.015s**. Each mode checks **40
  nonnull releases** (one receiver, 39 strings), **23 output lines**, live release
  operands/refcounts, native UBSan, Linux harness cross-linking, directly linked
  exact output and empty pre/post-shutdown registries. Caller backing and independent
  snapshot survive; borrowed static backing is cleared before caller storage exits.
  Exact C checks once-only capture before reverse cleanup, inherited/hidden owners,
  free/static/instance readers, scope/header paths, collisions and no-local returns.
- Static controls comprise 208 shared controls (206 fallback, two migrated static
  positives), 30 expressions (28 fallback, two existing-instance positives), twelve
  artifact-free semantic rejections plus two lifetime modes. Earlier member groups
  passed intermediate broader runs. Initial new expectation failures omitted existing
  assignment parentheses or expected emission for shadow/index sources rejected by
  current semantics; corrected exact C/diagnostic tests preserve compiler behavior.
  No lifetime assertions or unsupported conditional controls were removed.
- `zig build test`: **172 discovered, 154 passed, 18 skipped, zero failures/errors**,
  **46.49s**; `test_results/test_results_20261116_061319_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, **0.043s**.
- Supported Windows Go quick protocol: **all 38 groups passed**, **86.012s**,
  including the static group's 252 subtests and all earlier ownership groups.
  External compiler tests use `-count=1`; existing allocator/reference/shutdown
  assertions remain intact. Both quick selectors and CI include the new group.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-building/cross-linking does not prove native P0047
  Linux runtime behavior; inspect CI after publication.
- Final documentation/diff checks are recorded in
  [P0047](passes/P0047-static-member-return.md). Logs: ignored `build/P0047-*.log`.

The same eighteen skips and prior shape/operator limits persist. Direct static
results require an unshadowed class type, actual scalar static declaration/owner
and the unchanged whole-body read-only proof. Valid incoming backing remains a
caller precondition. Conditional static leaves, other receivers, static pointer/
array declaration emission, caller consumption/retained owned-result accumulation,
class-parameter syntax, aliases/containers/destructors/fields, pointer/class result
transfer and async/exception unwinding remain separate. Next verify publication/
native CI, then qualify conditional static value leaves under the same proof.

---

# Historical P0045 checkpoint - DreamCompiler

**Date:** November 16, 2026 UTC

**Pass:** P0045 - conditional read-only instance string-field return cleanup

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Approved clean checkout/attached branch/origin matched published P0044
  `106d95cd0db5a727e8a7f0a577670f0e81f91b93`. Its
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43793738851)
  passed build, runner, quick and full-suite steps. Schedule already uses local
  execution/approved cwd; one registered worktree, no competing active writer found.
- Restricted fetch failed DNS and restricted baseline could not locate the Zig
  installation. Approved normal network/toolchain access succeeded without
  changing toolchain configuration, caches or permissions.
- Baseline `zig build test`: **170 discovered, 152 passed, 18 skipped, zero failures/
  errors**, 50.92s; `test_results/test_results_20261115_212858_windows.json`.
- Before fix, `go test -count=1 -v -run '^TestCompiler_ConditionalMemberReturn$' .`
  from `codex/go`: **both modes failed**, **50 live allocations instead of four**,
  2.616s (group 2.17s). An earlier test setup failed a global forbidden-release
  assertion because the caller reused the parameter name; renamed the caller
  binding before lifetime reproduction. No cleanup assertion was removed.
- `zig build`: **passed**, exit 0. Initial lifetime group: **both modes passed**,
  3.184s (group 2.74s), initially 57 releases/25 outputs. Final coverage adds two
  inherited two-field calls. A broader five-group run passed the four earlier
  return groups but failed the new index control's C expectation (27.625s);
  corrected its missing existing parentheses without changing compiler behavior.
- Final focused new group: **passed**, 8.627s (group 8.18s). Each mode checks **59
  nonnull releases** (one receiver, 58 strings), **27 output lines**, **four selected
  owned results** with original references before shutdown and an empty registry
  afterward. Native UBSan/live release checks, Linux harness cross-linking and
  directly linked exact output pass. Exact C checks one capture before reverse
  cleanup, selected-local comparisons, inherited casts, collisions and no-local
  returns; no member result copy/retain or receiver release. **196 shared emission
  controls**, **14 expression rejections** and **two nested-else positives** pass.
- `zig build test`: **171 discovered, 153 passed, 18 skipped, zero failures/errors**,
  48.45s; `test_results/test_results_20261115_213338_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.044s.
- Supported Windows Go quick protocol: **all 37 groups passed**, 82.677s; new group
  **6.86s**, prior direct member group **7.09s**. External compiler tests use
  `-count=1`; existing allocator/reference-count/shutdown assertions stay intact.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-linking does not prove native P0045
  Linux runtime behavior; inspect CI after publication.
- **207 local Markdown paths**, UTF-8 in all 17 pass files, PowerShell BOM,
  37-group quick/CI selector and actual-pass equality, 27 annotated outputs,
  P0001-P0045 index continuity, gofmt, full diff review and `git diff --check`
  passed. Logs: ignored `build/P0045-*.log`.

Same eighteen skips and prior shape/operator limits. Conditional member leaves
require the unchanged whole-body read-only proof. Static/local/struct/nested/base
receivers, explicit class parameters, caller consumption, retained owned-result
accumulation, broader aliases/containers/destructors/fields and exception/async
cleanup remain separate. String-index return typing, custom-type for headers and
direct class null initializers remain limited. Next verify publication/native CI,
then audit static scalar string-field result lifetime and mutation/alias barriers.

---

# Historical P0044 checkpoint - DreamCompiler

**Date:** November 16, 2026 UTC

**Pass:** P0044 - read-only direct instance string-field return cleanup

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Clean approved checkout/branch/origin matched published P0043
  `001c5223cc6d9e054b66f8da5f0b821f3731c007`. Its
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43784740261)
  passed build, runner, quick and full-suite steps before work. Schedule already
  uses local execution and the approved cwd; no competing active writer found.
- Restricted fetch failed DNS and restricted baseline could not locate Zig's
  installation. Approved normal network/toolchain access succeeded without
  changing toolchains, caches or permissions.
- Baseline `zig build test`: **169 discovered, 151 passed, 18 skipped, zero failures/
  errors**, 54.00s; `test_results/test_results_20261115_192459_windows.json`.
- Before fix, `go test -count=1 -v -run '^TestCompiler_BorrowedMemberReturn$' .`
  from `codex/go`: **both modes failed** at the empty-before-shutdown registry
  assertion, 2.703s (group 2.24s), after fixing test package/unsupported parameter
  scaffolding. `zig build` passed; initial both-mode lifetime check then passed
  (2.889s, group 2.44s), with 36 releases before two more positive paths were added.
- The new fallback matrix initially used self-type declarations, receiver shadowing
  and async methods rejected by current parsing/semantics. Replaced these with valid
  prior-type alias/constructor and free-async/static-field controls; retained grammar
  limitations. The broader five-group check passed prior groups and failed only the
  invalid async-method fixture (20.723s). No compiler grammar/semantics were changed.
- Final focused new group: **passed**, 8.002s, both modes plus **196 emission-only
  controls**. Each mode checks **38 nonnull releases** (one receiver, 37 strings),
  **21 output lines**, empty pre/post-shutdown registries, native UBSan/live release/
  refcount checks, Linux harness cross-linking and directly linked exact output.
  Exact C requires one capture before reverse cleanup with inherited owner cast,
  no receiver release or result retain/copy, and no-local direct returns. Caller
  receiver/backing and independent snapshot survive subsequent replacement.
- `zig build test`: **170 discovered, 152 passed, 18 skipped, zero failures/errors**,
  52.40s; `test_results/test_results_20261115_193452_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.057s.
- Supported Windows Go quick protocol: **all 36 groups passed**, 77.947s; new group **8.57s**. Prior
  owned/borrowed return allocator/refcount/shutdown assertions remain intact;
  external compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-linking does not prove native P0044
  Linux runtime behavior; inspect CI after publication.
- 201 local Markdown paths, UTF-8/BOM, 36-group quick/CI selector and actual-pass
  equality, 21 annotated outputs, P0001-P0044 index continuity, gofmt, full diff
  review and `git diff --check` passed. Precommit fetch and `git ls-remote` still
  matched the parent. Logs are ignored `build/P0044-*.log`.

Same eighteen skips and prior shape/operator limits. Only direct scalar nonstatic
`this.field` string results under the whole-body read-only proof gain cleanup.
Explicit class parameters and async instance methods remain rejected by grammar;
receiver-name shadowing by semantics. Conditional member leaves, static/local/struct/
nested/base receivers, caller consumption, retained owned results, broader aliases/
containers/destructors/fields and exception/async cleanup stay separate. String-index
return typing, custom-type for headers and direct class null initializers remain
limited. Next verify publication/native CI, then qualify conditional member leaves
under the same write/call/alias barriers.

---

# Historical P0042 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0042 - conditional borrowed string-result scoped cleanup

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Clean approved checkout/branch/origin matched published P0041
  `b57c2b2406f6c4621f8b30cb4b902eadc70d207d`. Its
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43751573004)
  passed build, runner, quick and full-suite steps before work. Schedule already
  uses local execution and the approved cwd; no competing active writer found.
- Restricted fetch failed DNS and restricted baseline could not locate Zig's
  installation. Approved normal network/toolchain access succeeded without
  changing toolchains, caches or permissions.
- Baseline `zig build test`: **168 discovered, 150 passed, 18 skipped, zero failures/
  errors**, 49.80s; `test_results/test_results_20261115_130630_windows.json`.
- Before fix, from `codex/go`, `go test -count=1 -v -run
  '^TestCompiler_ConditionalBorrowedReturn$' .`: **both modes failed**, 2.545s
  (group 2.11s), with **62 live allocations instead of five** before shutdown.
- `zig build`: **passed**, exit 0. Initial focused check: **both modes passed**,
  3.132s (group 2.64s), with 75 releases and five original-reference results.
- Strengthened focused checks initially failed the concatenation control's exact
  C expectation (11.770s); it omitted the emitter's existing parentheses around
  `dream_concat`. Corrected the expectation without changing emission or runtime
  assertions. Final new/P0041/P0040/P0039 checks: **all passed**, 12.613s; new group
  **3.72s**, including **48 rebinding cases**. The 24 direct-return controls remain.
- `zig build test`: **169 discovered, 151 passed, 18 skipped, zero failures/errors**,
  75.83s; `test_results/test_results_20261115_131203_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.040s.
- Supported Windows Go quick protocol: **all 35 groups passed**, 80.416s; new group
  **4.73s**. Each mode checks **75 nonnull releases** (19 classes, 56 strings),
  **39 output lines**, **five selected owned results** with original references
  before shutdown and an empty registry afterward. Native UBSan/live release/
  refcount checks, Linux harness cross-linking and directly linked output pass.
  Exact C requires capture before reverse cleanup and preserves unsupported and
  active exception returns. All 48 conditional and 24 direct rebinding cases pass;
  previous unused controls now check qualified cleanup with unchanged runtime
  assertions. External compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-linking does not prove native P0042
  Linux runtime behavior; inspect CI after publication.
- 181 local Markdown paths, 35-group quick/CI selector equality, PowerShell UTF-8 BOM,
  39 annotated output lines, gofmt, full diff review and `git diff --check` passed.
  Precommit fetch and `git ls-remote` still matched the parent. Logs are ignored
  `build/P0042-*.log`.

Same eighteen skips and prior shape/operator limits. Every conditional value leaf
must be a literal, known-owned scalar local or unchanged borrowed scalar parameter;
unsupported/rebound leaves preserve the entire prior return. Caller backing retains
its original lifetime without a result copy/retain; selected owned results retain
their original lifetime until shutdown. General member/index/call/compound result
lifetime, caller consumption, aliases/containers/destructors/fields and async/active
exception unwinding remain separate. See
[P0042](passes/P0042-conditional-borrowed-return.md). Next verify publication/native
CI, then audit direct borrowed member-result lifetime and mutation/call barriers.

---

# Historical P0041 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0041 - cleanup on unchanged borrowed scalar string-parameter returns

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Clean approved checkout/branch/origin matched published P0040
  `df5ddb965d2df77a5a0fe9c84b1191e77171973d`. Its
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43744953713)
  passed build, runner, quick and full-suite steps before work.
- Restricted fetch failed DNS and restricted baseline could not locate Zig's
  installation. Approved normal network/toolchain access succeeded without changing
  configuration, caches or permissions.
- Baseline `zig build test`: **167 discovered, 149 passed, 18 skipped, zero failures/
  errors**, 46.03s; `test_results/test_results_20261115_120617_windows.json`.
- Before fix, `go test -count=1 -v -run '^TestCompiler_BorrowedParameterReturn$' .`
  from `codex/go`: **both modes failed** at the empty-before-shutdown registry
  assertion, 2.505s (group 2.02s).
- `zig build`: **passed**, exit 0. Initial focused check: **both modes passed**,
  2.923s (group 2.47s), with 58 checked releases and an empty registry.
- Final focused new/P0037/P0038 checks: **all three groups passed both modes**,
  8.451s; new group 3.33s including **24 rebound-parameter cases**. Exact C requires
  result capture before reverse cleanup; unused earlier borrowed controls now
  require P0041 emission with unchanged runtime assertions.
- `zig build test`: **168 discovered, 150 passed, 18 skipped, zero failures/errors**,
  44.16s; `test_results/test_results_20261115_121123_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.035s.
- Supported Windows Go quick protocol: **all 34 groups passed**, 70.423s; new
  group **2.76s**, both modes with final exact C, native UBSan, checked live release
  operands/refcounts, Linux harness cross-linking and directly linked exact output.
  Each mode checks **58 nonnull releases** (20 classes, 38 strings), **17 output
  lines**, and empty pre/post-shutdown registries. Twenty-four additional cases
  preserve fallback for twelve placements of rebinding. Compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-linking does not prove native P0041
  Linux runtime behavior; inspect CI after publication.
- 176 local Markdown paths, 34-group quick/CI selector equality, PowerShell UTF-8
  BOM, gofmt, complete diff review and `git diff --check` passed. Precommit fetch
  and remote SHA still matched the parent. Logs are ignored `build/P0041-*.log`.

Same eighteen skips and prior shape/operator limits. Only direct unchanged scalar
parameters gain cleanup; the whole-body scan conservatively rejects rebinding,
same-name declarations and unknown nodes. Caller storage keeps its original
lifetime without a copy/retain. Rebound/conditional/member/index/call results,
retained owned-result accumulation, aliases/containers/destructors/fields and
async/active exception unwinding stay separate. See
[P0041](passes/P0041-borrowed-parameter-return.md). Next verify publication/native
CI, then qualify conditional result trees with unchanged borrowed parameter leaves.

---

# Historical P0040 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0040 - conditional owned-local string-result preservation and cleanup

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Clean approved checkout/branch/origin matched published P0039
  `d51ee248c642f44c96ae8b340af7bd89afd9b3f2`. Its
  [native Linux/Windows CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43717895195)
  passed build, runner, quick and full-suite steps before work.
- Restricted fetch failed DNS and restricted baseline could not locate Zig's
  installed directory. Approved normal network/toolchain access succeeded without
  changing configuration, caches or permissions.
- Baseline `zig build test`: **166 discovered, 148 passed, 18 skipped, zero failures/
  errors**, 51.48s; `test_results/test_results_20261115_105815_windows.json`.
- Before fix, `go test -count=1 -v -run '^TestCompiler_ConditionalLocalReturn$' .`
  from `codex/go`: **both modes failed**, 2.777s (group 2.30s), with **57 live
  allocations instead of 12** before shutdown.
- `zig build`: **passed**, exit 0. Initial after-fix check passed live-count checks
  but found **61 releases versus 60 expected** (2.292s): the hand count omitted
  caller backing replacement. Corrected that count, then added candidate replacement
  and equal-content cases, independently totaling 64 releases and 14 live results.
- Focused new/P0039/P0037 groups: **all three passed both modes**, 8.498s; new
  group 2.79s. Final exact C assertions were subsequently checked by quick validation.
- `zig build test`: **167 discovered, 149 passed, 18 skipped, zero failures/errors**,
  49.51s; `test_results/test_results_20261115_110144_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.047s.
- Supported Windows Go quick protocol: **all 33 groups passed**, 65.331s; new
  group **2.23s**, both modes with final exact C checks, native UBSan, checked live
  release operands/reference counts, Linux harness cross-linking and linked output.
  Each requires **64 nonnull releases** (18 classes, 46 strings), **36 output lines**,
  exactly **14 selected allocations** with one reference before shutdown and an empty
  registry afterward. Earlier allocator/refcount/shutdown assertions remain intact;
  external compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-linking does not prove native P0040
  Linux runtime behavior; inspect CI after publication.
- 171 local Markdown paths resolved, 33-group quick/CI selector equality, PowerShell UTF-8 BOM,
  gofmt, complete diff review and `git diff --check` passed. Precommit fetch and
  remote SHA still matched the parent.

Same eighteen skips and prior shape/operator limits. Conditional trees require
literal or known-owned-local value leaves; unsupported leaves preserve the entire
prior return. Selected owned allocations keep their original lifetime until
shutdown; caller declarations still copy without consuming the original. General
result/borrowed-source ownership, async/active exception cleanup and aliases/
containers/destructors/fields remain separate. See
[P0040](passes/P0040-conditional-local-return.md). Next verify publication/native CI,
then audit direct borrowed string-parameter return cleanup and caller backing.

---

# Historical P0039 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0039 - cleanup before literal-only conditional string returns

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0038 publication matched parent `ea001f013a7fff6b78b30b065d7012c8ca4d9d2c`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43698784933)
  passed Linux/Windows build, runner, quick and full-suite steps before work.
- Restricted fetch failed DNS; restricted baseline could not locate Zig's installed
  directory. Approved normal network/toolchain access succeeded without configuration,
  cache or permission changes.
- Baseline `zig build test`: **165 discovered, 147 passed, 18 skipped, zero failures/
  errors**, 45.65s; `test_results/test_results_20261115_060439_windows.json`.
- Before fix, `TestCompiler_ConditionalLiteralReturn` **failed both modes** at
  pre-shutdown registry emptiness, 2.450s (group 2.02s).
- `zig build`: **passed**, exit 0. Initial focused test **passed both modes**,
  2.730s. New/P0038/P0037 exact-emission checks **all passed both modes**, 6.967s.
- First full suite: **166 discovered, 147 passed, 1 failed, 18 skipped, zero errors**,
  42.15s; `test_results/test_results_20261115_060804_windows.json`. The runner strips
  trailing whitespace, losing the fixture's final blank line. Moved the checked blank
  line before final backing output; all 34 lines and exact Go assertions remain.
- Final `zig build test`: **166 discovered, 148 passed, 18 skipped, zero failures/
  errors**, 42.01s; `test_results/test_results_20261115_060924_windows.json`.
- Python runner unit tests: **5 passed**, 0.048s.
- Supported Windows Go quick protocol: **all 32 groups passed**, 52.655s; new
  group **1.94s**, both modes including final output ordering and exact C checks.
  Each requires **55 nonnull releases** (18 classes, 37 strings), **34 output lines**,
  selected-only once-only effects, and an empty registry before/after shutdown.
  Native UBSan/live release/reference-count checks, Linux harness cross-linking and
  directly linked output pass. Earlier ownership/shutdown assertions remain intact;
  external compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-building/cross-linking is not native P0039 Linux
  runtime evidence; inspect CI after publication.
- **166 local Markdown paths resolved**, 32-group quick/CI selector equality,
  PowerShell BOM, gofmt, scope/diff review and `git diff --check` passed. Precommit
  fetch/remote SHA matched the parent; publication requires matching remote SHA.

Same eighteen skips and prior shape/operator limits. Literal-only conditional trees
need no result allocation, copy, retain or consumption. Any nonliteral leaf leaves
the entire return on its prior path; caller declarations still copy. Direct owned-
local results retain their P0037 lifetime until shutdown. General result ownership,
async/active exception exits and aliases/containers/destructors/fields remain separate.
See [P0039](passes/P0039-conditional-literal-return.md). Next verify publication/native
CI, then design selected owned-local preservation on conditional returns.

---

# Historical P0038 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0038 - cleanup before direct literal string returns

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0037 publication matched parent `9803ea8626d180e24b17a6a65d638737a5c95cd6`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43695861891)
  passed Linux/Windows build, runner, quick and full-suite steps before work.
- Restricted fetch failed DNS; restricted baseline could not locate Zig's installed
  directory. Approved normal network/toolchain access succeeded without changing
  toolchain, caches or permissions.
- Baseline `zig build test`: **164 discovered, 146 passed, 18 skipped, zero
  failures/errors**, 49.46s; `test_results_20261115_021139_windows.json`.
- Before fix, `TestCompiler_LiteralStringReturn` **failed both modes** at the
  empty-registry-before-shutdown assertion, 2.479s (group 2.00s).
- `zig build`: **passed**, exit 0. Initial focused new/P0037 groups **passed both
  modes**, 5.930s combined. A strengthened exact C assertion initially included
  debug directives between `if` and its block; correcting the match boundary kept
  both runtime branches checked. Final focused exact C run **passed both modes**,
  3.087s (group 2.61s), with native UBSan/live registry/refcounts/shutdown,
  Linux harness cross-linking and direct linked output.
- `zig build test`: **165 discovered, 147 passed, 18 skipped, zero failures/
  errors**, 52.12s; `test_results/test_results_20261115_021549_windows.json`.
- Python runner unit tests: **5 passed**, 0.035s.
- Supported Windows Go quick protocol: **all 31 groups passed**, 59.603s;
  new group **2.12s**, both modes including exact C checks. Each requires
  **51 nonnull releases** (18 classes, 33 strings), **19 output lines**, and an
  empty registry before and after shutdown. Earlier assertions remain intact.
  External compiler invocations use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-link success is not native P0038
  Linux execution evidence; inspect CI after publication.
- **161 local Markdown paths resolved**, 31-group quick/CI selector equality,
  PowerShell BOM, gofmt, scope/diff review and `git diff --check` checked before
  commit. Precommit fetch/remote SHA matched the parent; no divergence. Publication
  requires a matching remote SHA.

Same eighteen skips and prior shape/operator limits. Literal static results need no
allocation, retain or consumption; caller declarations still copy. Direct owned-
local results retain their P0037 lifetime until shutdown. Borrowed/compound results,
pointer/class results, aliases/containers/destructors/fields, async and active
exception exits remain separate. See [P0038](passes/P0038-literal-string-return.md).
Next verify publication/native CI, then qualify conditional string returns with
all-literal value branches and once-only condition evaluation.

---

## Historical P0037 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0037 - cleanup around direct owned-local string returns

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0036 publication matched parent `43772c74fe258d24d1389e6d8e50857dc0202297`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43694034403)
  passed Linux/Windows build, runner, quick and full-suite steps before work.
- Restricted fetch failed DNS; restricted baseline could not locate the installed
  Zig directory. Approved normal network/toolchain access succeeded without changing
  toolchain, caches or permissions.
- Baseline `zig build test`: **163 discovered, 145 passed, 18 skipped, zero
  failures/errors**, 51.23s; `test_results_20261115_013451_windows.json`.
- Before fix, `TestCompiler_LocalStringReturn` **failed both modes**, 3.033s
  (group 2.44s), with **44 live allocations versus 17 expected** before shutdown.
- Initial development build failed due to a misplaced return-case scope; source
  correction restored the build. Final `zig build`: **passed**, exit 0. Initial
  focused matrix **passed both modes**, 3.025s (group 2.54s), with native UBSan,
  live registry/refcounts/shutdown, Linux harness cross-linking and linked output.
- `zig build test`: **164 discovered, 146 passed, 18 skipped, zero failures/
  errors**, 50.76s; `test_results/test_results_20261115_013843_windows.json`.
- Python runner unit tests: **5 passed**, 0.033s.
- Supported Windows Go quick protocol: **all 30 groups passed**, 55.520s;
  new group **2.18s**, both modes including final exact C assertions. Each requires
  **45 nonnull releases** (20 classes, 25 strings), **21 output lines**, exactly
  **17 live returned allocations with one reference each** before shutdown, and
  an empty registry afterward. Earlier empty-before-shutdown assertions remain.
  External compiler invocations use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-link success is not native P0037
  Linux execution evidence; inspect CI after publication.
- **156 local Markdown paths resolved**, 30-group quick/CI selector equality,
  PowerShell BOM, gofmt, scope/diff review and `git diff --check` checked before
  commit. Precommit fetch/remote SHA matched the parent; no divergence. Publication
  requires a matching remote SHA.

Same eighteen skips and prior shape/operator limits. Returned owned-local storage
retains its existing lifetime until shutdown; caller declarations still copy it
without consuming the original. Other string result expressions, borrowed-source
lifetime, aliases/containers/destructors/fields, pointer/class results, async and
active exception exits remain separate. See [P0037](passes/P0037-local-string-return.md).
Next verify publication/native CI, then qualify direct literal string-return cleanup.

---

## Historical P0036 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0036 - scoped cleanup on primitive scalar return

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0035 publication matched parent `1dce40c55e4b9166fa73c28b9435c9b1d49997cd`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43689021933)
  passed Linux and Windows build, runner, quick and full-suite steps before work.
- Restricted fetch failed DNS; restricted baseline could not locate Zig's installed
  directory. Approved normal network/toolchain access succeeded without toolchain,
  cache or permission changes.
- Baseline `zig build test`: **162 discovered, 144 passed, 18 skipped, zero
  failures/errors**, 51.34s; `test_results_20261115_011055_windows.json`.
- Before fix, `TestCompiler_ScalarReturnCleanup` **failed both modes** at the empty-
  registry-before-shutdown assertion, 2.796s (group 2.31s). Earlier fixture probes
  hit existing name-conflict/string-index return typing rules; no rules were weakened.
- `zig build`: **passed**, exit 0. Initial focused regression: **both modes passed**,
  3.349s (group 2.86s). Each checks **47 nonnull releases** (21 classes, 26 strings),
  **23 exact output lines**, native UBSan/live registry/refcounts/shutdown,
  pre-shutdown emptiness, Linux harness cross-linking and direct linked output.
- `zig build test`: **163 discovered, 145 passed, 18 skipped, zero failures/
  errors**, 48.85s; `test_results/test_results_20261115_011545_windows.json`.
- Python runner unit tests: **5 passed**, 0.046s.
- Supported Windows Go quick protocol: **all 29 groups passed**, 55.924s; new
  group **2.58s**, both modes including exact evaluation/cleanup/name-collision
  sequences and string-result/active-exception emission controls. Compiler tests
  use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Cross-build/cross-link success is not native P0036
  Linux runtime evidence; inspect CI after publication.
- **150 local Markdown paths resolved**, 29-group quick/CI selector equality,
  PowerShell BOM, gofmt, scope/diff review and `git diff --check` passed.
  Precommit fetch and remote SHA matched the parent; no divergence.

Same eighteen skips and prior shape/operator limits. String/pointer/class result
transfer, aliases/containers/destructors/fields, async and active exception unwinding
remain separate. String-index return typing remains limited. See
[P0036](passes/P0036-scalar-return-cleanup.md). Next verify publication/native CI,
then design bounded string-result lifetime/cleanup before implementation.

---

## Historical P0035 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC

**Pass:** P0035 - scalar class locals on bare void return

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0034 publication matched parent `d85bfb4b48fd5d560b0ccacbdffbd80f3dcdde26`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43684568487)
  passed Linux and Windows jobs before implementation.
- Restricted fetch failed DNS; restricted baseline could not find Zig's installed
  directory. Approved normal network/toolchain access succeeded without changing
  toolchain, caches or permissions.
- Baseline `zig build test`: **161 discovered, 143 passed, 18 skipped, zero
  failures/errors**, 56.08s; `test_results_20261115_000721_windows.json`.
- Before fix, focused `TestCompiler_VoidReturnClasses`: **both modes failed**
  the empty-registry-before-shutdown assertion, 2.855s (group 2.30s).
  Earlier fixture probes rejected unsupported class for headers and null initializers.
- `zig build`: **passed**, exit 0. Initial focused test: **both modes passed**,
  3.466s (group 2.91s). Each checks **40 nonnull releases** (30 class instances,
  ten strings), **ten exact output lines**, native UBSan/live registry/refcounts/
  shutdown, empty pre-shutdown registry, Linux harness cross-linking and direct
  linked output. Final exact reverse-order C assertions passed in the quick run.
- `zig build test`: **162 discovered, 144 passed, 18 skipped, zero failures/
  errors**, 48.56s; `test_results/test_results_20261115_001002_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.038s.
- Supported Windows Go quick protocol: **all 28 groups passed**, 59.076s;
  class void-return group **2.67s**, both modes. Compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. No local Linux execution; cross-build/cross-link success
  is not native P0035 runtime evidence.
- **139 local Markdown paths resolved**, 28-group quick/CI selector equality,
  PowerShell BOM, gofmt, scope/
  diff review and `git diff --check` verified before commit. Precommit fetch and
  remote SHA still matched the parent; no divergence.

Same eighteen skips and previous shape/operator limits. Fresh independent scalar
class locals are qualified; class alias/container ownership, destructors/fields,
value-return transfer, async and exception unwinding remain separate. Unused active
exception-return paths have emission checks only. Direct class null initialization
and custom-type for headers remain unsupported. See
[P0035](passes/P0035-void-return-classes.md). Next verify publication/native CI,
then qualify bounded primitive scalar value-return cleanup with once-only evaluation.

---

## Historical P0034 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC (local reports November 14, America/Vancouver)

**Pass:** P0034 - owned scalar strings on bare void return

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0033 publication matched parent `376b74402d038c9d55aa2b790c1facdd785675a6`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43677590309)
  passed Linux and Windows jobs before implementation.
- Restricted fetch failed DNS and restricted baseline could not locate the Zig
  installation. Normal approved network/toolchain access succeeded without any
  toolchain/cache/permission configuration change.
- Baseline `zig build test`: **160 discovered, 142 passed, 18 skipped, zero
  failures/errors**, 54.54s; `test_results_20261114_230800_windows.json`.
- Before fix, focused `go test -count=1 -v -run
  '^TestCompiler_VoidReturnStrings$' .` from `codex/go`: **both modes failed**
  the empty-registry-before-shutdown assertion, 3.097s (group 2.58s).
- `zig build`: **passed**, exit 0. Initial focused regression: **both modes
  passed**, 3.554s (group 3.01s). Each requires **40 nonnull releases** (39
  strings, one normal class release), **13 exact output lines**, reverse-order
  cleanup, borrowed caller survival, pre-shutdown emptiness, native UBSan/live
  registry/refcounts/shutdown, Linux harness cross-linking and direct linked output.
- Final `zig build test` with synchronous-function gating: **161 discovered,
  143 passed, 18 skipped, zero failures/errors**, 49.14s;
  `test_results/test_results_20261114_231035_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.043s.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick`: **all 27 groups passed**, 53.977s;
  void-return group **2.38s**, both modes. Compiler invocations use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed, 15/15 steps**. Linux executables were not run locally;
  cross-building/cross-linking is not native P0034 Linux runtime evidence.
- Quick/CI selector equality, PowerShell BOM, gofmt, **134 local Markdown paths resolved**,
  complete scope/diff review and `git diff --check` checked before commit.
  Precommit fetch and remote SHA still matched the parent; no divergence.

Same eighteen skips and prior shape/operator limits. Value-return transfer,
class-local return cleanup, async and exception/finally unwinding remain
unqualified. Unused active exception-return paths have emission checks only;
normal exception completion followed by a return executes. Class aliases,
containers/destructors/fields and temporary/result ownership remain separate.
See [P0034](passes/P0034-void-return-strings.md). Next: verify publication/native
CI, then qualify fresh independent class locals on bare synchronous void return.

---

## Historical P0033 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC (local reports November 14, America/Vancouver)

**Pass:** P0033 - owned scalar string append

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0032 publication matched parent `4f9584773eac163ad3486811a4094ef353741bd3`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43674621260)
  passed both Linux and Windows jobs before implementation.
- Baseline `zig build test`: **157 discovered, 139 passed, 18 skipped, zero
  failures/errors**, 48.49s; `test_results_20261114_212342_windows.json`.
- Before fix, both append modes failed checked harness C compilation on invalid
  pointer `+=`, 0.975s. They could not reach runtime lifetime checks.
- Focused `TestCompiler_AppendedStrings`: **both modes and ten rejection cases
  passed**, 3.084s (group 2.65s) before final signature review; final quick group
  **passed**, 2.70s. Each mode checks **49 nonnull releases, 26 exact output lines**,
  helper/copy/jump emission, native UBSan/live registry/refcounts/shutdown,
  self/nested updates, null-as-empty policy, source/copy lifetime, once-only effects,
  borrowed/member/fresh operands, methods, loops, headers and numeric preservation.
  Ten positioned/artifact-free cases reject const append and non-string operands.
  Linux harness cross-linking and direct compiler-linked output also pass.
- Initial post-change full suite: **160 discovered, 142 passed, 18 skipped, zero
  failures/errors**, 51.07s; `test_results_20261114_213126_windows.json`.
- Final `zig build test` after matching the helper slot to generated `const char *`:
  **160 discovered, 142 passed, 18 skipped, zero failures/errors**, 47.29s;
  `test_results/test_results_20261114_213348_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.055s.
- Supported Windows Go quick protocol: **26 groups passed**, 50.863s initially;
  **all 26 passed again** after signature review, 50.744s. Compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed initially and after signature review**, final **15/15 steps**.
  Linux executables were not run locally; native P0033 CI awaits publication.
- **146 local Markdown paths resolved**; quick/CI selector equality, PowerShell BOM, gofmt,
  complete scope/diff review and `git diff --check` checked before commit.
  Nine pre-existing links in the changed operator guide were corrected to real pages.

Same eighteen skips. Parameter/field/index destination ownership, pointer/array
and conditional operands, other compound operators, owning containers, class
aliases/destructors/fields and return/exception/finally unwinding remain unqualified.
Fresh managed operands can remain registered until shutdown; temporary ownership
transfer and new allocation failure/size policies are not added. See
[P0033](passes/P0033-owned-string-append.md) for intermediate fixture failures and limits.
Next: verify publication/native CI, then T011 owned scalar cleanup on bare void return.

---

## Historical P0032 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC (local reports November 14, America/Vancouver)

**Pass:** P0032 - scalar string assignment-initializer ownership

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0031 publication matched parent `f028fc63f48cbc93723b9a11c3438e7619900189`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43666265892)
  passed both Linux and Windows jobs before implementation.
- Baseline `zig build test`: **156 discovered, 138 passed, 18 skipped, zero
  failures/errors**, 59.43s; `test_results_20261114_205040_windows.json`.
- Both new modes failed checked live-registry cleanup before the fix. Final
  focused `TestCompiler_AssignmentInitializers`: **both modes passed**, 3.798s;
  group 3.22s. Each checks **17 assignment-copy sites, 30 nonnull releases and
  23 output lines**, native UBSan/registry/refcounts/shutdown, exact generated C,
  once-only call/index effects, Linux harness cross-linking and direct linked output.
- Final `zig build test`: **157 discovered, 139 passed, 18 skipped, zero failures/
  errors**, 47.27s; `test_results/test_results_20261114_205330_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.040s.
- Supported Windows Go quick protocol: **25 groups passed**, 47.174s;
  assignment-initializer group 2.26s. Compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed**. Linux executables were not run locally; native P0032 CI awaits push.
- Local links, quick/CI selector equality, PowerShell BOM, gofmt, scope/diff review
  and `git diff --check` checked before commit.

Same eighteen skips and shape/operator limits. Assignment destination ownership
and temporary ownership transfer remain unchanged; fresh managed operands can
remain registered until shutdown. Compound assignment, owning containers,
class aliases/destructors/fields and return/exception/finally unwinding remain
unqualified. See [P0032](passes/P0032-assignment-initializer-ownership.md).
Next: verify publication/native CI, then T011 owned scalar string `+=`.

---

## Historical P0031 checkpoint - DreamCompiler

**Date:** November 15, 2026 UTC (local reports November 14, America/Vancouver)

**Pass:** P0031 - class-local cleanup on break/continue

**Platform/toolchain:** Windows; Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0030 remote SHA matched parent `d11cc7b280fe1da60122790d1634756a7aac03af`;
  [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43665107774)
  passed Linux and Windows jobs during this run.
- Baseline `zig build test`: **155 discovered, 137 passed, 18 skipped, zero
  failures/errors**, 62.50s; `test_results_20261114_185801_windows.json`.
- Before the fix, both class modes failed the **empty registry before shutdown**
  assertion. Final focused class and existing string jump groups passed, 19.529s;
  class group 3.58s. Each class mode checks **33 nonnull releases** (27 class,
  six strings), **13 output lines**, exact C sequences, UBSan/live registry/refcounts,
  Linux harness cross-linking, pre-shutdown reclamation and direct linked output.
- Final `zig build test`: **156 discovered, 138 passed, 18 skipped, zero failures/
  errors**, 66.91s; `test_results/test_results_20261114_190311_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.061s.
- Supported Windows Go quick protocol: **24 groups passed**, 51.358s; class
  group 2.48s. External compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed**. Linux executables were not run locally; P0031 native CI awaits push.
- Local links, quick/CI selector equality, PowerShell BOM, scope/diff review and
  `git diff --check` checked before commit.

Same 18 skips and shape/operator limits. Class alias/container ownership,
destructors/field destruction, return transfer and exception/finally exits remain
unqualified. See [P0031](passes/P0031-loop-exit-classes.md). Next: verify publication/
native CI, then T011 scalar string assignment-expression initializers.

---

## Historical P0030 checkpoint - DreamCompiler

**Date:** November 14, 2026 (America/Vancouver)

**Pass:** P0030 - conditional scalar string initializer ownership

**Branch/platform:** `codex/compiler-stabilization`, approved local checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Parent P0029 publication matched `f1d61a75fcfe23c3cdb013809f0f55ffed705aff`;
  [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43661838320) passed
  native Linux and Windows jobs before implementation.
- Baseline: **154 discovered, 136 passed, 18 skipped, zero failures/errors**,
  51.37s. Before the fix both conditional modes failed checked live-registry cleanup.
- Final focused matrix: **both modes passed**, 3.533s, with **19 conditional-copy
  sites, 22 checked nonnull releases and 24 output lines** each. Generated C,
  selected-branch effects, independent lifetime, replacement/jump/header cleanup,
  Linux harness cross-linking, UBSan/refcounts/shutdown and direct output passed.
- `zig build test`: **155 discovered, 137 passed, 18 skipped, zero failures/errors**,
  52.30s; `test_results/test_results_20261114_184830_windows.json`.
- Python runner regressions: **5 passed**, 0.058s.
- Supported Windows Go quick protocol: **all 23 groups passed**, 47.492s,
  including conditional group 2.49s. Compiler tests use `-count=1`.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux --summary all`:
  **passed**; Linux runtime awaits native CI after publication.
- Changed-doc links, selector consistency, PowerShell BOM, scope/diff review and
  `git diff --check` checked before commit.

Same 18 skips. Typed null-valued branches are covered; literal null/string branch
typing remains rejected. Fresh selected managed results can remain registered
until shutdown; return transfer and class/exception early exits remain separate.
See [P0030](passes/P0030-conditional-string-ownership.md). Next: verify native CI,
then T011 class-instance cleanup on break/continue. Pruning/site tasks are complete.

---

## Historical P0029 checkpoint - November 15, 2026 UTC

**Date:** November 15, 2026 UTC

**Pass:** P0029 - deployed documentation release verification

**Scope/platform:** documentation/evidence only, Windows; public Pages HTTPS reads

- P0028 integration publication verified: fetched branch and `git ls-remote`
  matched `9edc4b9ba0eb636e091ba9a3df9d4e661646d2e5`.
- [PR #231](https://github.com/Ddemon26/DreamCompiler/pull/231) was already merged
  outside this run; merge `6b34823f641bdb4585d7f415b6a08acd0074a791`.
  Pages reports **built, legacy, `main:/docs`**. Its
  [deployment](https://github.com/Ddemon26/DreamCompiler/actions/runs/43660436390)
  build/report/deploy jobs **passed**.
- Native Linux/Windows [P0028 CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43658070457)
  and [merged-main CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43660437950)
  jobs **passed**, including build, runner, quick and Dream suite steps.
- `node --check docs/site.js`: **passed**.
- `node --test docs/site.test.mjs`: **8 passed, 0 failed/skipped**, 118.474 ms.
- Live HTTPS verification at **01:06:30 UTC**: **27 HTTP 200 responses** matched
  exact P0028 Git blob bytes: homepage, stylesheet, four JavaScript modules and
  **all 21 sidebar Markdown documents**. Module/CSS MIME and quick-start query/
  deep-link shell assertions **passed**. Merge `docs/` tree matched P0028.
- No browser/app was available to automation. **Live browser rendering and
  interactions were not rerun**. P0028's dated local browser evidence remains
  separate; HTTP success alone does not qualify deployed interactions.
- No compiler/runtime/test/build inputs changed. Local full compiler, Go,
  runner and cross-build **not rerun**. Reused **P0027 / November 14, 2026 UTC**:
  **136 Dream passes, 18 skips, no failures**, **22 quick groups**, **5 runner tests**.
  No skipped fixtures or legacy tutorial/API claims were requalified.
- **93 local Markdown links resolved** across six revised/new documents;
  **408 protected tracked compiler/test/plugin/build/CI inputs unchanged**.
  Change scope, referenced local paths, full diff and `git diff --check` passed.

P0028's release gate is resolved. P0029 changes only documentation/evidence on
the approved integration branch; no merge or Pages-setting change was performed.
See [P0029](passes/P0029-docs-release-verification.md) for evidence and handoff.

---

## Historical P0028 checkpoint - November 14, 2026

**Date:** November 14, 2026 (America/Vancouver)

**Pass:** P0028 - square-edged homepage and documentation reader

**Scope/platform:** static documentation website, Windows; compiler inputs unchanged

- `node --check docs/site.js`: **passed**.
- `node --test docs/site.test.mjs`: **8 passed, 0 failed/skipped**.
- Actual browser rendering of **all 21 sidebar documents passed**. Homepage example
  selection by click/keyboard, search including no results, internal navigation,
  browser back, heading/deep-link reload, clipboard success, saved light theme and
  restored dark theme, archives and 404/retry recovery passed.
- Mobile **320px** homepage/table article and tablet **768px** homepage had no
  page horizontal overflow. Mobile menu and table containment passed. Desktop
  **1280px** homepage and article visually checked; viewport reset afterward.
- Temporary Markdown QA: script/event-handler/unsafe-link removal, no injected
  DOM attribute, distinct duplicate heading IDs and table wrapping passed. The
  temporary fixture was removed before commit.
- Browser initially exposed Windows Python serving `.mjs` as text/plain; runtime
  modules now use `.js`. Subsequent module loading and interactions passed.
- `zig version`: **0.17.1**. The two homepage examples were extracted into ignored
  `build/P0028-example-{0,1}.dr`, compiled through **`zig build run -- ...`** and
  executed sequentially: exact **`Hello, Dream!`** and **`8`**, exit zero. Initial
  direct compiler invocations failed launching default GCC; the documented Zig
  entry point sets `CC=zig cc` and passed.
- **408 protected hashes unchanged**: compiler/runtime, fixtures, runner/Go tooling,
  plugins, build graph and CI. **48 new/revised guide links resolved** before pass
  metadata; final handoff/index links and diff checks precede commit.
- Reused compiler evidence, **P0027 / November 14, 2026 UTC**, not rerun here:
  **136 Dream passes, 18 skips, no failures**, **22 quick groups**, **5 runner tests**.
  Both exact-parent native Linux/Windows [CI jobs](https://github.com/Ddemon26/DreamCompiler/actions/runs/43654089255)
  passed before edits. No new cross-build or native Linux runtime claim.
- Pages metadata read: **built**, **legacy source `main:/docs`**. No live deployment
  performed. Integration publication requires verified push; live release requires
  explicit owner instruction before a `main` merge or Pages-setting change.

No compiler behavior or skipped cases were requalified. Legacy tutorial/API accuracy,
browser forward and disabled-script/storage/clipboard environments were not separately
tested. See [P0028](passes/P0028-docs-website.md) for scope and handoff.

---

## Historical P0027 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0027 - unsupported Go build entry-point cleanup

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0026 [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43652638299):
  native Linux/Windows jobs **passed** before edits began.
- **474 protected hashes unchanged**, including compiler, fixtures, docs/Pages,
  plugins, unique Go test/legacy sources and supported build/runner/CI inputs.
- Both launchers and CI preserve the same **22-group selector** and `-count=1`.
- Controlled launcher probes: **seven passed**, including default/help, build/test
  exit propagation, directories, retired action and missing prerequisite behavior.
  PowerShell parsing/BOM and GNU Make help/default/explicit dry-runs passed;
  retired Make target rejection passed. Native Linux Make was not executed here.
- `zig build test`: **154 discovered, 136 passed, 18 skipped, zero failures/errors**,
  48.74s; `test_results/test_results_20261114_163145_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.029s.
- Pruned Windows Go quick launcher: **all twenty-two groups passed**, 36.863s.
- Removed-entry searches, **95 local Markdown links**, paths and diff checked before commit. No C/build
  input changed; no cross-build was required or rerun. Native P0027 CI awaits
  publication. Prior P0026 native evidence is dated above.

Compiler checks ran sequentially with approved SDK/cache access and no content or
permission changes. Same 18 skips and prior language/ownership limits remain.
Legacy unique cgo sources/checksums and the active Pages assets remain; no coverage
is claimed for them. See [P0027](passes/P0027-go-tooling-cleanup.md).
Ignored evidence: `build/P0027-*`.

---

## Historical P0026 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0026 - obsolete tooling and operational documentation cleanup

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0025 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43649932934):
  Linux/Windows jobs and suites **passed** for the exact parent SHA.
- Before/after cleanup: **367 protected source/build/fixture/plugin/runner hashes
  unchanged**; `python codex/test_cli.py list` returns the same **154 entries and
  categories**. CLI `--help` passed. No tests or exclusions were removed.
- `zig build test`: **154 discovered, 136 passed, 18 skipped, zero failures/errors**,
  51.72s; `test_results/test_results_20261114_161430_windows.json`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.044s.
- Windows Go quick protocol: **all twenty-two groups passed**, 41.955s;
  external compiler tests use `-count=1`.
- Revised operational docs: **101 local links resolved** before pass metadata,
  **184** across all revised/new Markdown in the final check;
  added handoff links, literal paths, inbound fragments, retired-entry references,
  the installer ignore rule and diff were also checked.
- No C/build inputs changed: no new cross-build was required or claimed. Native
  P0026 CI awaits publication. Prior P0025 native evidence is dated above.

Compiler checks ran sequentially with approved SDK/cache access and no SDK/cache
changes. Same 18 skips and existing language/ownership limits remain. Retired
scripts had no active consumers; the supported runner is unchanged. See
[P0026](passes/P0026-repository-cleanup.md) for the deletion inventory and retained
legacy/experimental boundaries. Ignored evidence: `build/P0026-*`.

---

## Historical P0025 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0025 - first production compiler dogfooding (Dream source normalizer)

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0024 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43647310315):
  Linux/Windows checks and suites **passed** for the exact parent SHA.
- Baseline `zig build test`: **154 discovered, 136 passed, 18 skipped, zero
  failures/errors**, 47.17s; `test_results/test_results_20261114_153454_windows.json`.
- Pre-rebuild `TestCompiler_Dogfood`: **failed as expected**, 0.536s; old compiler
  did not support the library-emission request.
- `zig build`: **passed**, including C-only host bootstrap, emitted Dream helper
  and production compiler link without the C seed.
- Initial harness assumed idempotence incorrectly; the unchanged seed also maps
  CRCRLF to CRLF, then LF. Repeated-call seed equivalence replaced that assumption;
  independent expected bytes, complete-buffer and boundary assertions remain.
- Focused `go test -count=1 -v -run '^TestCompiler_Dogfood$' .`: **passed**, 2.747s,
  including 97,912 native cases and Linux cross-link. Expanded final forward-call,
  rejection/output-preservation and production-newline checks passed in quick.
- Final `zig build test`: **154 discovered, 136 passed, 18 skipped, zero
  failures/errors**, 46.69s; `test_results/test_results_20261114_154100_windows.json`.
- Windows Go quick protocol: **all twenty-two groups passed**, 45.446s; new group
  1.62s. External compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.058s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**, with a
  Windows host bootstrap and Linux production compiler. Linux binaries were not
  executed locally; native P0025 runtime awaits CI.

Same 18 skips/exclusions. This qualifies one production helper and function-only
library emission, not a self-hosted lexer/parser/emitter, general C FFI, new ownership
contracts or whole-compiler stage-two/stage-three equality. Prior T011/shape/operator
limits remain. Compiler checks ran sequentially with approved SDK/cache access and
no SDK/cache changes. See [P0025](passes/P0025-compiler-dogfooding.md).
Ignored logs: `build/P0025-*.log`.

---

## Historical P0024 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0024 - owned scalar string cleanup on break/continue

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0023 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43630813439):
  Linux/Windows checks and full suites **passed** for the exact parent SHA.
- Baseline `zig build test`: **153 discovered, 135 passed, 18 skipped, zero
  failures/errors**, 43.62s; `test_results/test_results_20261114_150829_windows.json`.
- Before implementation, `TestCompiler_LoopExitStrings` **failed both modes** at
  the exact release total before shutdown, 2.676s. Linux harness cross-links passed
  before native execution; skipped body cleanup deferred storage until shutdown.
- `zig build`: **passed** after target-aware cleanup; initial new group **passed
  both modes**, 3.144s.
- Final focused ownership matrix: **all twenty modes passed**, 24.888s; new group
  body 2.37s. Exact generated-C cleanup sequences, Linux harness cross-links,
  checked native lifetime and exact direct-linked output passed. The new fixture
  requires thirty-seven nonnull releases and sixteen output lines per mode;
  prior allocator/refcount/shutdown assertions and eighteen modes are unchanged.
- Final `zig build test`: **154 discovered, 136 passed, 18 skipped, zero
  failures/errors**, 42.93s; `test_results/test_results_20261114_151212_windows.json`.
- Windows Go quick protocol: **all twenty-one groups passed**, 35.530s;
  external compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.043s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0024 runtime awaits CI.

Compiler checks ran sequentially with approved SDK/cache access after restricted
SDK discovery failed, without content/permission changes. Same 18 unannotated
skips/exclusions. Jump cleanup releases qualified owned strings in exited scopes,
leaving outer locals and for headers live through continue/update. Class-instance
early exits, unsupported initializers, compound assignment, parameter/field/index
destinations, owning containers, return ownership and return/exception/finally
unwinding remain unqualified. See [P0024](passes/P0024-loop-exit-strings.md).
Ignored evidence: `build/P0024-*.log`.

---

## Historical P0023 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0023 - borrowed string array/pointer block cleanup

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0022 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43598710643):
  Linux/Windows checks and full suite **passed** for the exact parent SHA.
- Baseline `zig build test`: **151 discovered, 133 passed, 18 skipped, zero
  failures/errors**, 34.07s; `test_results/test_results_20261114_120336_windows.json`.
- Before implementation, `TestCompiler_StringContainers` **failed all four
  array/pointer ordinary/module-entry modes** at the live-allocation release
  assertion, 3.717s. Linux harness cross-links passed before native execution.
- `zig build`: **passed** after normal block cleanup began checking existing
  string binding indirection metadata. Owned scalar/class releases remain intact.
- Focused ownership matrix: **all eighteen modes passed**, 18.221s; new group body
  3.93s. Generated-C positive/negative checks, Linux cross-links, checked native
  lifetime and exact direct-linked output passed. New array/pointer fixtures
  require eight/seven nonnull releases and thirteen/eleven output lines per mode;
  prior allocator/refcount/shutdown assertions are unchanged.
- Final `zig build test`: **153 discovered, 135 passed, 18 skipped, zero
  failures/errors**, 35.23s; `test_results/test_results_20261114_120718_windows.json`.
- Windows Go quick protocol: **all twenty groups passed**, 32.398s;
  external compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.032s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0023 runtime awaits CI.

Compiler tests ran sequentially with approved SDK/cache access after restricted
SDK discovery failed, without content/permission changes. Same 18 unannotated
skips/exclusions. String arrays and explicit pointers borrow their elements/targets;
backing must outlive alias use. Owning containers, automatic element destruction,
other scalar initializers, compound assignment, parameter/field/index destination
ownership, return transfer and early-exit cleanup remain unqualified. See
[P0023](passes/P0023-borrowed-string-containers.md). Ignored evidence:
`build/P0023-*.log`.

---

## Historical P0022 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0022 - owned scalar string replacement copies and old-value release

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0021 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43569739018):
  Linux/Windows checks and full suite **passed** for the exact parent SHA.
- Baseline `zig build test`: **150 discovered, 132 passed, 18 skipped, zero
  failures/errors**, 37.38s; `test_results/test_results_20261114_060342_windows.json`.
- Before implementation, focused replacement tests **failed both modes** on invalid
  live-allocation cleanup, 2.438s. Linux harness cross-links passed first.
- `zig build`: **passed** after replacement repair. Initial fixture adjustments
  replaced unsupported direct null initialization with a typed borrowed-null value
  and moved array backing outside local cleanup, whose separate scalar-style
  release remains a known next task. The old call fixture now requires fifteen
  releases, including reclamation of its replaced top-level backing.
- Final focused ownership check: **all fourteen modes passed**, 14.707s;
  assignment body 2.00s. Generated copy/release ordering, null defaults, assignment
  results, Linux cross-links, checked native lifetime and exact linked output
  passed. Existing allocator/refcount/shutdown assertions remain.
- Final `zig build test`: **151 discovered, 133 passed, 18 skipped, zero
  failures/errors**, 33.90s; `test_results/test_results_20261114_060854_windows.json`.
- Windows Go quick protocol: **all nineteen groups passed**, 28.582s;
  external compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.038s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0022 runtime awaits CI.

Compiler checks ran sequentially with approved SDK/cache access after restricted
SDK lookup failed, without content/permission changes. Same 18 unannotated skips
and exclusions. Replacement copies readable input before releasing the current
owned scalar value; temporary managed results can remain registered until shutdown.
Other initializers, compound assignment, parameter/field/index destinations,
array/pointer-local cleanup, return transfer, return/exception and skipped body-local
cleanup remain unqualified. See [P0022](passes/P0022-assigned-string-ownership.md).
Ignored evidence: `build/P0022-*.log`.

---

## Historical P0021 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0021 - scalar string call-initializer copies

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0020 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43539278761):
  Linux/Windows stability checks and full suite **passed**.
- Baseline `zig build test`: **149 discovered, 131 passed, 18 skipped, zero
  failures/errors**, 34.69s; `test_results/test_results_20261114_000133_windows.json`.
- Before implementation, focused call tests **failed both modes** on invalid
  live-allocation cleanup, 2.511s. Linux harness cross-links passed first.
- `zig build`: **passed** after adding call copying. The empty-result fixture was
  corrected to check output rather than pointer equality against a literal;
  no existing assertion or compiler equality behavior was changed.
- Final focused ownership check: **all twelve modes passed**, 12.745s; call body
  1.97s. Generated copies/releases, Linux cross-links, checked native lifetime and
  exact direct-linked output passed, retaining all previous ownership checks.
- Final `zig build test`: **150 discovered, 132 passed, 18 skipped, zero
  failures/errors**, 33.46s; `test_results/test_results_20261114_000525_windows.json`.
- Windows Go quick protocol: **all eighteen groups passed**, 27.077s.
  Existing groups/assertions remain; external compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.046s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0021 runtime awaits CI.

Compiler checks ran sequentially with approved SDK/cache access after restricted
SDK lookup failed, without content/permission changes. Same 18 unannotated skips
and exclusions. Calls copy readable results without ownership transfer; original
managed results can remain registered until shutdown. Return/exception and skipped
body-local cleanup, reassignment, fields and array/pointer-local cleanup remain
unqualified. See [P0021](passes/P0021-call-string-ownership.md). Ignored evidence:
`build/P0021-*.log`.

---

## Historical P0020 checkpoint - November 14, 2026

**Date:** November 14, 2026 UTC

**Pass:** P0020 - for-header string declaration scope and cleanup

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0019 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43526977205):
  Linux/Windows jobs **passed**, including stability checks and full suite.
- Unchanged `zig build test`: **148 discovered, 130 passed, 18 skipped, zero
  failures/errors**, 40.26s; `test_results/test_results_20261113_180507_windows.json`.
- Before implementation, focused for-header tests **failed both modes** on leaked
  binding redefinition, 0.535s. After semantic scope repair and a successful build,
  both failed Linux harness C compilation on nine out-of-scope cleanup operands,
  1.245s. Runtime lifetime checks could not run before emission repair.
- `zig build`: **passed** after code generation repair.
- Final focused ownership/diagnostic check: **all ten ownership modes and driver
  diagnostics passed**, 12.118s; for-header body 2.15s. Generated-C copy/cleanup,
  Linux cross-links, native checked lifetime, exact direct-linked output and four
  positioned/artifact-free scope rejections passed.
- Final `zig build test`: **149 discovered, 131 passed, 18 skipped, zero
  failures/errors**, 33.93s; `test_results/test_results_20261113_180919_windows.json`.
- Windows Go quick protocol: **all seventeen groups passed**, 25.622s; for-header
  body 2.06s. Existing groups/assertions remain; compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.043s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0020 runtime awaits CI.

Compiler checks ran sequentially with approved SDK/cache access after restricted
SDK lookup failed, without content/permission changes. Same 18 unannotated skips
and exclusions. Return/exception exits can bypass header cleanup; owned body locals
skipped by break/continue, call/other initializers, reassignment, return/field
ownership and array/pointer-local cleanup remain unqualified. See
[P0020](passes/P0020-for-header-string-ownership.md). Ignored evidence: `build/P0020-*.log`.

---

## Historical P0019 checkpoint - November 13, 2026

**Date:** November 13, 2026 UTC

**Pass:** P0019 - scalar member string declaration ownership

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0018 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43515951800):
  Linux and Windows jobs **passed**, including stability checks and full suite.
- Unchanged `zig build test`: **147 discovered, 129 passed, 18 skipped, zero
  failures/errors**, 39.15s; `test_results/test_results_20261113_161704_windows.json`.
- Pre-change `go test -count=1 -v -run '^TestCompiler_MemberStrings$' .`:
  **both modes failed** the live-allocation cleanup assertion, 3.405s (body 2.84s).
  Linux harness cross-links passed before native execution failed.
- `zig build`: **passed** after implementation.
- `go test -count=1 -v -run
  '^TestCompiler_(MemberStrings|IdentifierStrings|LiteralStrings|IndexedStrings)$' .`:
  **all eight modes passed**, 11.646s; generated-C, Linux cross-link, native checked
  lifetime and exact output through the harness and direct linker.
- Final `zig build test`: **148 discovered, 130 passed, 18 skipped, zero
  failures/errors**, 36.98s; `test_results/test_results_20261113_162034_windows.json`.
- Windows Go quick protocol: **all sixteen groups passed**, 29.766s; member
  body 3.08s. Existing groups/assertions remain selected; external tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.043s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0019 runtime awaits CI.

Compiler checks ran sequentially with approved SDK/cache access after restricted
SDK lookup failed, without content/permission changes. Same 18 unannotated skips
and exclusions. Call/for-header initializers, reassignment, return/field ownership,
array/pointer-local and early-exit cleanup remain unqualified. See
[P0019](passes/P0019-member-string-ownership.md). Ignored evidence: `build/P0019-*.log`.

---

## Historical P0018 checkpoint - November 13, 2026

**Date:** November 13, 2026 UTC

**Pass:** P0018 - scalar identifier string declaration ownership

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0017 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43489193804):
  Linux and Windows jobs **passed**, including full suite and stability checks.
- Unchanged `zig build test`: **146 discovered, 128 passed, 18 skipped, zero
  failures/errors**, 41.44s; `test_results/test_results_20261113_145511_windows.json`.
- Pre-change `go test -count=1 -v -run '^TestCompiler_IdentifierStrings$' .`:
  **both modes failed** the live-allocation cleanup assertion, 2.703s (body 2.25s).
  Linux harness cross-links passed before native execution failed.
- `zig build`: **passed** after implementation.
- `go test -count=1 -v -run
  '^TestCompiler_(IdentifierStrings|LiteralStrings|IndexedStrings)$' .`:
  **all six modes passed**, 9.195s; generated-C, Linux cross-link, native checked
  allocation lifetime and exact output through the harness and direct linker.
- Final `zig build test`: **147 discovered, 129 passed, 18 skipped, zero
  failures/errors**, 47.33s; `test_results/test_results_20261113_145812_windows.json`.
- Windows Go quick protocol: **all fifteen groups passed**, 23.940s; identifier
  body 2.41s. Existing checks remain selected; external tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.047s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0018 runtime awaits CI.

Compiler checks ran sequentially with approved SDK/cache access after restricted
SDK lookup failed, without content/permission changes. Same 18 unannotated skips
and exclusions. Call/member/for-header initializers, reassignment, return/field
ownership and early-exit cleanup remain unqualified. See
[P0018](passes/P0018-identifier-string-ownership.md). Ignored evidence:
`build/P0018-*.log`.

---

## Historical P0017 checkpoint - November 13, 2026

**Date:** November 13, 2026 UTC

**Pass:** P0017 - literal string declaration ownership

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0016 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43431180404):
  Linux and Windows jobs **passed**, including full suite and stability checks.
- Unchanged `zig build test`: **145 discovered, 127 passed, 18 skipped, zero
  failures/errors**, 33.24s; `test_results/test_results_20261113_120005_windows.json`.
- Pre-change `go test -count=1 -v -run '^TestCompiler_LiteralStrings$' .`:
  **both modes failed** the checked live-allocation assertion, 2.367s.
  An unrelated direct-null fixture declaration was removed before reproduction.
- `zig build`: **passed**. First focused post-change run caught omitted existing
  parentheses in a new C-emission assertion; corrected that assertion.
- `go test -count=1 -v -run '^TestCompiler_(LiteralStrings|IndexedStrings)$' .`:
  **four modes passed**, 5.214s; emitted C, Linux cross-links, checked lifetime,
  exact output from both harness and direct compiler linking.
- Final `zig build test`: **146 discovered, 128 passed, 18 skipped, zero failures/
  errors**, 36.68s; `test_results/test_results_20261113_120323_windows.json`.
- Windows Go quick protocol: **all fourteen groups passed**, 18.349s; literal
  group 2.05s, indexed group 1.91s, including final single-reference assertion.
  Existing groups/assertions remain selected; external tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.056s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0017 runtime awaits CI.

Compiler checks ran sequentially with approved SDK/cache access after restricted
SDK lookup failed, without content/permission changes. Same 18 unannotated skips
and exclusions; identifier/call/for-header/alias/reassignment/return/early-exit/field
ownership remain unqualified. See [P0017](passes/P0017-literal-string-ownership.md).
Ignored evidence: `build/P0017-*.log`.

---

## Historical P0016 checkpoint - November 13, 2026

**Date:** November 13, 2026 UTC

**Pass:** P0016 - preserve indexed primitive console formats

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- P0015 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43389722344):
  Windows and Linux jobs **passed**, including stability checks and full suite.
- Unchanged `zig build test`: **144 discovered, 126 passed, 18 skipped, zero
  failures/errors**, 31.41s; `test_results/test_results_20261113_060253_windows.json`.
- Focused pre-change backend reproduction: **both modes failed ten format checks**,
  0.466s. Prior unsupported shadowing in the new fixture was corrected separately.
- After implementation, `go test -count=1 -v -run '^TestCompiler_IndexedConsole$' .`
  from `codex/go`: **both modes passed**, 1.218s; generated-C and 41 output lines.
- Final `zig build test`: **145 discovered, 127 passed, 18 skipped, zero failures/
  errors**, 29.57s; `test_results/test_results_20261113_060617_windows.json`.
- Windows Go quick protocol: **all thirteen groups passed**, 15.509s; indexed
  console group 0.63s, final 18 generated format checks and exact output per mode.
  All previous groups/assertions remain selected; external tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.041s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not run locally; native P0016 runtime awaits CI.

Compiler checks ran sequentially. Normal approved SDK/cache access used after
restricted Zig lookup failed; no SDK/cache content or permission changes. Same
18 unannotated skips/exclusions remain. Backend formatting does not qualify
semantic shapes, bounds, null safety, general operators or broader ownership.
See [P0016](passes/P0016-indexed-console.md). Ignored logs: `build/P0016-*.log`.

---

## Historical P0015 checkpoint - November 13, 2026

**Date:** November 13, 2026 UTC

**Pass:** P0015 - restore Linux indexed-string harness builds

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Prior P0014 [CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43326685373):
  Linux failed on undeclared `strdup` in both harness builds; Windows cancelled.
- Linux C11 object compilation and both newly added harness cross-links reproduced
  the same four errors before adding `_GNU_SOURCE` to match `build.zig`.
- Focused `go test -count=1 -v -run '^TestCompiler_IndexedStrings$' .`: **both modes
  passed** Linux cross-link, native checked lifetime and exact direct-linked output,
  2.846s (body 2.39s).
- Final isolated `zig build test`: **144 discovered, 126 passed, 18 skipped, zero
  failures/errors**, 34.21s; `test_results/test_results_20261113_005631_windows.json`.
- Windows Go quick protocol: **all twelve groups passed**, 17.419s; indexed-string
  group 2.19s. All previous assertions/groups remain; external tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.045s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux compiler/harness binaries were not run locally; native P0015 CI awaits push.

Initial baseline reported 126 passes/18 skips/no failures, 38.93s, but briefly
shared generated output with the focused reproduction; final isolated validation
above supersedes it. See [P0015](passes/P0015-linux-string-harness.md) for exact
commands, setup errors and limits. Approved SDK/cache access used without content
or permission changes. Same 18 unannotated skips and exclusions; no language or
ownership behavior changes. Ignored evidence: `build/P0015-*.log`.

---

## Historical P0014 checkpoint - November 12, 2026

**Date:** November 12, 2026 UTC

**Pass:** P0014 - indexed scalar string ownership

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Unchanged `zig build test`: **143 discovered, 125 passed, 18 skipped, zero
  failures/errors**, 35.84s; `test_results/test_results_20261112_160128_windows.json`.
- Uninstrumented pre-change execution happened to pass; the checked allocator
  reproduced invalid literal cleanup deterministically in ordinary/module-entry
  modes, 1.663s. See the pass record for fixture setup failures and corrections.
- `zig build`: **passed** after implementation.
- Final `go test -count=1 -v -run '^TestCompiler_IndexedStrings$' .`: **two modes
  passed** generated-C, checked allocation lifetime and direct linked exact output,
  2.317s (body 1.82s). Null, nested blocks, literal/dynamic backing, top-level copies
  and once-only indexing included. Helper lifetime survives backing deallocation.
- First full suite: 144 discovered, 125 passed, 18 skipped, **one output failure**,
  zero errors, 32.50s. Fixed new fixture metadata line ordering to the established
  Go oracle; no implementation or runtime assertion changes. Report:
  `test_results/test_results_20261112_160632_windows.json`.
- Final `zig build test`: **144 discovered, 126 passed, 18 skipped, zero failures/
  errors**, 33.45s; `test_results/test_results_20261112_160736_windows.json`.
- Windows Go quick protocol: **all twelve groups passed**, 15.706s; indexed string
  group 1.52s. All existing groups remain selected; external compiler tests use
  `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.040s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; native P0014 runtime awaits CI.
- Full diff review and `git diff --check`, 57 local Markdown link occurrences,
  metadata/Go oracle agreement, Go formatting, quick/CI selection and PowerShell
  UTF-8 BOM checks: **passed**.

Restricted Zig SDK lookup failed; normal approved SDK/cache access passed without
content or permission changes. Restricted fetch failed DNS; approved fetch matched
HEAD. Prior P0013 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43265683253)
passed on Windows and Linux. The same 18 unannotated skips and exclusions remain.
Only indexed scalar string declarations gain copied ownership; other ownership,
shape/lifetime, early-exit and scalar string indexing paths remain unqualified.
See [P0014](passes/P0014-indexed-string-ownership.md), [STATE.md](STATE.md) and the
[ownership contract](../docs/development/string-ownership.md).
Ignored evidence: `build/P0014-*.log`.

---

## Historical P0013 checkpoint - November 12, 2026

**Date:** November 12, 2026 UTC

**Pass:** P0013 - primitive pointer parameter signature emission

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

- Unchanged `zig build test`: **142 discovered, 124 passed, 18 skipped, zero
  failures/errors**, 38.12s; `test_results/test_results_20261112_095735_windows.json`.
- Pre-change `go test -count=1 -v -run '^TestCompiler_PointerParameters$' .`:
  **failed as intended**, 0.483s. All ten pointer signature expectations failed
  in each of ordinary/module-entry emission; no host compilation was attempted.
- `zig build`: **passed** after the three parameter-emission paths were repaired.
- Final focused pointer matrix: **two modes passed**, ten C signature checks per
  mode plus exact runtime output, 1.232s (body 0.80s).
- Final `zig build test`: **143 discovered, 125 passed, 18 skipped, zero failures/
  errors**, 35.34s; `test_results/test_results_20261112_100109_windows.json`.
- Windows Go quick protocol: **all eleven groups passed**, 13.567s; pointer
  group 0.74s. Existing scalar argument/constructor diagnostics, parser recovery,
  modules, driver, loop and literal-emission checks remain selected. External
  compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.037s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; inspect native P0013 CI after push.
- Full diff review, `git diff --check`, all 42 local Markdown link occurrences,
  new parameter anchor, source/fixture paths, Go formatting, quick/CI selection
  and PowerShell UTF-8 BOM checks **passed**.

Initial focused attempts exposed direct indexed float/char console formatting
(`0`/`90` instead of `2.500000`/`Z`) and borrowed indexed string local cleanup
(panic in `dr_release` on misaligned `DrRef`, both modes). Final fixture reads
numeric elements through typed locals and prints the string element directly,
retaining all exact output assertions and all five primitive pointer types.
Module free-function signature expectations now use the actual lowered prefix.
These fixture changes bound the signature objective; they do not fix or qualify
those separate defects. T009/T010 preserve their triggers and acceptance criteria.

Restricted baseline could not locate Zig's installed SDK; approved SDK/cache
access passed all required checks without content/permission/cache changes.
Restricted fetch failed DNS; approved fetch succeeded and matched HEAD. Prior
P0012 [native CI](https://github.com/Ddemon26/DreamCompiler/actions/runs/43208505371)
passed. The same 18 unannotated skips and existing exclusions remain unchanged.
Pointer shape, lifetime, bounds, return and async paths remain unqualified.
See [P0013](passes/P0013-pointer-parameter-emission.md) and [STATE.md](STATE.md).
Ignored evidence: `build/P0013-*.log`.

---

## Historical P0012 checkpoint - November 12, 2026

**Date:** November 12, 2026 UTC

**Pass:** P0012 - parser parameter recovery and statement progress

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

## Current measured state

- Unchanged `zig build test`: **141 discovered, 123 passed, 18 skipped, zero
  failures/errors**, 43.58s. Report: `test_results/test_results_20261112_041227_windows.json`.
- Pre-change focused original-trigger regression: **two ten-second timeouts**,
  ordinary and module-entry paths, as expected. Go total 21.348s (body 20.88s).
- `zig build`: **passed** after implementation.
- Final `go test -count=1 -v -run '^TestCompiler_ParserRecovery$' .` from `codex/go`:
  **75 bounded rejections passed**, 1.907s. Covers ordinary/module-entry/dependency
  parsing, useful positions, following declarations and no generated artifacts.
- Final `zig build test`: **142 discovered, 124 passed, 18 skipped, zero failures/
  errors**, 38.82s. New custom-parameter rejection passed. Report:
  `test_results/test_results_20261112_041748_windows.json`.
- Windows Go quick protocol from `codex/go`: **all ten groups passed**, 12.752s.
  Includes 75 parser rejections (0.99s), 80 constructor rejections/two programs,
  82 method rejections/two programs, 38 diagnostics, arena growth, warnings,
  four loop settings, 25 module cases and literal emission/failure checks.
  Compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.044s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not run locally; inspect P0012 native CI after publication.
- Full diff review, `git diff --check`, all 36 local Markdown link occurrences,
  Go formatting, source/regression paths, quick/CI selections and PowerShell BOM
  checks **passed**.

Initial focused failures were test position expectations: the enclosing brace was
on line 4, then EOF name positions differed because the entry driver appends a
newline and the dependency loader does not. The fixtures now explicitly place the
brace on line 3 and EOF on line 4, retaining strict positions and all cases. No
assertion/exclusion was weakened. Restricted baseline could not locate Zig's SDK;
compiler checks used approved SDK/cache access without changing SDK/cache contents
or permissions. Restricted fetch failed DNS; approved fetch succeeded. P0011
[CI run 43022236461](https://github.com/Ddemon26/DreamCompiler/actions/runs/43022236461)
passed native Windows/Linux jobs. No intermittent SDK/cache errors recurred in
this pass's approved baseline or final checks.

The same 18 unannotated skips and existing module/graphics/concurrency exclusions
remain. Custom-type/array parameters and pointer emission/shape compatibility remain
unsupported/unqualified. Recovery does not qualify every malformed construct or
unbounded nesting. See [P0012](passes/P0012-parser-parameter-recovery.md) and
[STATE.md](STATE.md). Publication requires a matching remote SHA. Ignored evidence:
`build/P0012-*.log` includes all attempts and required checks.

---

## Historical P0011 checkpoint - November 11, 2026

**Date:** November 11, 2026 UTC

**Pass:** P0011 - primitive scalar constructor arguments and arity

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.17, Go 1.27.4

## Current measured state

- Unchanged baseline `zig build test`: **139 discovered, 121 passed, 18 skipped,
  zero failures/errors**, 47.96s; `test_results/test_results_20261111_052841_windows.json`.
- Pre-change constructor float-to-int rejection failed as intended: compiler
  returned 0 and generated C rather than diagnosing the mismatch.
- `zig build`: passed after implementation.
- Focused `go test -count=1 -v -run '^TestCompiler_ConstructorArguments$' .`:
  **80 rejection cases and two exact-output programs passed**, 2.830s (body 2.41s).
- First final `zig build test`: **141 discovered, 122 passed, 18 skipped, zero
  assertion failures, one compile error**, 44.34s. Unchanged `semantics/basic.dr`
  hit a Zig cache FileNotFound opening SDK
  `lib/libc/mingw/lib64/api-ms-win-crt-private-l1-1-0.def`. That path was absent
  when checked. Focused `python codex/test_cli.py run --pattern
  '**/semantics/basic.dr'` then passed **1/1**, 0.80s. Report:
  `test_results/test_results_20261111_053344_windows.json`.
- Full retry: **141 discovered, 122 passed, 18 skipped, zero assertion failures,
  one compile error**, 44.21s. Unchanged `inheritance_basic.dr` hit libzigc
  `file_open Unexpected` on SDK `lib/std/math/big.zig`; that path exists.
  Report: `test_results/test_results_20261111_053501_windows.json`.
- Windows Go quick from `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass
  -File ./build_and_test.ps1 quick`: **all nine groups passed**, 12.690s. Includes
  80 constructor rejections/two exact-output programs (1.85s), 82 method rejections/
  two programs, 38 diagnostic cases, arena growth, warnings, four loop settings,
  25 modules, and literal emission/failure checks. Compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **five passed**, 0.038s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; inspect native P0011 CI after publication.
- Final unchanged `zig build test` after quick/cross-build: **141 discovered,
  123 passed, 18 skipped, zero failures/errors**, 43.93s. Both new Dream entries
  passed. Report: `test_results/test_results_20261111_053712_windows.json`.
- Full diff review, local links, new constructor anchor, source paths, Go formatting,
  quick/CI selection, PowerShell BOM and `git diff --check` passed. Twelve pre-existing
  broken type-system links are unchanged from the parent.

The earlier full attempts did not pass; the changing SDK/cache failures did not
recur in the final run, and their cause remains unproven. No SDK/cache content or
permissions, assertions, exclusions, implementation or fixtures changed between
full attempts and the final pass. Restricted execution could not locate Zig's SDK;
compiler checks used approved installed-toolchain/cache access. Restricted fetch
failed DNS; approved fetch passed. P0010 Linux/Windows CI run 42816446088 passed.

The initial new focused fixtures exposed unsupported custom-type parameter syntax
that stalls parsing, and module/function/import name collisions. The nested test
now uses the supported primitive expression `new Child(1.5).value`; diagnostic and
once-only assertions remain intact. Positive names were corrected, with no weakened
assertions or exclusions. T007 records parser recovery as the next task.

The same 18 unannotated skips and existing module/graphics/concurrency exclusions
remain. Pointer/array shapes, custom-type compatibility, primitive pointer parameter
emission, field initializers and implicit inherited construction remain unqualified/
unsupported. See [P0011](passes/P0011-constructor-arguments.md) and [STATE.md](STATE.md).
Publication requires the pass commit and matching remote SHA. Ignored evidence:
`build/P0011-*.log`, including baseline, pre-change, focused attempts, full-suite
attempts, quick, Python and cross-build.

---

## Historical P0010 recovery checkpoint - November 10, 2026

**Date:** November 10, 2026 UTC

**Pass:** P0010 - primitive scalar method arguments; validation recovered

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.15, Go 1.27.0

## Current measured state

- `zig build test`: **139 discovered, 121 passed, 18 skipped, zero failures/errors**,
  47.48s. Report: `test_results/test_results_20261110_052829_windows.json`.
  Both new annotated method-argument entries passed.
- From `codex/go`, `powershell -NoProfile -ExecutionPolicy Bypass -File
  ./build_and_test.ps1 quick`: **all eight groups passed**, 10.964s. The protocol
  rebuilds the compiler and uses `-count=1`. It includes **82 method argument
  rejections and two exact-output programs** (2.19s focused group), 38 diagnostic
  cases, arena growth, nonfatal warnings, four loop optimization settings,
  25 module cases, and literal emission/failure checks.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.052s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; inspect native CI after publication.
- Full diff review and `git diff --check` passed. All **29 local link occurrences**
  resolve; 12 legacy broken links in the type-system guide are unchanged from HEAD.
  The method anchor, regression paths, quick/CI selection, PowerShell BOM, and Go
  formatting were verified. Publication requires a matching remote SHA.

This recovers the existing P0010 pass; no new feature or pass ID was started.
Restricted fetch failed DNS; approved fetch passed and the remote still matched
P0009. Restricted `zig build test` could not locate the installed SDK; compiler
checks used approved SDK/cache access. Earlier changing SDK/cache file-open errors
did not recur. Their cause remains unproven. No SDK/cache content or permissions,
tests, assertions, exclusions, or implementation changed during recovery.
Ignored evidence: `build/P0010-recovery-{full-suite,full-suite-approved,go-quick,
python,linux-cross-build}.log`.

The same 18 unannotated entries remain skipped/unverified; supporting module fixtures
and graphics/concurrency exclusions are unchanged. Pointer/array/custom method
argument shapes, implicit constructor checks, and pointer parameter C emission remain
unqualified. See [P0010](passes/P0010-method-arguments.md) and [STATE.md](STATE.md)
for historical failures, scope, and next steps. P0009 CI run 42481471439 remains
successful; P0010 native CI must be inspected after publication.

---

## Historical P0010 implementation checkpoint - November 9, 2026

**Date:** November 9, 2026 UTC

**Pass:** P0010 - primitive scalar method arguments; **validation/delivery blocked**

**Branch/platform:** `codex/compiler-stabilization`, primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.15, Go 1.27.0

## Current measured state

- Unchanged `zig build test`: **137 discovered, 119 passed, 18 skipped, zero
  failures/errors**, 47.31s.
- Pre-change focused Go float-to-int rejection failed: compiler returned 0 and
  created C instead of issuing a Dream argument diagnostic.
- `zig build`: **passed** after implementation.
- Focused `go test -count=1 -v -run '^TestCompiler_MethodArguments$' .`: **80
  rejections and two exact-output programs passed**, 2.925s. Final quick adds a
  nested-invalid-argument case in each mode for **82 rejections**.
- First final `zig build test`: **139 discovered, 120 passed, 18 skipped, zero
  assertion failures, one compile error**, 44.64s. Unchanged `test_debug_simple.dr`
  failed Zig mingw cache `file_open Unexpected` on SDK `misc/__winitenv.c`.
- Referenced SDK file exists. Focused `python codex/test_cli.py run --pattern
  '**/test_debug_simple.dr'`: **1 passed**, no skips/failures/errors, 0.81s.
- Full-suite retry: **139 discovered, 119 passed, 18 skipped, zero assertion
  failures, two compile errors**, 50.37s. Unchanged `string_array.dr` and
  `global_release.dr` hit the same mingw error on SDK `libsrc/power-uuid.c` and
  `gdtoa/g_xfmt.c`; both files exist. **Neither full run passed.** Latest report:
  `test_results/test_results_20261109_053831_windows.json`.
- Windows Go quick protocol: **failed**, 11.233s. Default loop compilation hit
  Zig `libzigc` cache `file_open Unexpected` on SDK `std/zig/string_literal.zig`.
  The `-O1`/`-O2`/`-O3` loop cases passed. Seven other groups passed: 38 diagnostics,
  arena growth, warnings, 25 module cases, literal emission/failures, and method
  arguments (**82 rejections and two exact-output programs**). All external
  compiler tests use `-count=1`.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.045s.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally; no P0010 commit/native CI exists.

Both new annotated entries passed in both complete runs. The initial new positive
fixture failed because existing `int*` method parameters emit C `int`, so null was
rejected by the host compiler. That deferred pointer assumption was removed from
the scalar fixture; a separate negative case with a pointer parameter and mismatched
second scalar requires exactly one scalar diagnostic. Pointer/array emission and
shape compatibility are not qualified by this pass. No existing test was removed,
excluded, or weakened.

Restricted baseline could not locate Zig's installation; compiler checks used
approved toolchain/cache access. SDK/cache contents and permissions were unchanged.
The changing file-open failures resemble earlier checkpoints but their cause is
unproven. Required full/quick validation must pass before P0010 commit/publication.
Preserve the uncommitted work; recover this pass instead of allocating another ID.
Ignored evidence: `build/P0010-{baseline,baseline-approved,rejection-before,build,
focused-go,focused-go-fixed,full-suite,focused-debug,full-suite-retry,python,
go-quick,linux-cross-build}.log`.

P0009 [CI run 42481471439](https://github.com/Ddemon26/DreamCompiler/actions/runs/42481471439)
passed on Linux and Windows before this pass. The same 18 entry skips, supporting
modules, and graphics/concurrency exclusions remain. See
[P0010](passes/P0010-method-arguments.md) for recovery and scope limits.

---

## Historical P0009 test checkpoint

**Date:** November 8, 2026 UTC

**Pass:** P0009 - checked literal arithmetic reaches emitted C/object code

**Branch/platform:** `codex/compiler-stabilization`, attached primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.15, Go 1.27.0

## Current measured state

- Unchanged baseline `zig build test`: **136 discovered, 118 passed, 18 skipped,
  zero failures/errors**, 42.56s.
- Final `zig build test`: **137 discovered, 119 passed, 18 skipped, zero failures/
  errors**, 39.12s. New annotated literal regression checks 49, 65, 2147483646, 0.
  Report: `test_results/test_results_20261108_053647_windows.json`.
- Focused `python codex/test_cli.py run --pattern '**/literal_arithmetic.dr'`:
  **1 passed**, zero skips/failures/errors, 0.79s.
- Focused Go `go test -count=1 -v -run 'TestCompiler_Literal(Emission|Failures)$' .`
  from `codex/go`: **passed**, 3.508s after the object header fix.
- Windows Go quick protocol from `codex/go`, `powershell -NoProfile -ExecutionPolicy
  Bypass -File ./build_and_test.ps1 quick`: **all seven groups passed**, 9.343s,
  including 38 diagnostic cases, arena growth, warnings, four loop settings,
  25 module cases, literal emission, and literal internal failures.
- `python -m unittest discover -s codex/python -p test_test_manager.py`:
  **5 passed**, 0.046s.
- `zig build` and `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`:
  **passed**. Linux executables were not run locally; P0009 native behavior awaits CI.

The emission matrix inspects generated C before host compilation and then compares
exact output at default/`-O1`/`-O2`/`-O3`. It covers nested/zero/boundary arithmetic,
free functions, methods, imported functions/source mapping, side effects, unsupported
whole-tree fallback, accepted/rejected operation/depth bounds, and object success/
nonzero host failure. Undefined overflow/division-by-zero examples are inspected
only. The UBSan C harness checks controlled SCCP/arena allocation failures, a
transformed-root mismatch, bounded nonconvergence, metadata, and atomic replacement.
Fault controls exist only in test code, with no production bypass paths.

Initial focused checks passed C/runtime settings and the allocation harness but
failed object compilation on missing `../libs/console.h` from temporary C. The common
emitter's header paths and object status propagation were fixed; final focused and
quick checks passed. No test exclusions or assertions were weakened.
Restricted baseline could not access Zig's installation directory; approved installed
toolchain/cache access passed. No SDK/cache repair or deletion was performed.

Ignored logs: `build/P0009-{baseline,baseline-approved,build,focused-go,
focused-go-fixed,focused-dream,full-suite,python,go-quick,linux-cross-build}.log`.

P0008 CI run [42373515160](https://github.com/Ddemon26/DreamCompiler/actions/runs/42373515160)
succeeded on Linux and Windows before this pass. P0009's local Linux cross-build
is separate evidence. The same 18 unannotated entries remain skipped/unverified;
supporting modules and graphics/concurrency exclusions are unchanged. General IR
emission/SSA and loop transformations remain unqualified. See
[P0009](passes/P0009-literal-emission.md) for limits and the delivery handoff.

---

## Historical P0007 test checkpoint

**Date:** November 6, 2026 UTC (local reports also use November 6)

**Pass:** P0007 - optimized loop compilation stability and one checked skipped entry

**Branch/platform:** `codex/compiler-stabilization`, attached primary checkout, Windows

**Toolchain:** Zig 0.17.1, re2c 3.0, Python 3.13.15, Go 1.27.0

## Current measured state

- Unchanged baseline `zig build test`: **136 discovered, 117 passed, 19 skipped,
  zero failures/errors** (49.32s). The loop fixture was skipped for missing metadata.
- Final `zig build test`: **136 discovered, 118 passed, 18 skipped, zero failures/
  errors** (42.32s). The same loop source now checks results 112 and 8 at `-O2`.
  Report: `test_results/test_results_20261106_053355_windows.json`.
- Focused `python codex/test_cli.py run --pattern '**/test_loop_opt.dr'`: **1 passed**,
  zero skips/failures/errors (0.85s).
- Focused Go `go test -count=1 -v -run '^TestCompiler_LoopsAtOptimizationLevels$' .`
  from `codex/go`: **default, -O1, -O2, -O3 all passed**, printing exactly 112 and 8
  (7.60s test body, 8.141s Go result).
- Windows Go quick protocol from `codex/go`, `powershell -NoProfile -ExecutionPolicy
  Bypass -File ./build_and_test.ps1 quick`: **all five groups passed**, including
  38 diagnostic cases, arena growth, nonfatal warnings, four loop optimization settings,
  and 25 module cases (`-count=1`, 7.065s).
- `python -m unittest discover -s codex/python -p test_test_manager.py`: **5 passed**
  (0.045s).
- `zig build` and `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **passed**.
  Linux binaries were not executed locally. P0007 native Linux behavior awaits CI.
- Diff review, local handoff links, quick/CI selection, PowerShell BOM preservation,
  and `git diff --check` checked before commit.

The new Go matrix initially failed at `-O1`/`-O2`/`-O3` with heap corruption exit
`0xc0000374`; default succeeded. SCCP negative table indices and LICM shared instruction
ownership were repaired. Intermediate `-O2` runs stalled because LICM/loop analysis
reported changes without transformations; only this run's identified processes were
stopped. An intermediate rebuild hit AccessDenied while its executable was still
running; it passed after that process stopped. The final checks above all passed.
No test exclusions or assertions were weakened. Full details and the remaining 18
unannotated entries are in [P0007](passes/P0007-loop-optimization-stability.md).

Restricted execution could not locate Zig's installation; compiler checks used approved
installed-toolchain/cache access. No SDK/cache repair or deletion was performed. Logs:
`build/P0007-{baseline,build,focused-go,focused-go-sccp,focused-go-fixed,focused-dream,
full-suite,go-quick,python,linux-cross-build}.log`. Intermediate failures are diagnostic
evidence, not successful validation. Optimized IR still does not feed C emission, so
these results do not prove optimizer transformations or performance gains.

Supporting modules remain fixtures; four graphics and four concurrency examples remain
outside the suite. Recursive legacy Go/cgo tests remain unsupported. P0006 CI run
42135769585 succeeded on Linux and Windows before this pass began. P0006 recovery
results were 117 passes, 19 skips, zero failures/errors (46.57s), all four then-current
Go quick groups, five runner tests, and a Linux cross-build; those historical recovery
results are recorded in [P0006](passes/P0006-member-access-diagnostics.md).

## Historical P0006 implementation checks - November 5, 2026

- Unchanged baseline `zig build test`: **133 discovered, 114 passed, 19 skipped,
  0 failed, 0 errors** (41.39s).
- First post-change `zig build test`: **136 discovered, 115 passed, 19 skipped,
  0 assertion failures, 2 compile errors** (37.85s). Unchanged `method.dr` and
  `multi_decl.dr` hit Zig libubsan/cache `file_open Unexpected` errors referencing
  SDK files `lib/std/os/linux/powerpc.zig` and `lib/std/array_hash_map.zig`.
- Full-suite retry: **136 discovered, 116 passed, 19 skipped, 0 assertion failures,
  1 compile error** (37.06s). Unchanged `bool_array.dr` hit a libubsan/cache file-open
  error referencing `lib/std/Build/Step/CheckFile.zig`. Report:
  `test_results/test_results_20261105_053133_windows.json`. **Neither attempt passed.**
- From `codex/go`, `go test -count=1 -v -run
  'TestCompiler_(DiagnosticExitStatus|Modules)$' .`: **38 diagnostic and 25 module
  cases passed**, including useful source locations and no artifacts for rejections.
- Windows Go quick protocol from `codex/go`,
  `powershell -NoProfile -ExecutionPolicy Bypass -File ./build_and_test.ps1 quick`:
  first run failed in unchanged module case `entry_class` with a mingw-w64 crt2.o
  cache file-open error referencing `lib/include/avx512vlbf16intrin.h`.
  **Retry passed all four groups** (38 diagnostics, arena growth, nonfatal warnings,
  25 modules; compiler tests use `-count=1`).
- `python codex/test_cli.py run --pattern '**/*member*.dr'`: **6 discovered, 6 passed,
  0 skipped, 0 failed, 0 errors** (1.51s).
- `python -m unittest discover -s codex/python -p test_test_manager.py`: **5 passed**.
- `zig build -Dtarget=x86_64-linux-gnu --prefix build/linux`: **succeeded**.
  Linux executables were not run locally. P0005 CI run 41833228164 succeeded;
  P0006 has not been published or checked by CI.
- Diff review, local handoff link checks, and `git diff --check` passed.

Compiler checks used approved installed-toolchain access after the initial restricted
`zig build test` could not locate Zig's installation directory. Restricted fetch first
failed DNS resolution; approved fetch succeeded. The first three referenced SDK files
were present when checked. The changing file-open errors resemble P0005's earlier
errors; their root cause remains unproven. No SDK/cache repair, deletion, or override
was performed. No tests were excluded or assertions weakened.

Ignored logs: `build/P0006-baseline.log`, `build/P0006-focused-go.log`,
`build/P0006-full-suite.log`, `build/P0006-full-suite-retry.log`,
`build/P0006-go-quick.log`, `build/P0006-go-quick-retry.log`,
`build/P0006-focused-dream.log`, and `build/P0006-linux-cross-build.log`.

The same 19 unannotated entries remain skipped; supporting modules remain fixtures.
Four graphics and four concurrency fixtures remain outside the regular suite.
Legacy recursive cgo tests remain unsupported; use the Go quick protocol.
Method argument type/shape checking and class field declaration initializer analysis
remain incomplete. See [P0006](passes/P0006-member-access-diagnostics.md) and
[STATE.md](STATE.md) for the recovered validation and publication handoff.

## Historical Windows report - July 20, 2025

**Date:** July 20, 2025  
**Platform:** Windows  
**Test Runner:** Python test_cli.py  
**Total Tests Discovered:** 107  

## Test Summary

### Overall Results
- **Total Tests Run:** ~89 (excluding graphics timeout)
- **Pass Rate:** ~95% for completed tests
- **Test Categories:** 7 main categories
- **Notable Issues:** Graphics tests timeout after 30 seconds

### Test Categories Status

#### ✅ BASICS (All Passing)
- **Arithmetic:** 8/8 tests passing
  - arithmetic.dr, compound_assign.dr, division.dr, modulo.dr, multiplication.dr, negative_numbers.dr, subtraction.dr, unary_plus.dr
- **Bitwise:** 4/4 tests passing
  - bitnot.dr, bitwise_and_or.dr, shift.dr, xor.dr
- **Expressions:** 5/5 tests passing
  - grouping_precedence.dr, mixed_precedence.dr, parentheses.dr, power_assoc.dr, ternary.dr
- **I/O:** 3/3 tests passing
  - console.dr, readline.dr, write.dr
- **Memory:** 2/2 tests passing
  - global_release.dr, refcount.dr
- **Strings:** 4/4 tests passing
  - string_concat.dr, string_escape.dr, string_output.dr, string_var.dr
- **Types:** 3/3 tests passing
  - bool.dr, char.dr, float.dr
- **Variables:** 3/3 tests passing
  - multi_decl.dr, var_infer.dr, variables.dr

#### ✅ CONTROL FLOW (All Passing)
- **Comparisons:** 3/3 tests passing
  - comparison.dr, equality.dr, inequality.dr
- **Conditionals:** 4/4 tests passing
  - else_if.dr, if.dr, if_block.dr, if_else.dr
- **Exceptions:** 3/3 tests passing
  - finally.dr, nested.dr, try_catch.dr
- **Increment:** 2/2 tests passing
  - increment.dr, increment_expression.dr
- **Logical:** 2/2 tests passing
  - logical.dr, logical_not.dr
- **Loops:** 6/6 tests passing
  - break.dr, break_continue.dr, do_while.dr, for.dr, while.dr, while_block.dr
- **Switches:** 1/1 tests passing
  - switch.dr

#### ✅ FUNCTIONS (All Passing)
- **Definitions:** 3/3 tests passing
  - functions.dr, typed_return.dr, user_main.dr
- **Exceptions:** 1/1 tests passing
  - propagate.dr
- **Parameters:** 1/1 tests passing
  - function_params.dr

#### ✅ ADVANCED (High Pass Rate)
- **Concurrency:** 1/4 tests passing (async.dr passes, others have issues)
- **Data Structures:** 6/7 tests passing
  - array.dr, bool_array.dr, char_array.dr, float_array.dr, new_struct.dr, struct.dr (all pass)
  - string_array.dr has issues
- **OOP:** 12/12 tests passing
  - class.dr, constructor_call.dr, inheritance_assignment_compatibility.dr, inheritance_base_access.dr, inheritance_basic.dr, inheritance_multilevel.dr, method.dr, new_object.dr, object.dr, program_main.dr, static_member.dr, type.dr
- **SSA:** 1/1 tests passing
  - constant_prop.dr

#### ✅ DEBUG (Most Passing)
- **Line Directives:** 1/1 tests passing
- **Debug Tests:** 1/3 tests clearly passing
  - test_debug.dr passes
  - test_debug_complex.dr, test_debug_simple.dr have unclear status

#### ⚠️ GRAPHICS (Timeout Issues)
- **All 4 tests timeout after 30 seconds**
- Tests: vulkan_helpers.dr, vulkan_init.dr, vulkan_init_simple.dr, vulkan_pipeline.dr
- Issue: Compilation appears to hang during graphics test processing

#### ❓ ADDITIONAL CATEGORIES
- **Hottests:** 5 tests (status unclear)
- **Multifile:** 3 tests (status unclear)  
- **Optimization:** 1 test (status unclear)
- **Semantics:** 3 tests (status unclear)

## Detailed Test Execution Info

### Performance Metrics
- **Average compile time:** ~0.38-0.40 seconds per test
- **Average runtime:** ~0.01 seconds per test
- **Total test duration:** Varies by category (4.8s for OOP category of 12 tests)

### Known Issues
1. **Graphics Tests Timeout:** All vulkan-related tests timeout after 30 seconds during compilation
2. **Concurrency Issues:** 3/4 async-related tests show problems
3. **String Array Issues:** string_array.dr not passing reliably
4. **Some Debug Tests:** Mixed results in debug category

### Platform-Specific Notes
- **Windows Platform:** Tests generally perform well
- **Test Infrastructure:** Python-based runner working correctly
- **Compiler Build:** Zig build system functional
- **Runtime Integration:** Memory management and I/O systems working

## Test Environment Details
- **Compiler:** DreamCompiler (C frontend)
- **Build System:** Zig 0.15.0-dev.936+fc2c1883b
- **Python Version:** 3.13.5
- **PowerShell:** 5.1.26100.4652
- **Test Results Location:** `test_results/` directory with JSON files

## Recommendations for Post-Pull Comparison
1. Compare pass rates for each category
2. Monitor graphics test timeout behavior
3. Check if concurrency issues persist
4. Verify OOP functionality remains stable (currently 100% pass rate)
5. Track any new failures in basics/control_flow (currently 100% pass rate)

---
*Generated on July 20, 2025 at 23:40 by automated test analysis*
