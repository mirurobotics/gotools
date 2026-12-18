package lint

import (
	"fmt"
	"io"
)

// RunGoModTidy runs go mod tidy in fix or check mode.
func RunGoModTidy(out io.Writer, errW io.Writer, fix bool) error {
	if fix {
		_, _ = fmt.Fprintln(out, "Running go mod tidy...")
		return RunExternal(out, errW, "go", "mod", "tidy")
	}

	_, _ = fmt.Fprintln(out, "Checking go mod tidy...")
	return RunExternal(out, errW, "go", "mod", "tidy", "-diff")
}
