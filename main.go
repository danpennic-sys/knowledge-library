package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	storePath := flag.String("store", "kl-store.json", "path to local JSON store")
	cmd := flag.String("cmd", "", "submit|view|challenge|verify|withdraw")
	id := flag.String("id", "", "entry id")
	content := flag.String("content", "", "content for submit")
	by := flag.String("by", "", "actor identity")
	note := flag.String("note", "", "note")
	status := flag.String("status", "", "Verified or Disputed for verify")
	what := flag.String("what", "", "verification what")
	who := flag.String("who", "", "verification who")
	evidence := flag.String("evidence", "", "verification evidence")
	limits := flag.String("limits", "", "verification limits")
	flag.Parse()

	s, err := NewStore(*storePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "store error: %v\n", err)
		os.Exit(1)
	}

	switch *cmd {
	case "submit":
		if *id == "" || *content == "" || *by == "" {
			fmt.Fprintln(os.Stderr, "submit requires -id -content -by")
			os.Exit(1)
		}
		e, err := s.Submit(*id, *content, *by)
		if err != nil {
			fmt.Fprintf(os.Stderr, "submit failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("submitted %s as %s\n", e.ID, e.Status)
	case "view":
		if *id == "" {
			fmt.Fprintln(os.Stderr, "view requires -id")
			os.Exit(1)
		}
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
		if *id == "" || *by == "" {
			fmt.Fprintln(os.Stderr, "challenge requires -id -by")
			os.Exit(1)
		}
		if err := s.Challenge(*id, *by, *note); err != nil {
			fmt.Fprintf(os.Stderr, "challenge failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("challenged; status Under Review")
	case "verify":
		if *id == "" || *by == "" || *status == "" || *what == "" || *who == "" || *evidence == "" || *limits == "" {
			fmt.Fprintln(os.Stderr, "verify requires -id -by -status -what -who -evidence -limits")
			os.Exit(1)
		}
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
		if *id == "" || *by == "" {
			fmt.Fprintln(os.Stderr, "withdraw requires -id -by")
			os.Exit(1)
		}
		if err := s.Withdraw(*id, *by, *note); err != nil {
			fmt.Fprintf(os.Stderr, "withdraw failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("withdrawn")
	default:
		fmt.Fprintln(os.Stderr, "usage: -cmd submit|view|challenge|verify|withdraw [flags]")
		os.Exit(1)
	}
}
