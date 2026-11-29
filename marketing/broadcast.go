// Copyright (c) 2026 Operator Pages LLC
// SPDX-License-Identifier: MIT

package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

// Minimal local marketing automation.
// Generates PROOF NOT PROMISE broadcast drafts. No network. No external services.
// Zero-budget. Operator reviews before any use.

func main() {
	kind := flag.String("kind", "status", "status|schema|package|security")
	flag.Parse()

	now := time.Now().UTC().Format("2006-01-02")
	var body string

	switch *kind {
	case "status":
		body = fmt.Sprintf(`PROOF NOT PROMISE.

Knowledge Library status is visible.
Unverified. Under Review. Verified. Disputed. Withdrawn.
Only Verified carries the five-field mark.

Generated %s. Not a claim the system is complete.`, now)
	case "schema":
		body = fmt.Sprintf(`PROOF NOT PROMISE.

Entry schema locked under KL-MVP-001 Rev 0.1.
New submissions enter Unverified.
Verified or Disputed requires the five-field block.
History is append-only as policy.

Generated %s.`, now)
	case "package":
		body = fmt.Sprintf(`PROOF NOT PROMISE.

Proof package for QuantumGuard is locked and submitted.
It entered the Knowledge Library as Unverified.
The package does not mark itself verified.

Generated %s.`, now)
	case "security":
		body = fmt.Sprintf(`PROOF NOT PROMISE.

SECURITY.md records current controls and known findings.
Atomic writes. Input validation. 0600 permissions.
Not an audit. Not production-ready.

Generated %s.`, now)
	default:
		fmt.Fprintln(os.Stderr, "unknown kind")
		os.Exit(1)
	}

	fmt.Println(body)
}
