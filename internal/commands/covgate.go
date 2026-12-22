package commands

import (
	"os"

	"github.com/mirurobotics/gotools/internal/services/covgate"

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
			"per-package coverage against thresholds.",
		RunE: func(_ *cobra.Command, _ []string) error {
			opts.Out = os.Stdout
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
	flags.StringVar(
		&opts.Shard, "shard", "",
		"run only one share of the packages, such as 1/2 (empty = all)",
	)
}

func bindCovgateThresholdFlags(flags *pflag.FlagSet, opts *covgate.Opts) {
	flags.Float64Var(
		&opts.DefaultThreshold, "default-threshold", 100.0,
		"fallback threshold when no .covgate exists",
	)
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
