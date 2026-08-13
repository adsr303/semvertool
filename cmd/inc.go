package main

import (
	"os"

	"github.com/spf13/cobra"
)

func registerIncCommand(root *cobra.Command) {
	inc := &cobra.Command{
		Use:     "inc [--patch|--minor|--major] <version>",
		Short:   "increment a version",
		Long:    "Increment a semantic version. Flags are mutually exclusive; defaults to --patch when omitted.",
		Example: "inc --patch 1.2.3  # prints 1.2.4\ninc --major 1.2.3  # prints 2.0.0",
		Args:    cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					// print via incCmd behavior
				}
				os.Exit(ExitBadArgs)
			}
			// reconstruct args for existing incCmd which uses flag.NewFlagSet
			patchFlag, _ := cmd.Flags().GetBool("patch")
			minorFlag, _ := cmd.Flags().GetBool("minor")
			majorFlag, _ := cmd.Flags().GetBool("major")
			incArgs := []string{}
			if patchFlag {
				incArgs = append(incArgs, "--patch")
			}
			if minorFlag {
				incArgs = append(incArgs, "--minor")
			}
			if majorFlag {
				incArgs = append(incArgs, "--major")
			}
			// default to patch if none set
			if !patchFlag && !minorFlag && !majorFlag {
				incArgs = append(incArgs, "--patch")
			}
			incArgs = append(incArgs, args[0])
			os.Exit(incCmd(incArgs))
		},
	}
	inc.Flags().Bool("patch", false, "increment patch (default)")
	inc.Flags().Bool("minor", false, "increment minor")
	inc.Flags().Bool("major", false, "increment major")
	root.AddCommand(inc)
}
