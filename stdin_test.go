package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func captureStdoutWithStdin(stdinData string, fn func()) string {
	oldOut := os.Stdout
	oldIn := os.Stdin
	r, w, _ := os.Pipe()
	os.Stdout = w
	inR, inW, _ := os.Pipe()
	inW.Write([]byte(stdinData))
	inW.Close()
	os.Stdin = inR
	fn()
	w.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r)
	os.Stdout = oldOut
	os.Stdin = oldIn
	return buf.String()
}

func TestSortReadsStdin(t *testing.T) {
	out := captureStdoutWithStdin("2.0.0\n1.0.0\n1.2.0\n", func() {
		if code := runRoot([]string{"sort"}); code != 0 {
			t.Fatalf("sort stdin failed: %d", code)
		}
	})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != "1.0.0" || lines[1] != "1.2.0" || lines[2] != "2.0.0" {
		t.Fatalf("sort stdin output unexpected: %v", lines)
	}
}

func TestCompareInvalidReturns3(t *testing.T) {
	if code := compareCmd("eq", []string{"1.2", "1.2.3"}); code != 3 {
		t.Fatalf("expected invalid semver exit 3, got %d", code)
	}
}
