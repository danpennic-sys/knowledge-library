# Proof Package Candidate Repositories

**Document ID:** OP-PROOF-CANDIDATES-001  
**Date:** 2026-11-28  
**Status:** Assessment only. Not an authorization to generate packages.  
**Baseline:** OP-PROOF-PACKAGE-001 Rev 0.1 remains PROPOSED except for the locked quantumguard package already submitted as Unverified.

QuantumGuard is the locked first package (commit 36b94a29 on danpennic-sys/quantumguard, submitted to Knowledge Library as Unverified). The repositories below are candidates. None have been packaged yet.

## Requirements a repository must satisfy to produce a usable package

- Exact commit can be identified.
- Source inventory and SHA-256 checksums can be generated.
- Claims can be stated with explicit limits (what the evidence supports and does not support).
- Test definitions are separable from test execution.
- No claim of independent verification or production readiness without evidence.
- Package cannot mark itself VERIFIED; submission enters Knowledge Library as Unverified.

## Candidates that can satisfy the requirements now

### constitutional-verifier
- **HEAD:** 563e1e09341aa9992fec0f4749ac11b479d7da8b
- **Can satisfy:** Yes. Pure TypeScript core (canonical, hash, merkle, snapshot, exporter, CLI). Tests exist. Offline. Explicitly states runtime is not authoritative.
- **Path to package:** Run generator from a clone. Populate test-results.json with actual `npm test` output. Record that the runtime is non-authoritative. Submit as Unverified.
- **Limits to state:** Not a signature verifier. Not bound to QuantumGuard Ed25519 yet (placeholder noted in README). Freeze-root construction is present but not independently verified here.

### gate001-formal
- **HEAD:** e2579d86e00930e210752624179b080acf12d64f
- **Can satisfy:** Partially. Formal TLC log exists (1 630 762 states, no errors). Stubs and tests exist.
- **Path to package:** Generator can produce inventory and checksums immediately. Claims must be limited to “TLC log present; stubs present.” Do not claim a finished proof. Populate test-results only with actual Jest runs if executed.
- **Limits to state:** Formal work and stubs; not a finished proof. ContinuityV041 TLC result is recorded in the repo but has not been re-executed in this session.

## Candidates that cannot satisfy the requirements yet (path shown)

### constitutional-stack
- **HEAD:** 8372865846900b33686a1629315b5fab9132a4fe
- **Cannot yet:** Umbrella repository. Ten layers listed; only Layer 10 (chain compaction) is marked Implemented. Layers 01–09 are Skeleton.
- **Path so it can:**
  1. Complete or explicitly freeze the remaining layers, or
  2. Package only the implemented Layer 10 as a separate bounded claim (“Layer 10 compaction implementation present; layers 01–09 skeleton”), and
  3. Run actual conformance tests (CP-01–CP-08) and retain raw logs before claiming execution evidence.
- **Do not package as a full stack until the skeleton layers are either implemented or explicitly excluded from claims.**

## Other notes

- knowledge-library itself can be packaged (generator already exercised). It remains a separate workstream from the proof-package producer.
- No package may set its own disposition to VERIFIED.
- Independent review is required before any Knowledge Library status of Verified or Disputed.

**PROOF NOT PROMISE.**
