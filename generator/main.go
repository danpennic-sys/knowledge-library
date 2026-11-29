package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Minimal proof package generator for OP-PROOF-PACKAGE-001 Rev 0.1.
// Produces the proposed package shape. Does not mark itself verified.
// Zero external dependencies. Local only.

type Manifest struct {
	Schema    string `json:"schema"`
	Revision  string `json:"revision"`
	Status    string `json:"status"`
	Generated string `json:"generated"`
	Generator string `json:"generator"`
	Note      string `json:"note"`
}

type Repository struct {
	Repository    string `json:"repository"`
	Branch        string `json:"branch"`
	Commit        string `json:"commit"`
	CommitMessage string `json:"commit_message"`
	Inspected     string `json:"inspected"`
}

func main() {
	repo := flag.String("repo", "danpennic-sys/knowledge-library", "repository name")
	branch := flag.String("branch", "main", "branch")
	outDir := flag.String("out", "../OP-PROOF-PACKAGE-001", "output directory (relative to generator/)")
	flag.Parse()

	commit, err := run("git", "rev-parse", "HEAD")
	if err != nil {
		fmt.Fprintf(os.Stderr, "git rev-parse failed: %v\n", err)
		os.Exit(1)
	}
	msg, _ := run("git", "log", "-1", "--pretty=%s")

	if err := os.MkdirAll(filepath.Join(*outDir, "logs"), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}

	now := time.Now().UTC().Format(time.RFC3339)

	man := Manifest{
		Schema:    "OP-PROOF-PACKAGE-001",
		Revision:  "0.1",
		Status:    "PROPOSED",
		Generated: now,
		Generator: "generator/main.go",
		Note:      "Generated package. Not locked. Does not mark itself verified.",
	}
	writeJSON(filepath.Join(*outDir, "manifest.json"), man)

	rep := Repository{
		Repository:    *repo,
		Branch:        *branch,
		Commit:        strings.TrimSpace(commit),
		CommitMessage: strings.TrimSpace(msg),
		Inspected:     now,
	}
	writeJSON(filepath.Join(*outDir, "repository.json"), rep)

	// Source inventory + checksums: walk parent of generator/
	root := ".."
	files, checksums := inventory(root)
	writeJSON(filepath.Join(*outDir, "source-inventory.json"), map[string]any{
		"files": files,
		"note":  "Source inventory only. Not build provenance.",
	})
	os.WriteFile(filepath.Join(*outDir, "checksums.txt"), []byte(checksums), 0644)

	// Claims placeholder
	claims := map[string]any{
		"claims": []map[string]string{{
			"claim":            "Package generated from current commit",
			"supported_by":     "generator execution",
			"does_not_support": "independent verification or production readiness",
		}},
		"explicit_non_claims": []string{
			"Not production-ready",
			"Not independently verified",
			"Generator does not set package disposition to VERIFIED",
		},
	}
	writeJSON(filepath.Join(*outDir, "claims.json"), claims)

	// Test and build results placeholders (caller must supply or re-run)
	writeJSON(filepath.Join(*outDir, "test-results.json"), map[string]any{
		"note": "Populate with actual go test output. Generator does not execute tests by default.",
	})
	writeJSON(filepath.Join(*outDir, "build.json"), map[string]any{
		"note": "Populate with actual build output. Generator does not execute builds by default.",
	})

	fmt.Printf("package written to %s\n", *outDir)
}

func run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}

func writeJSON(path string, v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "json: %v\n", err)
		os.Exit(1)
	}
	os.WriteFile(path, data, 0644)
}

func inventory(root string) ([]string, string) {
	var files []string
	var sums strings.Builder
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || strings.Contains(path, ".git") || strings.Contains(path, "OP-PROOF-PACKAGE") || strings.Contains(path, "generator") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		files = append(files, rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		h := sha256.Sum256(data)
		sums.WriteString(hex.EncodeToString(h[:]) + "  ./" + rel + "\n")
		return nil
	})
	return files, sums.String()
}
