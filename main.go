package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/adsr303/semvertool/internal/semver"
	"github.com/alecthomas/kong"
)

var (
	quiet     bool
	stripPref bool
	addPref   bool
)

const versionMod = "v"

func normalizeInput(s string) string {
	if stripPref && strings.HasPrefix(s, versionMod) {
		return s[len(versionMod):]
	}
	if addPref && !strings.HasPrefix(s, versionMod) {
		return versionMod + s
	}
	return s
}

func compareCmd(op string, args []string) int {
	if len(args) != 2 {
		if !quiet {
			fmt.Fprintln(os.Stderr, "compare: require two version arguments")
		}
		return ExitBadArgs
	}
	v1s := normalizeInput(args[0])
	v2s := normalizeInput(args[1])
	v1, err := semver.Parse(v1s)
	if err != nil {
		if !quiet {
			fmt.Fprintln(os.Stderr, "compare: invalid semver:", args[0])
		}
		return ExitInvalidSemver
	}
	v2, err := semver.Parse(v2s)
	if err != nil {
		if !quiet {
			fmt.Fprintln(os.Stderr, "compare: invalid semver:", args[1])
		}
		return ExitInvalidSemver
	}
	cmp := v1.Compare(v2)
	var ok bool
	switch op {
	case "eq":
		ok = cmp == 0
	case "ne":
		ok = cmp != 0
	case "lt":
		ok = cmp < 0
	case "le":
		ok = cmp <= 0
	case "gt":
		ok = cmp > 0
	case "ge":
		ok = cmp >= 0
	default:
		if !quiet {
			fmt.Fprintln(os.Stderr, "unknown compare op")
		}
		return ExitBadArgs
	}
	if ok {
		return ExitOK
	}
	return ExitFalse
}

func validCmd(args []string) int {
	if len(args) < 1 {
		if !quiet {
			fmt.Fprintln(os.Stderr, "valid: require at least one version")
		}
		return ExitBadArgs
	}
	for _, s := range args {
		s = normalizeInput(s)
		if _, err := semver.Parse(s); err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "valid: invalid semver:", s)
			}
			return ExitFalse
		}
	}
	return ExitOK
}

func sortCmd(args []string) int {
	vals := []string{}
	if len(args) > 0 {
		vals = args
	} else {
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			if !quiet {
				fmt.Fprintln(os.Stderr, "sort: no args and no stdin provided")
			}
			return ExitBadArgs
		}
		s := bufio.NewScanner(os.Stdin)
		for s.Scan() {
			vals = append(vals, s.Text())
		}
		if err := s.Err(); err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "sort: reading stdin:", err)
			}
			return ExitFalse
		}
	}
	vers := make([]*semver.Version, 0, len(vals))
	for _, vs := range vals {
		s := normalizeInput(vs)
		v, err := semver.Parse(s)
		if err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "sort: invalid semver:", vs)
			}
			return ExitInvalidSemver
		}
		vers = append(vers, v)
	}
	semver.Sort(vers)
	for _, v := range vers {
		out := v.String()
		if stripPref && strings.HasPrefix(out, versionMod) {
			out = out[len(versionMod):]
		}
		if addPref && !strings.HasPrefix(out, versionMod) {
			out = versionMod + out
		}
		fmt.Println(out)
	}
	return ExitOK
}

// CLI definitions for kong
type CLI struct {
	Quiet       bool     `short:"q" help:"suppress non-result output"`
	StripPrefix bool     `name:"strip-prefix" help:"strip 'v' prefix when parsing/printing"`
	AddPrefix   bool     `name:"add-prefix" help:"add 'v' prefix when printing"`
	Eq          EqCmd    `cmd:"" help:"compare two versions (eq)"`
	Ne          NeCmd    `cmd:"" help:"compare two versions (ne)"`
	Lt          LtCmd    `cmd:"" help:"compare two versions (lt)"`
	Le          LeCmd    `cmd:"" help:"compare two versions (le)"`
	Gt          GtCmd    `cmd:"" help:"compare two versions (gt)"`
	Ge          GeCmd    `cmd:"" help:"compare two versions (ge)"`
	Valid       ValidCmd `cmd:"" help:"validate one or more versions"`
	Inc         IncCmd   `cmd:"" help:"increment a version"`
	Sort        SortCmd  `cmd:"" help:"sort versions (stdin or args)"`
}

// individual compare subcommands
type EqCmd struct {
	Args []string `arg:"" name:"versions" help:"v1 v2"`
}

func (c *EqCmd) Run() error { return exitError{compareCmd("eq", c.Args)} }

type NeCmd struct {
	Args []string `arg:"" name:"versions" help:"v1 v2"`
}

func (c *NeCmd) Run() error { return exitError{compareCmd("ne", c.Args)} }

type LtCmd struct {
	Args []string `arg:"" name:"versions" help:"v1 v2"`
}

