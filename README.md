# Knowledge Library Standard

**This is a standard, not a claim that the library already exists.**

Put it on screen. Show the distinction. Do not claim the system is built.

## Six parts

1. Knowledge should be discoverable. Trust should be earned.

2. Not everything submitted will be verified, and that is why the status has to be visible.

3. Unverified, Under Review, Verified, Disputed, Withdrawn. Only Verified carries the mark.

4. A verified entry has to name what, who, evidence, when, and limits.

5. People can challenge, correct, and add. Earlier versions stay.

6. Open contribution. Visible evidence. Earned trust. **PROOF NOT PROMISE.**

---

Presentation of the standard: [Knowledge_Library_Standard.pptx](Knowledge_Library_Standard.pptx)

Independent home for the Knowledge Library. Separate from Operator Pages core and QuantumGuard. Locked baseline: open contribution, visible status, verification requires recorded substance. Append-only history is policy only.

License: MIT. See [LICENSE](LICENSE). Source files carry the SPDX header.

Minimal local implementation: Go JSON-backed store (see go.mod, entry.go, store.go, main.go, Makefile) matching ENTRY_SCHEMA.md under KL-MVP-001 Rev 0.1. Supports submit (Unverified), view, challenge, verify (requires complete verification block), withdraw. Local file only. No signatures, no hash chain, no API, no bulk import.

Hardened for sidecar production: atomic writes (temp+rename), input validation (ID length/chars, content size), 0600 permissions, version flag, static stripped binary via `make build` (CGO_ENABLED=0 -ldflags="-s -w"). Suitable as companion process. Still not a complete system. Not independently verified.

Security notes: [SECURITY.md](SECURITY.md) records current controls, known findings, and explicit non-claims. Not an audit.

Specialized test module: `store_test.go` provides universal module tests for status rules, verification block requirement, validation, history append-only behavior, and persistence.

Active red-team module: `redteam_test.go` attempts adversarial cases (duplicate IDs, oversized content, invalid transitions, verification bypass, control characters, concurrent submits, malformed JSON). Empty file is rejected as invalid JSON (documented finding).

First-pass incoming tests: `incoming_test.go` exercises external entry points (CLI flags and external store file) rather than only internal methods. Covers missing required args, invalid ID, large content, incomplete verify, malformed/empty external store. Finding: content large enough to exceed OS argument limits is rejected by the OS before the binary runs. Full suite passed.

Local marketing automation: `marketing/broadcast.go` generates PROOF NOT PROMISE draft broadcasts. Operator reviews before any use. No network. No external services.
