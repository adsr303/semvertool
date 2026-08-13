package main

import (
	"fmt"
	"strings"

	"github.com/adsr303/semvertool/internal/semver"
	"github.com/spf13/cobra"
)

func registerIncCommand(root *cobra.Command) {
	inc := &cobra.Command{
		Use:     "inc [--patch|--minor|--major] <version>",
		Short:   "increment a version",
		Long:    "Increment a semantic version. Flags are mutually exclusive; defaults to --patch when omitted.",
		Example: "inc --patch 1.2.3  # prints 1.2.4\ninc --major 1.2.3  # prints 2.0.0",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// validate conflicting global flags
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(cmd.ErrOrStderr(), "inc: --strip-prefix and --add-prefix cannot both be set")
				}
				return exitError{ExitBadArgs}
			}

			patchFlag, _ := cmd.Flags().GetBool("patch")
			minorFlag, _ := cmd.Flags().GetBool("minor")
			majorFlag, _ := cmd.Flags().GetBool("major")

			if (patchFlag && minorFlag) || (patchFlag && majorFlag) || (minorFlag && majorFlag) {
				if !quiet {
					fmt.Fprintln(cmd.ErrOrStderr(), "inc: flags --patch, --minor and --major are mutually exclusive")
				}
				return exitError{ExitBadArgs}
			}
			// default to patch if none set
			if !patchFlag && !minorFlag && !majorFlag {
				patchFlag = true
			}

			vstr := normalizeInput(args[0])
			v, err := semver.Parse(vstr)
			if err != nil {
				if !quiet {
					fmt.Fprintln(cmd.ErrOrStderr(), "invalid semver:", vstr)
				}
				return exitError{ExitInvalidSemver}
			}

			if majorFlag {
				v.IncMajor()
			}
			if minorFlag {
				v.IncMinor()
			}
			if patchFlag {
				v.IncPatch()
			}

			out := v.String()
			if stripPref && strings.HasPrefix(out, versionMod) {
				out = out[len(versionMod):]
			}
			if addPref && !strings.HasPrefix(out, versionMod) {
				out = versionMod + out
			}
			fmt.Fprintln(cmd.OutOrStdout(), out)
			return nil
		},
	}

	inc.Flags().Bool("patch", false, "increment patch (default)")
	inc.Flags().Bool("minor", false, "increment minor")
	inc.Flags().Bool("major", false, "increment major")
	root.AddCommand(inc)
}
