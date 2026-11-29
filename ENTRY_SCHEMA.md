# Knowledge Library Entry Schema

**Document ID:** KL-ENTRY-SCHEMA-001  
**Baseline:** KL-MVP-001 Rev 0.1  
**Status:** Minimal schema for the approved MVP. Not an implementation. Not a claim that any system exists.  
**Date:** 2026-11-28

This document defines only the fields required by the approved Knowledge Library MVP. It does not define storage, screens, APIs, persistence, signatures, cryptographic hash chains, bulk import, search, or any other feature. Those remain out of scope until explicitly approved.

## Entry fields

An entry records one knowledge item and its status.

| Field | Required | Description |
|-------|----------|-------------|
| id | yes | Opaque unique identifier for the entry. Format not prescribed by this schema. |
| content | yes | The knowledge item itself (text or reference). |
| status | yes | Exactly one of: `Unverified`, `Under Review`, `Verified`, `Disputed`, `Withdrawn`. |
| submitted_at | yes | Timestamp of initial submission. |
| submitted_by | yes | Identity of the person or system that submitted the entry. |
| verification_block | conditional | Required before status may become `Verified` or `Disputed`. See below. Absent or incomplete otherwise. |
| history | yes | Append-only list of prior versions or status changes. Policy only; format not prescribed here. |

## Verification block

A complete verification block is required for status `Verified` or `Disputed`. It records the authorized human decision. The generator of a proof package cannot write this block or set these statuses.

The five fields are:

1. **what** — what was verified or disputed
2. **who** — the authorized person who recorded the decision
3. **evidence** — the evidence considered
4. **when** — the timestamp of the decision
5. **limits** — explicit limitations or scope of the decision

A package disposition of `VERIFIED` (independent review conclusion) is not the same as Knowledge Library status `Verified` (this five-field mark).

## Status rules

- Every newly submitted entry enters as `Unverified`.
- Only an authorized person may change status.
- `Verified` and `Disputed` require a complete verification block.
- History is append-only as policy. Earlier versions stay.
- No signatures. No cryptographic hash chain in this MVP.

## Human decision boundary

The library records an authorized human decision. It does not declare a claim true merely because a file was submitted. The generator cannot write `Verified` or `Disputed`.

## Out of scope

- Screens and workflow implementation
- Persistence or database
- Public API
- Bulk import
- Search or recommendations
- Signatures
- Hash chain
- Any claim that the Knowledge Library system is built

**PROOF NOT PROMISE.**
