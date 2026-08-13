package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func registerValidCommand(root *cobra.Command) {
	root.AddCommand(&cobra.Command{
		Use:     "valid <versions...>",
		Short:   "validate one or more versions",
		Long:    "Validate each supplied version string against the semver spec. Returns exit code 0 if all valid, 1 if any invalid, 2 for bad args.",
		Example: "valid 1.2.3 v2.0.0\n# Returns 0 if both are valid",
		Args:    cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
				}
				os.Exit(ExitBadArgs)
			}
			os.Exit(validCmd(args))
		},
	})
}
