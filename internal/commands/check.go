package commands

import (
	"errors"

	"github.com/mirurobotics/gotools/internal/services/lint"

	"github.com/spf13/cobra"
)

// NewCheckCommand returns a cobra command that runs the custom Go linter.
func NewCheckCommand() *cobra.Command {
	var opts lint.CheckOpts

	//nolint:exhaustruct // cobra uses partial initialization
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Run the custom Go linter",
		Long: "Run Miru's custom Go linter checks " +
			"on the specified directory.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.Out = cmd.OutOrStdout()
			opts.Err = cmd.ErrOrStderr()
			summary, err := lint.RunCheck(opts)
			if err != nil {
				return err
			}
			exitCode := lint.SummarizeOutcome(cmd.OutOrStdout(), opts.DoFix, summary)
			if exitCode != 0 {
				return errors.New("check failed")
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.Path, "path", ".", "directory to scan")
	flags.BoolVar(&opts.DoFix, "fix", false, "auto-fix violations")
	bindLinterConfigFlags(flags, &opts.LinterFlags)

	return cmd
}
