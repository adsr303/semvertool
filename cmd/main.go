package main

import (
	"bufio"
	"flag"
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

func usageAndExit(code int) {
	fmt.Fprintln(os.Stderr, "Usage: semvertool <command> [options] <args>")
	os.Exit(code)
}

func normalizeInput(s string) string {
	if stripPref && strings.HasPrefix(s, versionMod) {
		return s[len(versionMod):]
	}
	if addPref && !strings.HasPrefix(s, versionMod) {
		return versionMod + s
	}
	return s
}

func printHelp() {
	fmt.Println("semvertool — compare, validate, increment, and sort semantic versions")
	fmt.Println()
	fmt.Println("Usage: semvertool [options] <command> [args]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  eq ne lt le gt ge    compare two versions")
	fmt.Println("  valid                validate one or more versions")
	fmt.Println("  inc                  increment a version (--major, --minor, --patch)")
	fmt.Println("  sort                 sort versions (stdin or args)")
	fmt.Println()
	fmt.Println("Global options:")
	fmt.Println("  -q, --quiet          suppress non-result output")
	fmt.Println("  --strip-prefix       strip 'v' prefix when parsing/printing")
	fmt.Println("  --add-prefix         add 'v' prefix when printing")
	fmt.Println("  -h, --help           show this help message")
}

func parseGlobalFlags(args []string) []string {
	rest := []string{}
	i := 0
	for i < len(args) {
		s := args[i]
		switch s {
		case "-q", "--quiet":
			quiet = true
			i++
		case "--strip-prefix":
			stripPref = true
			i++
		case "--add-prefix":
			addPref = true
			i++
		case "-h", "--help":
			printHelp()
			os.Exit(0)
		default:
			rest = append(rest, args[i:]...)
			return rest
		}
	}
	return rest
}

func compareCmd(op string, args []string) int {
	if len(args) != 2 {
		if !quiet {
			fmt.Fprintln(os.Stderr, "compare: require two version arguments")
		}
		return 2
	}
	v1s := normalizeInput(args[0])
	v2s := normalizeInput(args[1])
	v1, err := semver.Parse(v1s)
	if err != nil {
		if !quiet {
			fmt.Fprintln(os.Stderr, "invalid semver:", args[0])
		}
		return 3
	}
	v2, err := semver.Parse(v2s)
	if err != nil {
		if !quiet {
			fmt.Fprintln(os.Stderr, "invalid semver:", args[1])
		}
		return 3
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
		return 2
	}
	if ok {
		return 0
	}
	return 1
}

func validCmd(args []string) int {
	if len(args) < 1 {
		if !quiet {
			fmt.Fprintln(os.Stderr, "valid: require at least one version")
		}
		return 2
	}
	for _, s := range args {
		s = normalizeInput(s)
		if _, err := semver.Parse(s); err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "invalid semver:", s)
			}
			return 1
		}
	}
	return 0
}

func incCmd(args []string) int {
	fs := flag.NewFlagSet("inc", flag.ContinueOnError)
	patch := fs.Bool("patch", false, "increment patch (default)")
	minor := fs.Bool("minor", false, "increment minor")
	major := fs.Bool("major", false, "increment major")
	_ = fs.Parse(args)
	rest := fs.Args()
	if len(rest) != 1 {
		if !quiet {
			fmt.Fprintln(os.Stderr, "inc: require a single version argument")
		}
		return 2
	}
	if (*patch && *minor) || (*patch && *major) || (*minor && *major) {
		if !quiet {
			fmt.Fprintln(os.Stderr, "inc: flags --patch, --minor and --major are mutually exclusive")
		}
		return 2
	}
	// default to patch if none set
	if !*patch && !*minor && !*major {
		*patch = true
	}
	vstr := normalizeInput(rest[0])
	v, err := semver.Parse(vstr)
	if err != nil {
		if !quiet {
			fmt.Fprintln(os.Stderr, "invalid semver:", vstr)
		}
		return 3
	}
	if *major {
		v.IncMajor()
	}
	if *minor {
		v.IncMinor()
	}
	if *patch {
		v.IncPatch()
	}
	out := v.String()
	if stripPref && strings.HasPrefix(out, versionMod) {
		out = out[len(versionMod):]
	}
	if addPref && !strings.HasPrefix(out, versionMod) {
		out = versionMod + out
	}
	fmt.Println(out)
	return 0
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
			return 2
		}
		s := bufio.NewScanner(os.Stdin)
		for s.Scan() {
			vals = append(vals, s.Text())
		}
		if err := s.Err(); err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "reading stdin:", err)
			}
			return 1
		}
	}
	vers := make([]*semver.Version, 0, len(vals))
	for _, vs := range vals {
		s := normalizeInput(vs)
		v, err := semver.Parse(s)
		if err != nil {
			if !quiet {
				fmt.Fprintln(os.Stderr, "invalid semver:", vs)
			}
			return 3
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
	return 0
}

func main() {
	root := &cobra.Command{
		Use:   "semvertool",
		Short: "compare, validate, increment, and sort semantic versions",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	// persistent/global flags
	root.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-result output")
	root.PersistentFlags().BoolVar(&stripPref, "strip-prefix", false, "strip 'v' prefix when parsing/printing")
	root.PersistentFlags().BoolVar(&addPref, "add-prefix", false, "add 'v' prefix when printing")

	// compare ops
	for _, op := range []string{"eq", "ne", "lt", "le", "gt", "ge"} {
		op := op
		c := &cobra.Command{
			Use:   op + " <v1> <v2>",
			Short: "compare two versions",
			Args:  cobra.ExactArgs(2),
			Run: func(cmd *cobra.Command, args []string) {
				if stripPref && addPref {
					if !quiet {
						fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
					}
					os.Exit(2)
				}
				code := compareCmd(op, args)
				os.Exit(code)
			},
		}
		root.AddCommand(c)
	}

	// valid command
	root.AddCommand(&cobra.Command{
		Use:   "valid <versions...>",
		Short: "validate one or more versions",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
				}
				os.Exit(2)
			}
			os.Exit(validCmd(args))
		},
	})

	// inc command
	incCmdCobra := &cobra.Command{
		Use:   "inc [--patch|--minor|--major] <version>",
		Short: "increment a version",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
				}
				os.Exit(2)
			}
			os.Exit(incCmd(args))
		},
	}
	// inc flags are handled by the existing incCmd's flag parsing, so no flags here
	root.AddCommand(incCmdCobra)

	// sort command
	root.AddCommand(&cobra.Command{
		Use:   "sort [versions...]",
		Short: "sort versions (stdin or args)",
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
				}
				os.Exit(2)
			}
			os.Exit(sortCmd(args))
		},
	})

	if err := root.Execute(); err != nil {
		// cobra already prints errors; map to exit code 2
		os.Exit(2)
	}
}
