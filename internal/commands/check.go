package commands

import (
	"errors"
	"os"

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
		RunE: func(_ *cobra.Command, _ []string) error {
			opts.Out = os.Stdout
			opts.Err = os.Stderr
			summary, err := lint.RunCheck(opts)
			if err != nil {
				return err
			}
			exitCode := lint.SummarizeOutcome(
				os.Stdout, opts.DoFix, summary.Diags, summary.FilesFixed,
			)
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
