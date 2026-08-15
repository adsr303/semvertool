package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func captureOutput(f func()) (string, string) {
	oldOut := os.Stdout
	oldErr := os.Stderr
	rOut, wOut, _ := os.Pipe()
	rErr, wErr, _ := os.Pipe()
	os.Stdout = wOut
	os.Stderr = wErr

	f()

	wOut.Close()
	wErr.Close()

	var bout, berr bytes.Buffer
	bout.ReadFrom(rOut)
	berr.ReadFrom(rErr)

	os.Stdout = oldOut
	os.Stderr = oldErr
	return bout.String(), berr.String()
}

// runRoot executes the CLI root with provided args and returns the integer exit code
func runRoot(args []string) int {
	// ensure package-level flags are reset before running
	quiet = false
	stripPref = false
	addPref = false
	code := execute(args)
	// reset package-level flag vars so tests do not leak settings between runs
	quiet = false
	stripPref = false
	addPref = false
	return code
}

func TestCompareCommands(t *testing.T) {
	if code := compareCmd("eq", []string{"1.2.3", "1.2.3"}); code != 0 {
		t.Fatalf("eq failed: %d", code)
	}
	if code := compareCmd("lt", []string{"1.2.3", "1.2.4"}); code != 0 {
		t.Fatalf("lt failed: %d", code)
	}
	if code := compareCmd("gt", []string{"2.0.0", "1.9.9"}); code != 0 {
		t.Fatalf("gt failed: %d", code)
	}
}

func TestValidCommand(t *testing.T) {
	if code := validCmd([]string{"1.2.3", "v2.0.0"}); code != 0 {
		t.Fatalf("valid failed: %d", code)
	}
	if code := validCmd([]string{}); code != 2 {
		t.Fatalf("valid arg check failed: %d", code)
	}
}

func TestIncCommand(t *testing.T) {
	out, err := captureOutput(func() {
		if code := runRoot([]string{"inc", "--patch", "1.2.3"}); code != 0 {
			t.Fatalf("inc patch failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.2.4" {
		t.Fatalf("inc patch output: %s", out)
	}
	if strings.TrimSpace(err) != "" {
		t.Fatalf("unexpected stderr: %s", err)
	}

	out, err = captureOutput(func() {
		if code := runRoot([]string{"inc", "--minor", "1.2.3"}); code != 0 {
			t.Fatalf("inc minor failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.3.0" {
		t.Fatalf("inc minor output: %s", out)
	}
	if strings.TrimSpace(err) != "" {
		t.Fatalf("unexpected stderr: %s", err)
	}

	out, err = captureOutput(func() {
		if code := runRoot([]string{"inc", "--major", "1.2.3"}); code != 0 {
			t.Fatalf("inc major failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "2.0.0" {
		t.Fatalf("inc major output: %s", out)
	}
	if strings.TrimSpace(err) != "" {
		t.Fatalf("unexpected stderr: %s", err)
	}
}

func TestSortCommand(t *testing.T) {
	out, err := captureOutput(func() {
		if code := runRoot([]string{"sort", "2.0.0", "1.0.0", "1.2.0"}); code != 0 {
			t.Fatalf("sort failed: %d", code)
		}
	})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != "1.0.0" || lines[1] != "1.2.0" || lines[2] != "2.0.0" {
		t.Fatalf("sort output unexpected: %v", lines)
	}
	if strings.TrimSpace(err) != "" {
		t.Fatalf("unexpected stderr: %s", err)
	}
}

func TestPrefixFlagsAffectOutput(t *testing.T) {
	// test add-prefix by passing the global flag via args
	out, err := captureOutput(func() {
		if code := runRoot([]string{"--add-prefix", "inc", "--patch", "1.2.3"}); code != 0 {
			t.Fatalf("inc with add-prefix failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "v1.2.4" {
		t.Fatalf("add-prefix output: %s", out)
	}
	if strings.TrimSpace(err) != "" {
		t.Fatalf("unexpected stderr: %s", err)
	}
	// test strip-prefix on output by passing the flag and using a v-prefixed input
	out, err = captureOutput(func() {
		if code := runRoot([]string{"--strip-prefix", "inc", "--patch", "v1.2.3"}); code != 0 {
			t.Fatalf("inc with strip-prefix failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.2.4" {
		t.Fatalf("strip-prefix output: %s", out)
	}
	if strings.TrimSpace(err) != "" {
		t.Fatalf("unexpected stderr: %s", err)
	}
}
