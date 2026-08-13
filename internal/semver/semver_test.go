package semver

import "testing"

func TestParseAndCompare(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.3", "1.2.4", -1},
		{"1.3.0", "1.2.9", 1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"1.0.0-alpha.beta", "1.0.0-beta", -1},
		{"1.0.0-beta", "1.0.0-beta.2", -1},
		{"1.0.0-beta.11", "1.0.0-rc.1", -1},
		{"1.0.0-rc.1", "1.0.0", -1},
	}
	for _, tt := range tests {
		a, err := Parse(tt.a)
		if err != nil {
			t.Fatalf("Parse(%s) error: %v", tt.a, err)
		}
		b, err := Parse(tt.b)
		if err != nil {
			t.Fatalf("Parse(%s) error: %v", tt.b, err)
		}
		if got := a.Compare(b); got != tt.want {
			t.Fatalf("Compare(%s,%s) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestInc(t *testing.T) {
	v, _ := Parse("1.2.3")
	v.IncPatch()
	if v.String() != "1.2.4" {
		t.Fatalf("patch inc: got %s", v.String())
	}
	v, _ = Parse("1.2.3")
	v.IncMinor()
	if v.String() != "1.3.0" {
		t.Fatalf("minor inc: got %s", v.String())
	}
	v, _ = Parse("1.2.3")
	v.IncMajor()
	if v.String() != "2.0.0" {
		t.Fatalf("major inc: got %s", v.String())
	}
}
