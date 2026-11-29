# Security Notes — Knowledge Library Store

**Document ID:** KL-SECURITY-001  
**Baseline:** KL-MVP-001 Rev 0.1  
**Status:** Initial notes. Not a threat model, not an audit, not a certification.  
**Date:** 2026-11-28

This file records the current security posture of the local JSON-backed store only. It does not claim production readiness, independent review, or compliance with any standard.

## Scope

- Local file store only.
- CLI entry point.
- No network, no public API, no bulk import, no signatures, no cryptographic hash chain (per approved MVP).

## Controls present

- Status transitions enforced: new entries enter as `Unverified`; `Verified` and `Disputed` require a complete five-field verification block.
- Input validation: ID length and character restrictions, content size limit (1 MiB), required actor identity on mutations.
- Atomic writes (temp file + rename) and restrictive file permissions (0600).
- Mutex around store operations.
- Generator cannot write `Verified` or `Disputed`.

## Known findings from testing

- Empty store file is rejected as invalid JSON (not treated as a new empty store).
- Content large enough to exceed typical OS argument-list limits is rejected by the kernel before the binary runs when passed via CLI flag.
- Malformed JSON store files are rejected on load.

These are documented in `redteam_test.go` and `incoming_test.go`.

## Explicit non-claims

- Not production-ready.
- Not independently verified.
- Not resistant to a privileged local attacker who can modify the store file or process memory.
- Not a multi-user or networked system.
- No cryptographic integrity or authenticity of stored records beyond the process that writes them.
- No claim of resistance to denial-of-service beyond the current size and validation checks.

## Testing

Full local test suite (universal module tests, active red-team, first-pass incoming) is expected to be run with `go test` or `make test`. Results must be recorded with raw output when claimed.

**PROOF NOT PROMISE.**
