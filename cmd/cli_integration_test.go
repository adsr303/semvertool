package main

import (
	"os"
	"strings"
	"testing"
)

func TestCompareOperators_PositiveAndNegative(t *testing.T) {
	tests := []struct {
		op       string
		v1       string
		v2       string
		expected int
	}{
		{"eq", "1.2.3", "1.2.3", ExitOK},
		{"eq", "1.2.3", "1.2.4", ExitFalse},
		{"ne", "1.2.3", "1.2.4", ExitOK},
		{"ne", "1.2.3", "1.2.3", ExitFalse},
		{"lt", "1.2.3", "1.2.4", ExitOK},
		{"lt", "1.2.3", "1.2.3", ExitFalse},
		{"le", "1.2.3", "1.2.3", ExitOK},
		{"le", "1.2.4", "1.2.3", ExitFalse},
		{"gt", "2.0.0", "1.9.9", ExitOK},
		{"gt", "1.2.3", "1.2.3", ExitFalse},
		{"ge", "1.2.3", "1.2.3", ExitOK},
		{"ge", "1.2.3", "2.0.0", ExitFalse},
	}

	for _, tt := range tests {
		if code := runRoot([]string{tt.op, tt.v1, tt.v2}); code != tt.expected {
			t.Fatalf("op %s %s %s: expected %d got %d", tt.op, tt.v1, tt.v2, tt.expected, code)
		}
	}

	// invalid semver
	if code := runRoot([]string{"eq", "1.2", "1.2.3"}); code != ExitInvalidSemver {
		t.Fatalf("expected invalid semver exit for malformed input, got %d", code)
	}

	// missing args
	if code := runRoot([]string{"eq", "1.2.3"}); code == ExitOK {
		t.Fatalf("expected non-zero exit for missing args, got 0")
	}
}

func TestValid_PositiveAndNegative(t *testing.T) {
	if code := runRoot([]string{"valid", "1.2.3", "v2.0.0"}); code != ExitOK {
		t.Fatalf("valid positive failed: %d", code)
	}
	if code := runRoot([]string{"valid", "1.2"}); code != ExitFalse {
		t.Fatalf("valid negative failed: %d", code)
	}
	// missing args -> parser error -> bad args
	if code := runRoot([]string{"valid"}); code != ExitBadArgs {
		t.Fatalf("valid missing args expected %d got %d", ExitBadArgs, code)
	}
}

func TestInc_PositiveAndNegative(t *testing.T) {
	// default patch
	out := captureStdout(func() {
		if code := runRoot([]string{"inc", "1.2.3"}); code != ExitOK {
			t.Fatalf("inc default failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.2.4" {
		t.Fatalf("inc default output unexpected: %s", out)
	}

	// explicit flags
	out = captureStdout(func() {
		if code := runRoot([]string{"inc", "--minor", "1.2.3"}); code != ExitOK {
			t.Fatalf("inc minor failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.3.0" {
		t.Fatalf("inc minor output unexpected: %s", out)
	}

	out = captureStdout(func() {
		if code := runRoot([]string{"inc", "--major", "1.2.3"}); code != ExitOK {
			t.Fatalf("inc major failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "2.0.0" {
		t.Fatalf("inc major output unexpected: %s", out)
	}

	// mutual exclusion
	if code := runRoot([]string{"inc", "--patch", "--minor", "1.2.3"}); code != ExitBadArgs {
		t.Fatalf("inc mutual exclusion expected %d got %d", ExitBadArgs, code)
	}

	// invalid semver
	if code := runRoot([]string{"inc", "not-a-version"}); code != ExitInvalidSemver {
		t.Fatalf("inc invalid semver expected %d got %d", ExitInvalidSemver, code)
	}
}

func TestSort_PositiveAndNegative(t *testing.T) {
	out := captureStdout(func() {
		if code := runRoot([]string{"sort", "2.0.0", "1.0.0", "1.2.0"}); code != ExitOK {
			t.Fatalf("sort args failed: %d", code)
		}
	})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != "1.0.0" || lines[1] != "1.2.0" || lines[2] != "2.0.0" {
		t.Fatalf("sort args output unexpected: %v", lines)
	}

	// stdin case
	oldStdin := os.Stdin
	r, w, _ := os.Pipe()
	w.WriteString("2.0.0\n1.0.0\n1.2.0\n")
	w.Close()
	os.Stdin = r
	out = captureStdout(func() {
		if code := runRoot([]string{"sort"}); code != ExitOK {
			t.Fatalf("sort stdin failed: %d", code)
		}
	})
	os.Stdin = oldStdin
	lines = strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != "1.0.0" || lines[1] != "1.2.0" || lines[2] != "2.0.0" {
		t.Fatalf("sort stdin output unexpected: %v", lines)
	}

	// invalid semver in args
	if code := runRoot([]string{"sort", "1.2", "1.0.0"}); code != ExitInvalidSemver {
		t.Fatalf("sort invalid semver expected %d got %d", ExitInvalidSemver, code)
	}
}

func TestPrefixFlagsAffectOutput_PositiveAndNegative(t *testing.T) {
	out := captureStdout(func() {
		if code := runRoot([]string{"--add-prefix", "inc", "1.2.3"}); code != ExitOK {
			t.Fatalf("inc add-prefix failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "v1.2.4" {
		t.Fatalf("add-prefix output unexpected: %s", out)
	}

	out = captureStdout(func() {
		if code := runRoot([]string{"--strip-prefix", "inc", "--patch", "v1.2.3"}); code != ExitOK {
			t.Fatalf("inc strip-prefix failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.2.4" {
		t.Fatalf("strip-prefix output unexpected: %s", out)
	}
}
