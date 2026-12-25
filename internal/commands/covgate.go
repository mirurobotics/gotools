package commands

import (
	"github.com/mirurobotics/gotools/internal/services/covgate"
	"github.com/mirurobotics/gotools/internal/services/repoconfig"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// NewCovgateCommand returns a command that checks per-package coverage.
func NewCovgateCommand() *cobra.Command {
	var opts covgate.Opts

	//nolint:exhaustruct // cobra uses partial initialization
	cmd := &cobra.Command{
		Use:   "covgate",
		Short: "Check per-package coverage thresholds",
		Long: "Discovers .covgate files, runs tests " +
			"with coverage instrumentation, and checks " +
			"per-package coverage against thresholds. " +
			"Every package must meet min_coverage from " +
			repoconfig.FileName + " (80 by default and at least); " +
			"a .covgate can only raise that, " +
			"except for packages listed in coverage_below_min. " +
			"Packages in coverage_exempt (package: reason) have no .covgate. " +
			"When COVERAGE_BASE names a git ref, the .covgate of a listed package " +
			"may not be below what that ref requires.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := repoconfig.Load(".")
			if err != nil {
				return err
			}
			opts.Policy = cfg.Coverage
			opts.BaseRef = os.Getenv("COVERAGE_BASE")
			opts.Out = cmd.OutOrStdout()
			return covgate.Run(opts)
		},
	}

	flags := cmd.Flags()
	bindCovgatePackageFlags(flags, &opts)
	bindCovgateThresholdFlags(flags, &opts)

	return cmd
}

func bindCovgatePackageFlags(flags *pflag.FlagSet, opts *covgate.Opts) {
	flags.StringVar(
		&opts.Packages, "packages", "./...", "Go package pattern for go list",
	)
	bindLayoutFlags(flags, &opts.SrcPrefix, &opts.TestDir)
}

func bindCovgateThresholdFlags(flags *pflag.FlagSet, opts *covgate.Opts) {
	flags.BoolVar(
		&opts.TightnessEnabled, "tightness", true,
		"fail when required threshold lags actual coverage "+
			"by more than --tightness-tolerance",
	)
	flags.Float64Var(
		&opts.TightnessTolerance, "tightness-tolerance", 0.5,
		"max allowed gap in percentage points between "+
			"actual coverage and required threshold",
	)
}
