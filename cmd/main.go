package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/adsr303/semvertool/internal/semver"
	"github.com/spf13/cobra"
)

var (
	quiet      bool
	stripPref  bool
	addPref    bool
	versionMod = "v"
)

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

func main() {
	root := &cobra.Command{
		Use:   "semvertool",
		Short: "compare, validate, increment, and sort semantic versions",
		// suppress cobra printing errors and usage; exit handling is done by returning exitError
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(cmd.ErrOrStderr(), "--strip-prefix and --add-prefix are mutually exclusive")
				}
				return exitError{ExitBadArgs}
			}
			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	// persistent/global flags
	root.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-result output")
	root.PersistentFlags().BoolVar(&stripPref, "strip-prefix", false, "strip 'v' prefix when parsing/printing")
	root.PersistentFlags().BoolVar(&addPref, "add-prefix", false, "add 'v' prefix when printing")

	// register subcommands from separate files
	registerCompareCommands(root)
	registerValidCommand(root)
	registerIncCommand(root)
	registerSortCommand(root)

	if err := root.Execute(); err != nil {
		// if command returned an exitError, honor its code
		if ee, ok := err.(exitError); ok {
			os.Exit(ee.code)
		}
		// Print other errors and show usage so callers see why the command failed
		fmt.Fprintln(os.Stderr, "Error:", err)
		// show command usage/help
		_ = root.Usage()
		os.Exit(ExitBadArgs)
	}
}

// exitError allows RunE to signal an integer exit code without exiting the process
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit %d", e.code) }
