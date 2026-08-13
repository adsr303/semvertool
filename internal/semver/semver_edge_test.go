package semver

import "testing"

func TestBuildMetadataIgnoredInPrecedence(t *testing.T) {
	a, err := Parse("1.0.0+build.1")
	if err != nil {
		t.Fatalf("parse a: %v", err)
	}
	b, err := Parse("1.0.0+build.2")
	if err != nil {
		t.Fatalf("parse b: %v", err)
	}
	if a.Compare(b) != 0 {
		t.Fatalf("build metadata should not affect precedence: got %d", a.Compare(b))
	}
}

func TestInvalidFormats(t *testing.T) {
	invalid := []string{"", "1", "1.0", "a.b.c", "1.-1.0"}
	for _, s := range invalid {
		if _, err := Parse(s); err == nil {
			t.Fatalf("expected Parse(%q) to fail", s)
		}
	}
}
