package semver

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Version represents a parsed semantic version
type Version struct {
	Major int
	Minor int
	Patch int
	Pre   []string // prerelease identifiers
	Build string   // build metadata (optional)
}

func parseInt(s string) (int, error) {
	return strconv.Atoi(s)
}

// Parse parses a semver string (optionally with v prefix) into a Version
func Parse(s string) (*Version, error) {
	if s == "" {
		return nil, errors.New("empty version")
	}
	// strip leading v if present for parsing
	if strings.HasPrefix(s, "v") || strings.HasPrefix(s, "V") {
		s = s[1:]
	}
	var build string
	if i := strings.Index(s, "+"); i >= 0 {
		build = s[i+1:]
		s = s[:i]
	}
	var pre []string
	if i := strings.Index(s, "-"); i >= 0 {
		pre = strings.Split(s[i+1:], ".")
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("version must have major.minor.patch: %s", s)
	}
	maj, err := parseInt(parts[0])
	if err != nil || maj < 0 {
		return nil, fmt.Errorf("invalid major: %s", parts[0])
	}
	min, err := parseInt(parts[1])
	if err != nil || min < 0 {
		return nil, fmt.Errorf("invalid minor: %s", parts[1])
	}
	pat, err := parseInt(parts[2])
	if err != nil || pat < 0 {
		return nil, fmt.Errorf("invalid patch: %s", parts[2])
	}
	v := &Version{Major: maj, Minor: min, Patch: pat, Pre: pre, Build: build}
	return v, nil
}

// String formats the version back to a string (without a v prefix)
func (v *Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		s = s + "-" + strings.Join(v.Pre, ".")
	}
	if v.Build != "" {
		s = s + "+" + v.Build
	}
	return s
}

// comparePre compares prerelease slices according to semver precedence rules
// returns -1 if a < b, 0 if equal, 1 if a > b
func comparePre(a, b []string) int {
	// per semver: absence of prerelease => higher precedence than presence
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	if len(a) == 0 {
		return 1
	}
	if len(b) == 0 {
		return -1
	}
	for i := 0; i < len(a) && i < len(b); i++ {
		aid := a[i]
		bid := b[i]
		aNum, aErr := strconv.Atoi(aid)
		bNum, bErr := strconv.Atoi(bid)
		if aErr == nil && bErr == nil {
			if aNum < bNum {
				return -1
			}
			if aNum > bNum {
				return 1
			}
			continue
		}
		if aErr == nil && bErr != nil { // numeric has lower precedence than non-numeric
			return -1
		}
		if aErr != nil && bErr == nil {
			return 1
		}
		// both non-numeric: lexicographic
		if aid < bid {
			return -1
		}
		if aid > bid {
			return 1
		}
	}
	// all equal up to min length; shorter has lower precedence
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

// Compare returns -1 if v < other, 0 if equal, 1 if v > other
func (v *Version) Compare(other *Version) int {
	if v.Major != other.Major {
		if v.Major < other.Major {
			return -1
		}
		return 1
	}
	if v.Minor != other.Minor {
		if v.Minor < other.Minor {
			return -1
		}
		return 1
	}
	if v.Patch != other.Patch {
		if v.Patch < other.Patch {
			return -1
		}
		return 1
	}
	// now compare prerelease
	return comparePre(v.Pre, other.Pre)
}

// IncPatch increments patch and clears prerelease/build
func (v *Version) IncPatch() {
	v.Patch++
	v.Pre = nil
	v.Build = ""
}

// IncMinor increments minor, resets patch, clears prerelease/build
func (v *Version) IncMinor() {
	v.Minor++
	v.Patch = 0
	v.Pre = nil
	v.Build = ""
}

// IncMajor increments major, resets minor/patch, clears prerelease/build
func (v *Version) IncMajor() {
	v.Major++
	v.Minor = 0
	v.Patch = 0
	v.Pre = nil
	v.Build = ""
}

// Sort sorts slice of versions in ascending order
func Sort(vers []*Version) {
	sort.Slice(vers, func(i, j int) bool {
		return vers[i].Compare(vers[j]) < 0
	})
}
