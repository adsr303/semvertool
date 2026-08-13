package semver

import "testing"

func TestIncClearsPreAndBuild(t *testing.T) {
	v, err := Parse("1.2.3-alpha.1+build.5")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	v.IncPatch()
	if v.Pre != nil || v.Build != "" {
		t.Fatalf("IncPatch did not clear pre/build: pre=%v build=%s", v.Pre, v.Build)
	}
	if v.String() != "1.2.4" {
		t.Fatalf("IncPatch output wrong: %s", v.String())
	}
	v, _ = Parse("1.2.3-alpha+exp.sha.5114f85")
	v.IncMinor()
	if v.Pre != nil || v.Build != "" {
		t.Fatalf("IncMinor did not clear pre/build")
	}
	if v.String() != "1.3.0" {
		t.Fatalf("IncMinor output wrong: %s", v.String())
	}
}

func TestParseWithVPrefix(t *testing.T) {
	v, err := Parse("v1.2.3")
	if err != nil {
		t.Fatalf("parse v prefix failed: %v", err)
	}
	if v.String() != "1.2.3" {
		t.Fatalf("parse v prefix produced %s", v.String())
	}
}
