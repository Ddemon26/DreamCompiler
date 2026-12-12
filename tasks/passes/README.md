# Pass checkpoints

| ID | Date | Result | Commit identity |
| --- | --- | --- | --- |
| [P0001](P0001-baseline.md) | 2026-11-03 | Reproducible compiler baseline | `bec119b` (legacy, no trailer) |
| [P0002](P0002-zig-inheritance.md) | 2026-11-03 | Zig 0.17.1 and declaration-based inheritance | `e52280a` (legacy, no trailer) |
| [P0003](P0003-multi-file.md) | 2026-11-03 | Function modules, dependency and export checks | `6fe29c4`, `Pass-ID: P0003` |
| [P0004](P0004-daily-agent-workflow.md) | 2026-11-03 | Daily-agent contract, handoff, prompt, and delivery gate | `Pass-ID: P0004` |
| [P0005](P0005-primitive-return-checks.md) | 2026-11-04 | Primitive return checks, recovered checkout, local-only workflow | `Pass-ID: P0005` |
| [P0006](P0006-member-access-diagnostics.md) | 2026-11-06 | Member receiver/access diagnostics; recovered passing validation | `Pass-ID: P0006` |
| [P0007](P0007-loop-optimization-stability.md) | 2026-11-06 | Optimized loop compilation no longer crashes/stalls; skipped fixture now checked | `Pass-ID: P0007` |
| [P0008](P0008-optimization-emission-design.md) | 2026-11-07 | Source-audited literal-arithmetic IR-to-AST design; implementation remains open | `Pass-ID: P0008` |
| [P0009](P0009-literal-emission.md) | 2026-11-08 | Checked literal SCCP results reach C/object emission; fallback and internal failures verified | `Pass-ID: P0009` |
| [P0010](P0010-method-arguments.md) | 2026-11-10 | Primitive scalar method checks; recovered passing full/quick validation | `Pass-ID: P0010` |
| [P0011](P0011-constructor-arguments.md) | 2026-11-11 | Exact primitive constructor types/arity and artifact-free rejection; final full/quick validation passed | `Pass-ID: P0011` |
| [P0012](P0012-parser-parameter-recovery.md) | 2026-11-12 | Malformed parameter parsing terminates; 75 bounded ordinary/module/dependency rejections and full/quick checks passed | `Pass-ID: P0012` |
| [P0013](P0013-pointer-parameter-emission.md) | 2026-11-12 | Primitive pointer parameter signatures preserved; generated-C and exact runtime checks, full/quick checks passed | `Pass-ID: P0013` |
| [P0014](P0014-indexed-string-ownership.md) | 2026-11-12 | Indexed scalar strings own managed copies; checked lifetime and exact output in both modes, full/quick checks passed | `Pass-ID: P0014` |
| [P0015](P0015-linux-string-harness.md) | 2026-11-13 | Linux ownership harness flags match runtime; both modes cross-link on Windows and full/quick checks pass | `Pass-ID: P0015` |
| [P0016](P0016-indexed-console.md) | 2026-11-13 | Indexed primitives preserve console formats; string elements/characters distinguished, both modes and full/quick checks pass | `Pass-ID: P0016` |
| [P0017](P0017-literal-string-ownership.md) | 2026-11-13 | Scalar literal string declarations own managed copies; checked cleanup and exact output in both modes, full/quick checks pass | `Pass-ID: P0017` |
| [P0018](P0018-identifier-string-ownership.md) | 2026-11-13 | Scalar identifier string declarations own independent copies; nested source lifetime and both modes/full/quick checks pass | `Pass-ID: P0018` |
| [P0019](P0019-member-string-ownership.md) | 2026-11-13 | Scalar member string declarations own independent copies; inherited/static/temporary receivers and both modes/full/quick checks pass | `Pass-ID: P0019` |
| [P0020](P0020-for-header-string-ownership.md) | 2026-11-14 | For-header strings use scoped declarations and loop-exit cleanup; both modes/full/quick checks pass | `Pass-ID: P0020` |
| [P0021](P0021-call-string-ownership.md) | 2026-11-14 | Scalar string call initializers own copies without result transfer; both modes/full/quick checks pass | `Pass-ID: P0021` |
| [P0022](P0022-assigned-string-ownership.md) | 2026-11-14 | Owned scalar replacements copy before old-value release; self/nested assignment, null defaults, both modes/full/quick checks pass | `Pass-ID: P0022` |
| [P0023](P0023-borrowed-string-containers.md) | 2026-11-14 | Borrowed string arrays/pointers avoid scalar cleanup; four checked modes preserve owned releases, full/quick checks pass | `Pass-ID: P0023` |
| [P0024](P0024-loop-exit-strings.md) | 2026-11-14 | Break/continue release exited owned scalar strings; target/header boundaries, both checked modes and full/quick checks pass | `Pass-ID: P0024` |
| [P0025](P0025-compiler-dogfooding.md) | 2026-11-14 | Production compiler uses Dream source normalizer; host seed, function-library emission, differential bytes and full/quick/cross checks pass | `Pass-ID: P0025` |
| [P0026](P0026-repository-cleanup.md) | 2026-11-14 | Eleven obsolete files removed; operational docs consolidated; source hashes/discovery unchanged and full/quick checks pass | `Pass-ID: P0026` |
| [P0027](P0027-go-tooling-cleanup.md) | 2026-11-14 | Obsolete Go builders/modes retired; quick selectors preserved, failure probes and full/quick checks pass | `Pass-ID: P0027` |
| [P0028](P0028-docs-website.md) | 2026-11-14 | Approved square-edged homepage/reader; 21 routes, 8 checks, browser QA and exact-output examples; live main:/docs release awaits owner instruction | `Pass-ID: P0028` |
| [P0029](P0029-docs-release-verification.md) | 2026-11-15 | Existing Pages release verified: merged PR, passing native CI/deployment, 27 exact live responses and 8 Node checks; T011 unblocked | `Pass-ID: P0029` |
| [P0030](P0030-conditional-string-ownership.md) | 2026-11-14 | Conditional scalar strings own selected-value copies; both checked modes and full/23-group quick/cross checks pass; compiler handoff restored | `Pass-ID: P0030` |
| [P0031](P0031-loop-exit-classes.md) | 2026-11-15 | Class locals released before break/continue; both checked modes, 138 Dream passes and 24 quick groups; cross-build passed | `Pass-ID: P0031` |
| [P0032](P0032-assignment-initializer-ownership.md) | 2026-11-15 | Plain assignment scalar string initializers own independent copies; both checked modes, 139 Dream passes and 25 quick groups; cross-build passed | `Pass-ID: P0032` |
| [P0033](P0033-owned-string-append.md) | 2026-11-15 | Owned scalar string append replaces old storage safely; both checked modes, ten rejection cases, 142 Dream passes and 26 quick groups; cross-build passed | `Pass-ID: P0033` |
| [P0034](P0034-void-return-strings.md) | 2026-11-15 | Owned scalar strings released before bare synchronous void return; both checked modes, 143 Dream passes and 27 quick groups; cross-build passed | `Pass-ID: P0034` |
| [P0035](P0035-void-return-classes.md) | 2026-11-15 | Scalar class locals released before bare synchronous void return; both checked modes, 144 Dream passes, 28 quick groups and Linux cross-build passed | `Pass-ID: P0035` |
| [P0036](P0036-scalar-return-cleanup.md) | 2026-11-15 | Primitive scalar returns capture results before scoped string/class cleanup; both checked modes, 145 Dream passes, 29 quick groups and Linux cross-build passed | `Pass-ID: P0036` |
| [P0037](P0037-local-string-return.md) | 2026-11-15 | Direct owned-local string results survive reverse-order cleanup of other locals; both modes, 146 Dream passes, 30 quick groups and Linux cross-build passed | `Pass-ID: P0037` |
| [P0038](P0038-literal-string-return.md) | 2026-11-15 | Direct literal string results survive full scoped cleanup; both modes, 147 Dream passes, 31 quick groups and Linux cross-build passed | `Pass-ID: P0038` |
| [P0039](P0039-conditional-literal-return.md) | 2026-11-15 | Literal-only conditional string results capture once before scoped cleanup; both modes, 148 Dream passes, 32 quick groups and Linux cross-build passed | `Pass-ID: P0039` |
| [P0040](P0040-conditional-local-return.md) | 2026-11-15 | Conditional literal/owned-local results preserve selected storage during reverse cleanup; both-mode lifetime and full-suite checks passed | `Pass-ID: P0040` |
| [P0041](P0041-borrowed-parameter-return.md) | 2026-11-15 | Direct unchanged borrowed string-parameter returns release scoped locals; both-mode lifetime, 24 rebound controls and full/quick/cross checks passed | `Pass-ID: P0041` |
| [P0042](P0042-conditional-borrowed-return.md) | 2026-11-15 | Conditional unchanged borrowed scalar parameter results release other locals and preserve selected owned storage; both-mode lifetime and full-suite checks passed | `Pass-ID: P0042` |
| [P0043](P0043-member-return-audit.md) | 2026-11-16 | Source-audited member backing and alias/call barriers; read-only borrowed class-member contract and acceptance matrix; implementation remains open | `Pass-ID: P0043` |
| [P0044](P0044-borrowed-member-return.md) | 2026-11-16 | Direct read-only instance string-field results capture before cleanup; both-mode lifetime, 196 fallback controls and full-suite checks pass | `Pass-ID: P0044` |
| [P0045](P0045-conditional-member-return.md) | 2026-11-16 | Conditional read-only instance-field results preserve selected owned storage and clean other locals; both-mode lifetime, fallback and full-suite checks pass | `Pass-ID: P0045` |
| [P0046](P0046-static-member-return-audit.md) | 2026-11-16 | Source-audited static slot/backing lifetime; direct type-qualified class-field contract and both-mode acceptance; implementation remains open | `Pass-ID: P0046` |
| [P0047](P0047-static-member-return.md) | 2026-11-16 | Direct read-only static class string-field results capture once before reverse local cleanup; both-mode lifetime, exact C and guarded fallback checks pass | `Pass-ID: P0047` |
| [P0048](P0048-conditional-static-return.md) | 2026-11-16 | Conditional proven static string-field leaves mix with borrowed/owned/literal results, preserve selected owned storage and clean other locals; both-mode lifetime and guarded fallback checks pass | `Pass-ID: P0048` |
| [P0049](P0049-owned-call-result-audit.md) | 2026-11-17 | Reproduced owned call-result accumulation with eight checked probes; defined conservative free-function initializer adoption contract; compiler unchanged | `Pass-ID: P0049` |
| [P0050](P0050-owned-call-initializer.md) | 2026-11-17 | Adopt direct proven free-function scalar string initializers; original allocation identity, bounded repeated-call storage, fallback and full checks pass | `Pass-ID: P0050` |
| [P0051](P0051-owned-call-assignment-audit.md) | 2026-11-17 | Audited owned factory assignment; defined complete-statement adoption, evaluation/release order and original-pointer acceptance; compiler unchanged | `Pass-ID: P0051` |
| [P0052](P0052-owned-call-assignment.md) | 2026-11-17 | Adopt proven owned factory results in complete assignment statements | `Pass-ID: P0052` |
| [P0053](P0053-owned-call-discard-audit.md) | 2026-11-17 | Define safe release contract for discarded proven factory results | `Pass-ID: P0053` |
| [P0054](P0054-owned-call-discard.md) | 2026-11-17 | Release original results of complete proven factory-call statements | `Pass-ID: P0054` |
| [P0055](P0055-owned-call-argument-audit.md) | 2026-11-18 | Measure argument retention and define release for single-parameter console wrappers | `Pass-ID: P0055` |
| [P0056](P0056-owned-call-argument.md) | 2026-11-18 | Release original factory arguments after proven Console wrappers return | `Pass-ID: P0056` |
| [P0057](P0057-direct-console-ownership.md) | 2026-11-18 | Release proven factory results after direct Console output | `Pass-ID: P0057` |
| [P0058](P0058-owned-call-append.md) | 2026-11-18 | Release proven factory operands after complete owned string append statements | `Pass-ID: P0058` |
| [P0059](P0059-owned-append-initializer.md) | 2026-11-18 | Release proven factory operands in direct string append initializers | `Pass-ID: P0059` |
| [P0060](P0060-owned-append-console.md) | 2026-11-18 | Release proven factory operands in string appends printed directly by Console | `Pass-ID: P0060` |
| [P0061](P0061-owned-append-wrapper.md) | 2026-11-18 | Release proven factory operands in string appends passed to Console wrappers | `Pass-ID: P0061` |
| [P0062](P0062-ci-python-setup.md) | 2026-11-19 | Restore CI Python setup on Ubuntu 26.04 | `Pass-ID: P0062` |
| [P0063](P0063-owned-append-return.md) | 2026-11-19 | Release proven factory operands in direct append returns | `Pass-ID: P0063` |
| [P0064](P0064-adopt-returned-joins.md) | 2026-11-19 | Adopt a proven returned join in a direct scalar string initializer | `Pass-ID: P0064` |
| [P0065](P0065-assign-returned-joins.md) | 2026-11-19 | Adopt a proven returned join in a complete scalar string assignment | `Pass-ID: P0065` |
| [P0066](P0066-discard-returned-joins.md) | 2026-11-20 | Release a proven returned join after a standalone call | `Pass-ID: P0066` |
| [P0067](P0067-print-returned-joins.md) | 2026-11-20 | Release a proven returned join after direct Console output | `Pass-ID: P0067` |
| [P0068](P0068-wrap-returned-joins.md) | 2026-11-20 | Release a proven returned join after a Console wrapper call | `Pass-ID: P0068` |
| [P0069](P0069-append-returned-joins.md) | 2026-11-20 | Release a proven returned join after a complete append statement | `Pass-ID: P0069` |
| [P0070](P0070-initialize-from-returned-join-appends.md) | 2026-11-20 | Release a proven returned join in a scalar string append initializer | `Pass-ID: P0070` |
| [P0071](P0071-print-appends-with-returned-joins.md) | 2026-11-21 | Release a proven returned join in a string append printed by Console | `Pass-ID: P0071` |
| [P0072](P0072-wrap-appends-with-returned-joins.md) | 2026-11-21 | Release a proven returned join in a string append passed to a Console wrapper | `Pass-ID: P0072` |
| [P0073](P0073-return-appends-with-returned-joins.md) | 2026-11-21 | Release a proven returned join in a directly returned append | `Pass-ID: P0073` |
| [P0074](P0074-adopt-nested-returned-joins.md) | 2026-11-21 | Adopt the final join from two proven returned appends in a scalar initializer | `Pass-ID: P0074` |
| [P0075](P0075-assign-nested-returned-joins.md) | 2026-11-22 | Adopt the final join from two proven returned appends in a complete scalar assignment | `Pass-ID: P0075` |
| [P0076](P0076-discard-nested-returned-joins.md) | 2026-11-22 | Release the final join from two proven returned appends after a standalone call | `Pass-ID: P0076` |
| [P0077](P0077-print-nested-returned-joins.md) | 2026-11-22 | Release the final join from two proven returned appends after direct Console output | `Pass-ID: P0077` |
| [P0078](P0078-wrap-nested-returned-joins.md) | 2026-11-22 | Release the final join from two proven returned appends after a Console wrapper returns | `Pass-ID: P0078` |
| [P0079](P0079-append-nested-returned-joins.md) | 2026-11-23 | Release the final join from two proven returned appends after a complete append statement | `Pass-ID: P0079` |
| [P0080](P0080-initialize-from-nested-join-appends.md) | 2026-11-23 | Release the final join from two proven returned appends in a snapshot initializer | `Pass-ID: P0080` |
| [P0081](P0081-print-appends-with-nested-joins.md) | 2026-11-23 | Release the final join from two proven returned appends before printing an append | `Pass-ID: P0081` |
| [P0082](P0082-wrap-appends-with-nested-joins.md) | 2026-11-23 | Release the final join from two proven returned appends before a Console wrapper prints an append | `Pass-ID: P0082` |
| [P0083](P0083-return-appends-with-nested-joins.md) | 2026-11-24 | Release the final join from two proven returned appends in a directly returned append | `Pass-ID: P0083` |
| [P0084](P0084-adopt-three-returned-appends.md) | 2026-11-24 | Adopt the final join from three proven returned appends in a direct scalar initializer | `Pass-ID: P0084` |
| [P0085](P0085-assign-three-returned-appends.md) | 2026-11-24 | Adopt the final join from three proven returned appends in a complete scalar assignment | `Pass-ID: P0085` |
| [P0086](P0086-discard-three-returned-appends.md) | 2026-11-24 | Release the final join from three proven returned appends after a standalone call | `Pass-ID: P0086` |
| [P0087](P0087-print-three-returned-appends.md) | 2026-11-25 | Release the final join from three proven returned appends after direct Console output | `Pass-ID: P0087` |
| [P0088](P0088-wrap-three-returned-appends.md) | 2026-11-25 | Release the final join from three proven returned appends after a Console wrapper returns | `Pass-ID: P0088` |
| [P0089](P0089-append-three-returned-appends.md) | 2026-11-25 | Release the final join from three proven returned appends after a complete append statement | `Pass-ID: P0089` |
| [P0090](P0090-initialize-from-three-returned-appends.md) | 2026-11-25 | Release the final join from three proven returned appends in an append initializer | `Pass-ID: P0090` |
| [P0091](P0091-windows-ci-re2c.md) | 2026-11-26 | Provision verified re2c in a required Windows CI step | `Pass-ID: P0091` |
| [P0092](P0092-print-appends-with-three-returned-appends.md) | 2026-11-26 | Release three-append factory operands before Console prints an append | `Pass-ID: P0092` |
| [P0093](P0093-wrap-appends-with-three-returned-appends.md) | 2026-11-26 | Release three-append factory operands before proven Console wrapper calls | `Pass-ID: P0093` |
| [P0094](P0094-return-appends-with-three-returned-appends.md) | 2026-11-26 | Release three-append factory operands in direct append returns | `Pass-ID: P0094` |
| [P0095](P0095-adopt-four-returned-appends.md) | 2026-11-27 | Adopt the original fourth join in a direct scalar initializer | `Pass-ID: P0095` |
| [P0096](P0096-assign-four-returned-appends.md) | 2026-11-27 | Adopt the original fourth join in a complete scalar assignment | `Pass-ID: P0096` |
| [P0097](P0097-discard-four-returned-appends.md) | 2026-11-27 | Release the original fourth join after a standalone call | `Pass-ID: P0097` |
| [P0098](P0098-print-four-returned-appends.md) | 2026-11-27 | Release the original fourth join after direct Console output | `Pass-ID: P0098` |
| [P0099](P0099-wrap-four-returned-appends.md) | 2026-11-28 | Release the original fourth join after a proven Console wrapper returns | `Pass-ID: P0099` |
| [P0100](P0100-append-four-returned-appends.md) | 2026-11-28 | Release the original fourth join after a complete append statement | `Pass-ID: P0100` |
| [P0101](P0101-initialize-from-four-returned-appends.md) | 2026-11-28 | Release the original fourth join in an append initializer | `Pass-ID: P0101` |
| [P0102](P0102-print-appends-with-four-returned-appends.md) | 2026-11-28 | Release the original fourth join before either Console writer prints an append | `Pass-ID: P0102` |
| [P0103](P0103-wrap-appends-with-four-returned-appends.md) | 2026-11-29 | Release the original fourth join before a proven Console wrapper receives an append | `Pass-ID: P0103` |
| [P0104](P0104-return-appends-with-four-returned-appends.md) | 2026-11-29 | Release the original fourth join in a direct append return | `Pass-ID: P0104` |
| [P0105](P0105-clean-up-locals-on-append-return.md) | 2026-11-29 | Clean up other owned scalar strings after a direct append return is evaluated | `Pass-ID: P0105` |
| [P0106](P0106-clean-up-borrowed-append-returns.md) | 2026-11-29 | Release the owned local backing a borrowed operand after a direct append return is evaluated | `Pass-ID: P0106` |
| [P0107](P0107-clean-up-named-append-returns.md) | 2026-11-30 | Release a directly named owned operand after evaluating a direct append return | `Pass-ID: P0107` |
| [P0108](P0108-clean-up-parameter-append-returns.md) | 2026-11-30 | Release other owned locals after appending a borrowed parameter on return | `Pass-ID: P0108` |
| [P0109](P0109-clean-up-literal-append-returns.md) | 2026-11-30 | Release other owned scalar string locals after appending a literal on return | `Pass-ID: P0109` |
| [P0110](P0110-clean-up-conditional-literal-append-returns.md) | 2026-11-30 | Append a selected literal and release other owned string locals on return | `Pass-ID: P0110` |
| [P0111](P0111-clean-up-conditional-local-append-returns.md) | 2026-12-01 | Append a conditionally selected owned local and release other owned string locals on return | `Pass-ID: P0111` |
| [P0112](P0112-clean-up-conditional-parameter-append-returns.md) | 2026-12-01 | Append conditional string parameter leaves and release owned locals when the parameters are unchanged | `Pass-ID: P0112` |
| [P0113](P0113-clean-up-conditional-identity-append-returns.md) | 2026-12-01 | Append conditional identity-call leaves and release their owned local backing after concatenation | `Pass-ID: P0113` |
| [P0114](P0114-clean-up-conditional-identity-parameter-append-returns.md) | 2026-12-01 | Release owned locals when a conditional identity call borrows an unchanged parameter | `Pass-ID: P0114` |
| [P0115](P0115-clean-up-identity-parameter-append-returns.md) | 2026-12-02 | Release owned locals when a directly appended identity call borrows an unchanged parameter | `Pass-ID: P0115` |
| [P0116](P0116-adopt-borrowed-identity-append-initializers.md) | 2026-12-02 | Adopt a returned borrowed identity append join in a direct scalar initializer | `Pass-ID: P0116` |
| [P0117](P0117-adopt-borrowed-identity-append-assignments.md) | 2026-12-02 | Adopt a returned borrowed identity append join in a complete scalar assignment | `Pass-ID: P0117` |
| [P0118](P0118-discard-borrowed-identity-appends.md) | 2026-12-02 | Release a borrowed identity append join after a standalone call | `Pass-ID: P0118` |
| [P0119](P0119-print-borrowed-identity-appends.md) | 2026-12-03 | Release a borrowed identity append join after direct Console output | `Pass-ID: P0119` |
| [P0120](P0120-release-borrowed-identity-append-wrappers.md) | 2026-12-03 | Release a borrowed identity append join after a proven Console wrapper returns | `Pass-ID: P0120` |
| [P0121](P0121-release-borrowed-identity-append-operands.md) | 2026-12-03 | Release a borrowed identity append join after a complete scalar append statement | `Pass-ID: P0121` |
| [P0122](P0122-release-borrowed-identity-snapshot-operands.md) | 2026-12-03 | Release a borrowed identity append join when an append initializes a scalar snapshot | `Pass-ID: P0122` |
| [P0123](P0123-print-appends-with-borrowed-identity-joins.md) | 2026-12-04 | Release a borrowed identity append join before direct Console output of the concatenation | `Pass-ID: P0123` |
| [P0124](P0124-release-borrowed-identity-joins-in-wrapper-appends.md) | 2026-12-04 | Release a borrowed identity append join before passing the concatenation to a proven Console wrapper | `Pass-ID: P0124` |
| [P0125](P0125-release-borrowed-identity-joins-in-append-returns.md) | 2026-12-04 | Release a borrowed identity append join in a directly returned append | `Pass-ID: P0125` |
| [P0126](P0126-adopt-second-identity-join-in-initializers.md) | 2026-12-04 | Adopt a second join over a borrowed identity append in direct scalar initializers | `Pass-ID: P0126` |
| [P0127](P0127-adopt-second-identity-join-in-assignments.md) | 2026-12-05 | Adopt a second join over a borrowed identity append in complete scalar assignments | `Pass-ID: P0127` |
| [P0128](P0128-discard-second-identity-joins.md) | 2026-12-05 | Release the second join over a borrowed identity append after a standalone call | `Pass-ID: P0128` |
| [P0129](P0129-print-second-identity-joins.md) | 2026-12-05 | Release the second join over a borrowed identity append after direct Console output | `Pass-ID: P0129` |
| [P0130](P0130-release-second-identity-join-wrappers.md) | 2026-12-05 | Release the second join over a borrowed identity append after a proven Console wrapper | `Pass-ID: P0130` |
| [P0131](P0131-release-second-identity-append-operands.md) | 2026-12-06 | Release the second join over a borrowed identity append after a complete scalar append | `Pass-ID: P0131` |
| [P0132](P0132-release-second-identity-snapshot-operands.md) | 2026-12-06 | Release the second join over a borrowed identity append in scalar snapshot initializers | `Pass-ID: P0132` |
| [P0133](P0133-release-second-identity-joins-before-console.md) | 2026-12-06 | Release the second join over a borrowed identity append before either direct Console writer | `Pass-ID: P0133` |
| [P0134](P0134-release-second-identity-joins-before-wrappers.md) | 2026-12-06 | Release the second join over a borrowed identity append before a proven Console wrapper call | `Pass-ID: P0134` |
| [P0135](P0135-release-second-identity-joins-in-append-returns.md) | 2026-12-07 | Release the second join over a borrowed identity append in a direct append return | `Pass-ID: P0135` |
| [P0136](P0136-adopt-third-identity-join-in-initializers.md) | 2026-12-07 | Adopt the third join over a borrowed identity append in scalar initializers | `Pass-ID: P0136` |
| [P0137](P0137-adopt-third-identity-join-in-assignments.md) | 2026-12-07 | Adopt the third join over a borrowed identity append in complete assignments | `Pass-ID: P0137` |
| [P0138](P0138-discard-third-identity-joins.md) | 2026-12-07 | Release the third join over a borrowed identity append after standalone calls | `Pass-ID: P0138` |
| [P0139](P0139-print-third-identity-joins.md) | 2026-12-08 | Release the third join over a borrowed identity append after direct Console output | `Pass-ID: P0139` |
| [P0140](P0140-release-third-identity-join-wrappers.md) | 2026-12-08 | Release the third join over a borrowed identity append after proven Console wrappers | `Pass-ID: P0140` |
| [P0141](P0141-release-third-identity-append-operands.md) | 2026-12-08 | Release the third join over a borrowed identity append after a complete scalar append | `Pass-ID: P0141` |
| [P0142](P0142-release-third-identity-snapshot-operands.md) | 2026-12-08 | Release the third join over a borrowed identity append in scalar snapshot initializers | `Pass-ID: P0142` |
| [P0143](P0143-print-appends-with-third-identity-joins.md) | 2026-12-09 | Release the third join over a borrowed identity append before either direct Console writer | `Pass-ID: P0143` |
| [P0144](P0144-release-third-identity-joins-before-wrappers.md) | 2026-12-09 | Release the third join over a borrowed identity append before either proven Console wrapper | `Pass-ID: P0144` |
| [P0145](P0145-release-third-identity-joins-in-append-returns.md) | 2026-12-09 | Release the third join over a borrowed identity result in a direct append return | `Pass-ID: P0145` |
| [P0146](P0146-adopt-fourth-identity-join-in-initializers.md) | 2026-12-09 | Adopt the fourth join over a borrowed identity result in scalar initializers | `Pass-ID: P0146` |
| [P0147](P0147-adopt-fourth-identity-join-in-assignments.md) | 2026-12-10 | Adopt the fourth join over a borrowed identity result in complete assignments | `Pass-ID: P0147` |
| [P0148](P0148-discard-fourth-identity-joins.md) | 2026-12-10 | Release the fourth join over a borrowed identity result after standalone calls | `Pass-ID: P0148` |
| [P0149](P0149-print-fourth-identity-joins.md) | 2026-12-10 | Release the fourth join over a borrowed identity result after direct Console output | `Pass-ID: P0149` |
| [P0150](P0150-release-fourth-identity-join-wrappers.md) | 2026-12-10 | Release the fourth join over a borrowed identity result after proven Console wrappers | `Pass-ID: P0150` |
| [P0151](P0151-release-fourth-identity-append-operands.md) | 2026-12-11 | Release the fourth join over a borrowed identity result after a complete scalar append | `Pass-ID: P0151` |
| [P0152](P0152-release-fourth-identity-snapshot-operands.md) | 2026-12-11 | Release the fourth join over a borrowed identity call in direct scalar snapshot initializers | `Pass-ID: P0152` |
| [P0153](P0153-release-fourth-identity-console-append-operands.md) | 2026-12-11 | Release the fourth join over a borrowed identity call before printing an append | `Pass-ID: P0153` |
| [P0154](P0154-release-fourth-identity-wrapper-append-operands.md) | 2026-12-11 | Release the fourth join over a borrowed identity call before a Console wrapper receives an append | `Pass-ID: P0154` |
| [P0155](P0155-release-fourth-identity-joins-in-append-returns.md) | 2026-12-12 | Release the fourth join over a borrowed identity call in a direct append return | `Pass-ID: P0155` |
| [P0156](P0156-release-conditional-append-return-operands.md) | 2026-12-12 | Release the selected fourth join in a direct append return with a conditional operand | `Pass-ID: P0156` |
| [P0157](P0157-release-mixed-conditional-append-return-operands.md) | 2026-12-12 | Release a selected fourth join paired with a borrowed identity result in a direct append return | `Pass-ID: P0157` |

**Verify P0157 publication and native CI, then audit nested conditional selections in direct append returns.**
Verify current git history and delivery before allocating another ID.
Allocate monotonically, never reuse a committed ID, and record a blocked attempt
without presenting it as a delivered pass. A run that only reports a blocker need not
make an empty commit. Recover a documented unpublished pass before allocating new work.

Use [TEMPLATE.md](TEMPLATE.md). Records contain a parent SHA, test evidence, limits,
and next steps. Find a record's own commit through its exact trailer:

```sh
git log --all --grep='^Pass-ID: P0004$' --format='%h %s' -1
```

A commit cannot contain its own final SHA. The git history and final remote-ref
verification supply that identity. Do not amend or rewrite old checkpoints to add IDs.
Historical records describe their measured state; they are not a current test run.