func (c *LtCmd) Run() error { return exitError{compareCmd("lt", c.Args)} }

type LeCmd struct {
	Args []string `arg:"" name:"versions" help:"v1 v2"`
}

func (c *LeCmd) Run() error { return exitError{compareCmd("le", c.Args)} }

type GtCmd struct {
	Args []string `arg:"" name:"versions" help:"v1 v2"`
}

func (c *GtCmd) Run() error { return exitError{compareCmd("gt", c.Args)} }

type GeCmd struct {
	Args []string `arg:"" name:"versions" help:"v1 v2"`
}

func (c *GeCmd) Run() error { return exitError{compareCmd("ge", c.Args)} }

// valid command
type ValidCmd struct {
	Args []string `arg:"" name:"versions" help:"versions to validate"`
}

func (v *ValidCmd) Run() error { return exitError{validCmd(v.Args)} }

// inc command
type IncCmd struct {
	Patch bool   `name:"patch" help:"increment patch (default)"`
	Minor bool   `name:"minor" help:"increment minor"`
	Major bool   `name:"major" help:"increment major"`
	Arg   string `arg:"" name:"version" required:""`
}

func (i *IncCmd) Run() error {
	// copy global flags
	// (package vars are set by caller before Run)
	if (i.Patch && i.Minor) || (i.Patch && i.Major) || (i.Minor && i.Major) {
		if !quiet {
			fmt.Fprintln(os.Stderr, "inc: flags --patch, --minor and --major are mutually exclusive")
		}
		return exitError{ExitBadArgs}
	}
	// default to patch if none set
	if !i.Patch && !i.Minor && !i.Major {
		i.Patch = true
	}

	vstr := normalizeInput(i.Arg)
	v, err := semver.Parse(vstr)
	if err != nil {
		if !quiet {
			fmt.Fprintln(os.Stderr, "invalid semver:", vstr)
		}
		return exitError{ExitInvalidSemver}
	}
	if i.Major {
		v.IncMajor()
	}
	if i.Minor {
		v.IncMinor()
	}
	if i.Patch {
		v.IncPatch()
	}
	out := v.String()
	if stripPref && strings.HasPrefix(out, versionMod) {
		out = out[len(versionMod):]
	}
	if addPref && !strings.HasPrefix(out, versionMod) {
		out = versionMod + out
	}
	fmt.Fprintln(os.Stdout, out)
	return nil
}

// sort command
type SortCmd struct {
	Args []string `arg:"" name:"versions" optional:"" help:"versions to sort"`
}

func (s *SortCmd) Run() error {
	vals := []string{}
	if len(s.Args) > 0 {
		vals = s.Args
	} else {
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			if !quiet {
				fmt.Fprintln(os.Stderr, "sort: no args and no stdin provided")
			}
			return exitError{ExitBadArgs}
		}
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			vals = append(vals, sc.Text())
		}
		if err := sc.Err(); err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "sort: reading stdin:", err)
			}
			return exitError{ExitFalse}
		}
	}
	vers := make([]*semver.Version, 0, len(vals))
	for _, vs := range vals {
		sv := normalizeInput(vs)
		v, err := semver.Parse(sv)
		if err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "sort: invalid semver:", vs)
			}
			return exitError{ExitInvalidSemver}
		}
		vers = append(vers, v)
	}
	semver.Sort(vers)
	for _, v := range vers {
		out := v.String()
		if stripPref && strings.HasPrefix(out, versionMod) {
			out = out[len(versionMod):]
		}
		if addPref && !strings.HasPrefix(out, versionMod) {
			out = versionMod + out
		}
		fmt.Fprintln(os.Stdout, out)
	}
	return nil
}

// execute builds and runs the kong parser for given args and returns an exit code
func execute(args []string) int {
	var cli CLI
	parser, err := kong.New(&cli, kong.Name("semvertool"), kong.Description("compare, validate, increment, and sort semantic versions"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error creating CLI:", err)
		return ExitBadArgs
	}
	ctx, err := parser.Parse(args)
	if err != nil {
		// show parser error
		fmt.Fprintln(os.Stderr, err)
		return ExitBadArgs
	}
	// copy global flags into package vars for existing helper functions
	quiet = cli.Quiet
	stripPref = cli.StripPrefix
	addPref = cli.AddPrefix
	if stripPref && addPref {
		if !quiet {
			fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
		}
		return ExitBadArgs
	}
	if err := ctx.Run(); err != nil {
		// kong may wrap returned errors; use errors.As to detect our exitError
		if ee, ok := errors.AsType[exitError](err); ok {
			return ee.code
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		return ExitBadArgs
	}
	return ExitOK
}

func main() {
	os.Exit(execute(os.Args[1:]))
}

// exitError allows RunE to signal an integer exit code without exiting the process
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit %d", e.code) }
