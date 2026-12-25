package commands

import (
	"os"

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
		Long: "Discovers .covgate files, runs tests " +
			"with coverage instrumentation, and ratchets " +
			"thresholds up when actual coverage exceeds " +
			"the current threshold. Packages at or above " +
			"min_coverage without a .covgate get one; " +
			"packages in coverage_exempt or coverage_below_min " +
			"are skipped.",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := repoconfig.Load(".")
			if err != nil {
				return err
			}
			opts.Policy = cfg.Coverage
			opts.Out = os.Stdout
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
