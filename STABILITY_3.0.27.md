# ZEUVORYX 3.0.27 LAB — stability recovery
Authorized 2026-12-23 by Leonardo Botelho. Baseline main 0bc833b65cc6d28b436465f77c89ff37bbd32a60. Preserve P0 ad5d3aef78895135adc77e307e2f9f30ba5c05e1 and artifact 14960924262. No main edits, release, final build, Defender exceptions or changes, quarantine restoration, Microsoft submission, packers, obfuscation, .NET migration or CI skipping.
## Evidence and gates
Historical memo reports scanner 6/6, Node 39/39, startup PASS, CDP FAIL, RTP inactive. Physical incident root cause NOT TESTED; reported Defender detection remains unresolved. Candidate hash is not physical binary identity.
1. Materialize exact generated source from the relevant build pipeline, inventory SHA256 and diff; verify actual artifact lineage. NOT TESTED.
2. Audit callback under mutex, bounded progress delivery, cancellation, memory/I/O budgets, archive limits and error accounting. Preserve coverage; no security detection bypass. NOT TESTED.
3. Consolidate transformations with equivalence tests, atomic changes. NOT TESTED.
4. Audit external command safety, native consent, least privilege, tool provenance and licensing. NOT TESTED.
5. Fault isolation, authenticated restricted IPC, watchdog, process lifecycle, adaptive resource budget. NOT TESTED.
6. Pin supported Go toolchain and dependencies, SBOM, vulnerability checks, signed installer and provenance. NOT TESTED.
7. Windows VM with RTP active, standard user, 4/8/16 GB profiles, UI responsiveness, cancellation, resource measurements, regression tests. Any unresolved detection blocks release. NOT TESTED.
8. Independent Meta/Gemini/ChatGPT review and owner approval before final build/release. NOT TESTED.
## Requirements
Preserve all current requirements and 32 articles, original art, PT/EN/ES, Zeus generative local AI and independent voice, device discovery, contextual guidance, Classics authorized external catalog, gallery and mythology; no legacy games or Godot restoration. No resident antivirus claim. Preserve P0/P1 tests. Reconcile superseded requirements rather than blindly reintroducing them.
## Status
Branch created. This document is a plan, not proof of correction. No executable built or released in this step.

## Update 23/12/2026 — verified recovery evidence
- Gate 1, isolated source replay: PASS. PR1 run 51346470617, b8dcf972e4a48c66d6a700d2cc38f005b7f8495b, artifact 17668202049. Twelve stages, source manifest and original integrity. This is the fixed main baseline, not the latest 3.0.26 assistant/Classic tree.
- Gate 2, partial validation: PR2 Windows normal and race suites PASS, run 51384092574, commit 1590bd997ac643ce6f917f50ecfdaf46a81de01a. Synthetic coverage 8 archives/64 findings/0 errors/0 skipped. No physical machine or Defender clearance proved. The prior hash failure was corrected in CI without relaxing the pinned SHA256.
- Gate 3, first milestone: PR3 run 51389356429 PASS, commit edf5e2050cdf708f20228ec9b9216ea0ba64fdc9, verified source handoff artifact 17685658496, SHA256 ZIP f88c3c9eadf98f1a8f58e69f71a8d8139cc4c08b30852fe0b6de9f07e4a093d7. 158 to 163 files, precisely nine changed/added, independent applications identical, original unchanged. Full transformer consolidation and integration with current product remain pending.
- Gates 4–8 remain open. Do not promote, compile final EXE, alter main/macOS or bypass protections. See PR3_SOURCE_PROVENANCE.md on lab-pr3-source-handoff-3.0.27.
