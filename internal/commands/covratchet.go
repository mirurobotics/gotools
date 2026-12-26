package commands

import (
	"github.com/mirurobotics/gotools/internal/services/covratchet"
	"github.com/mirurobotics/gotools/internal/services/repoconfig"

	"github.com/spf13/cobra"
)

// NewCovratchetCommand returns a cobra command that ratchets up .covgate thresholds.
func NewCovratchetCommand() *cobra.Command {
	var opts covratchet.Opts

	//nolint:exhaustruct // cobra uses partial initialization
	cmd := &cobra.Command{
		Use:   "covratchet",
		Short: "Ratchet up per-package coverage thresholds",
		Long: "Runs every package's tests " +
			"with coverage instrumentation, and ratchets " +
			"thresholds up when actual coverage exceeds " +
			"the current threshold. Packages at or above " +
			"min_coverage without a .covgate get one, " +
			"and lower ones and those with no statements " +
			"outside generated files are shown as SKIP.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := repoconfig.Load(".")
			if err != nil {
				return err
			}
			opts.MinCoverage = cfg.MinCoverage
			opts.ExtraTests = cfg.ExtraTests
			opts.Out = cmd.OutOrStdout()
			return covratchet.Run(opts)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(
		&opts.Packages, "packages", "./...", "Go package pattern for go list",
	)
	bindLayoutFlags(flags, &opts.SrcPrefix, &opts.TestDir)

	return cmd
}
