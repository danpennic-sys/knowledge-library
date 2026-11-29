# Proof Package Generator — Run Specs

**Document ID:** OP-PROOF-GENERATOR-RUN-001  
**Baseline:** OP-PROOF-PACKAGE-001 Rev 0.1 (PROPOSED — NOT LOCKED)  
**Date:** 2026-11-28

## Binding

The generator is bound to the local repository it is run inside. It reads `git rev-parse HEAD` and walks the working tree (excluding `.git`, the package output directory, and the generator directory itself).

It does not contact the network. It does not modify source files. It does not mark the package as VERIFIED.

## Invocation

From the repository root:

```bash
cd generator
go run main.go -repo danpennic-sys/knowledge-library -branch main -out ../OP-PROOF-PACKAGE-001
```

Or build once:

```bash
cd generator
go build -o ../kl-generator .
cd ..
./kl-generator -repo danpennic-sys/knowledge-library -out OP-PROOF-PACKAGE-001
```

## Outputs

Writes the proposed package shape:

- `manifest.json`
- `repository.json`
- `source-inventory.json`
- `checksums.txt`
- `claims.json` (placeholder)
- `test-results.json` (placeholder)
- `build.json` (placeholder)
- `logs/` (empty unless caller adds files)

## Acceptance for a generated package

- Exact repository, branch, and commit are recorded.
- Checksums match the files present at generation time.
- Package status remains PROPOSED.
- No claim of independent verification.
- Raw logs of any tests or builds must be added by the caller if execution evidence is required.

## Explicit limits

- Generator does not execute tests or builds by default.
- Generator does not set package disposition to VERIFIED.
- A submitted package enters the Knowledge Library as Unverified.
- First target per continuity file remains QuantumGuard; this generator can be pointed at other repositories by changing the working directory and `-repo` flag.

**PROOF NOT PROMISE.**
