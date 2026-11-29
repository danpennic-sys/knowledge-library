package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// First-pass incoming tests.
// Exercises external entry points (CLI arguments and store file) rather than only internal method calls.
// Complements store_test.go and redteam_test.go.

func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "kl")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return bin
}

func runCLI(t *testing.T, bin string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	out, err := cmd.CombinedOutput()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("exec error: %v", err)
		}
	}
	return string(out), exit
}

func TestIncomingCLIMissingRequired(t *testing.T) {
	bin := buildBinary(t)
	out, exit := runCLI(t, bin, "-cmd", "submit", "-id", "x")
	if exit == 0 {
		t.Error("incoming: submit without content/by succeeded")
	}
	if !strings.Contains(out, "failed") && !strings.Contains(out, "required") {
		t.Logf("output: %s", out)
	}
}

func TestIncomingCLIInvalidID(t *testing.T) {
	bin := buildBinary(t)
	store := filepath.Join(t.TempDir(), "s.json")
	out, exit := runCLI(t, bin, "-store", store, "-cmd", "submit", "-id", "bad/id", "-content", "c", "-by", "op")
	if exit == 0 {
		t.Error("incoming: CLI accepted invalid ID")
	}
	if !strings.Contains(strings.ToLower(out), "invalid") && !strings.Contains(strings.ToLower(out), "failed") {
		t.Logf("output: %s", out)
	}
}

func TestIncomingCLILargeContent(t *testing.T) {
	bin := buildBinary(t)
	store := filepath.Join(t.TempDir(), "s.json")
	// Large but under typical OS argument limit; still exercises validation path.
	// Finding: content > ~1-2 MiB via flag is rejected by the OS (argument list too long) before the binary runs.
	large := strings.Repeat("A", 100000)
	out, exit := runCLI(t, bin, "-store", store, "-cmd", "submit", "-id", "large", "-content", large, "-by", "op")
	if exit != 0 {
		t.Errorf("incoming: large-but-valid content rejected: %s", out)
	}
}

func TestIncomingCLIVerifyMissingBlock(t *testing.T) {
	bin := buildBinary(t)
	store := filepath.Join(t.TempDir(), "s.json")
	// First submit a valid entry
	_, exit := runCLI(t, bin, "-store", store, "-cmd", "submit", "-id", "v1", "-content", "item", "-by", "op")
	if exit != 0 {
		t.Fatal("setup submit failed")
	}
	// Attempt verify without required fields
	out, exit := runCLI(t, bin, "-store", store, "-cmd", "verify", "-id", "v1", "-by", "auth", "-status", "Verified")
	if exit == 0 {
		t.Error("incoming: verify without complete block succeeded")
	}
	if !strings.Contains(strings.ToLower(out), "failed") && !strings.Contains(strings.ToLower(out), "incomplete") && !strings.Contains(strings.ToLower(out), "required") {
		t.Logf("output: %s", out)
	}
}

func TestIncomingExternalMalformedStore(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	store := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(store, []byte("not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	out, exit := runCLI(t, bin, "-store", store, "-cmd", "view", "-id", "any")
	if exit == 0 {
		t.Error("incoming: CLI accepted malformed external store file")
	}
	if !strings.Contains(strings.ToLower(out), "error") && !strings.Contains(strings.ToLower(out), "failed") {
		t.Logf("output: %s", out)
	}
}

func TestIncomingExternalEmptyStore(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	store := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(store, []byte(""), 0600); err != nil {
		t.Fatal(err)
	}
	out, exit := runCLI(t, bin, "-store", store, "-cmd", "view", "-id", "any")
	if exit == 0 {
		t.Error("incoming: CLI accepted empty external store file")
	}
	_ = out
}
