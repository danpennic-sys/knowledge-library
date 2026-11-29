// Copyright (c) 2026 Operator Pages LLC
// SPDX-License-Identifier: MIT

package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

const version = "0.1.0-mvp"

func main() {
	storePath := flag.String("store", "kl-store.json", "path to local JSON store")
	cmd := flag.String("cmd", "", "submit|view|challenge|verify|withdraw|version")
	id := flag.String("id", "", "entry id")
	content := flag.String("content", "", "content for submit")
	by := flag.String("by", "", "actor identity")
	note := flag.String("note", "", "note")
	status := flag.String("status", "", "Verified or Disputed for verify")
	what := flag.String("what", "", "verification what")
	who := flag.String("who", "", "verification who")
	evidence := flag.String("evidence", "", "verification evidence")
	limits := flag.String("limits", "", "verification limits")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion || *cmd == "version" {
		fmt.Println("kl-sidecar", version)
		os.Exit(0)
	}

	s, err := NewStore(*storePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "store error: %v\n", err)
		os.Exit(1)
	}

	switch *cmd {
	case "submit":
		e, err := s.Submit(*id, *content, *by)
		if err != nil {
			fmt.Fprintf(os.Stderr, "submit failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("submitted %s as %s\n", e.ID, e.Status)
	case "view":
		e, err := s.View(*id)
		if err != nil {
			fmt.Fprintf(os.Stderr, "view failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("id: %s\nstatus: %s\ncontent: %s\nsubmitted_by: %s\nsubmitted_at: %s\n", e.ID, e.Status, e.Content, e.SubmittedBy, e.SubmittedAt.Format(time.RFC3339))
		if e.VerificationBlock != nil {
			vb := e.VerificationBlock
			fmt.Printf("verification: what=%s who=%s when=%s limits=%s\n", vb.What, vb.Who, vb.When.Format(time.RFC3339), vb.Limits)
		}
		fmt.Printf("history entries: %d\n", len(e.History))
	case "challenge":
		if err := s.Challenge(*id, *by, *note); err != nil {
			fmt.Fprintf(os.Stderr, "challenge failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("challenged; status Under Review")
	case "verify":
		vb := &VerificationBlock{
			What:     *what,
			Who:      *who,
			Evidence: *evidence,
			When:     time.Now().UTC(),
			Limits:   *limits,
		}
		if err := s.Verify(*id, *status, vb, *by); err != nil {
			fmt.Fprintf(os.Stderr, "verify failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("status set to %s with verification block\n", *status)
	case "withdraw":
		if err := s.Withdraw(*id, *by, *note); err != nil {
			fmt.Fprintf(os.Stderr, "withdraw failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("withdrawn")
	default:
		fmt.Fprintln(os.Stderr, "usage: kl -cmd submit|view|challenge|verify|withdraw|version [flags]")
		fmt.Fprintln(os.Stderr, "  -store path (default kl-store.json)")
		os.Exit(1)
	}
}
