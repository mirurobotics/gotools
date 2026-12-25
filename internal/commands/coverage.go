package commands

import (
	"github.com/mirurobotics/gotools/internal/services/coverage"

	"github.com/spf13/cobra"
)

// NewCoverageCommand returns a cobra command that generates coverage reports.
func NewCoverageCommand() *cobra.Command {
	var opts coverage.Opts

	//nolint:exhaustruct // cobra uses partial initialization
	cmd := &cobra.Command{
		Use:   "coverage [sub-package]",
		Short: "Generate Go coverage report",
		Long: "Runs tests with coverage instrumentation " +
			"and generates a coverage report. " +
			"Unlike covgate, its total includes generated files.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.SubPkg = args[0]
			}
			opts.Out = cmd.OutOrStdout()
			opts.Err = cmd.ErrOrStderr()
			return coverage.Run(opts)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.SrcPrefix, "src-prefix", "pkg", "source package prefix")
	flags.StringVar(&opts.TestPrefix, "test-prefix", "tests", "external test prefix")
	flags.BoolVar(&opts.NoHTML, "no-html", false, "skip opening HTML report")

	return cmd
}
