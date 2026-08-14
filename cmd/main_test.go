package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func captureStdout(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	f()
	w.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r)
	os.Stdout = old
	return buf.String()
}

// runRoot executes the CLI root with provided args and returns the integer exit code
func runRoot(args []string) int {
	root := &cobra.Command{
		Use:   "semvertool",
		Short: "compare, validate, increment, and sort semantic versions",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	root.PersistentFlags().BoolVarP(&quiet, "quiet", "q", quiet, "suppress non-result output")
	root.PersistentFlags().BoolVar(&stripPref, "strip-prefix", stripPref, "strip 'v' prefix when parsing/printing")
	root.PersistentFlags().BoolVar(&addPref, "add-prefix", addPref, "add 'v' prefix when printing")

	registerCompareCommands(root)
	registerValidCommand(root)
	registerIncCommand(root)
	registerSortCommand(root)

	root.SetArgs(args)
	err := root.Execute()
	// reset package-level flag vars so tests do not leak settings between runs
	quiet = false
	stripPref = false
	addPref = false
	if err == nil {
		return ExitOK
	}
	if ee, ok := err.(exitError); ok {
		return ee.code
	}
	return ExitBadArgs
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
	out := captureStdout(func() {
		if code := runRoot([]string{"inc", "--patch", "1.2.3"}); code != 0 {
			t.Fatalf("inc patch failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.2.4" {
		t.Fatalf("inc patch output: %s", out)
	}
	out = captureStdout(func() {
		if code := runRoot([]string{"inc", "--minor", "1.2.3"}); code != 0 {
			t.Fatalf("inc minor failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.3.0" {
		t.Fatalf("inc minor output: %s", out)
	}
	out = captureStdout(func() {
		if code := runRoot([]string{"inc", "--major", "1.2.3"}); code != 0 {
			t.Fatalf("inc major failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "2.0.0" {
		t.Fatalf("inc major output: %s", out)
	}
}

func TestSortCommand(t *testing.T) {
	out := captureStdout(func() {
		if code := sortCmd([]string{"2.0.0", "1.0.0", "1.2.0"}); code != 0 {
			t.Fatalf("sort failed: %d", code)
		}
	})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != "1.0.0" || lines[1] != "1.2.0" || lines[2] != "2.0.0" {
		t.Fatalf("sort output unexpected: %v", lines)
	}
}

func TestPrefixFlagsAffectOutput(t *testing.T) {
	// test add-prefix by passing the global flag via args
	out := captureStdout(func() {
		if code := runRoot([]string{"--add-prefix", "inc", "--patch", "1.2.3"}); code != 0 {
			t.Fatalf("inc with add-prefix failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "v1.2.4" {
		t.Fatalf("add-prefix output: %s", out)
	}
	// test strip-prefix on output by passing the flag and using a v-prefixed input
	out = captureStdout(func() {
		if code := runRoot([]string{"--strip-prefix", "inc", "--patch", "v1.2.3"}); code != 0 {
			t.Fatalf("inc with strip-prefix failed: %d", code)
		}
	})
	if strings.TrimSpace(out) != "1.2.4" {
		t.Fatalf("strip-prefix output: %s", out)
	}
}
