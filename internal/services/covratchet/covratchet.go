package covratchet

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/mirurobotics/gotools/internal/services/gocover"
)

// Opts holds the options for the covratchet service.
type Opts struct {
	Packages    string
	SrcPrefix   string
	TestDir     string
	MinCoverage float64
	Out         io.Writer
}

// Run ratchets up .covgate thresholds.
func Run(opts Opts) error {
	job := runner{
		goModule:       gocover.GoModule,
		goListPackages: gocover.GoListPackages,
		measure:        gocover.Measure,
		table:          table(),
	}
	return job.run(opts)
}

func table() gocover.Table {
	return gocover.Table{
		Format: "%-6s  %8s  %8s  %s\n",
		Names:  []string{"STATUS", "PREVIOUS", "CURRENT", "PACKAGE"},
		Dashes: []string{"------", "--------", "-------", "-------"},
	}
}

type ratchetCtx struct {
	module      string
	srcPrefix   string
	testDir     string
	minCoverage float64
}

type ratchetResult struct {
	output    string
	updated   int
	unchanged int
	failed    int
}

type runner struct {
	goModule       func() (string, error)
	goListPackages func(string) ([]string, error)
	measure        func(pkg string, testPaths []string) (gocover.Measurement, error)
	table          gocover.Table
}

func (r *runner) run(opts Opts) error {
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	out := opts.Out

	_, _ = fmt.Fprintln(out, "Updating .covgate files (ratchet up only)...")
	_, _ = fmt.Fprintln(out)

	module, err := r.goModule()
	if err != nil {
		return err
	}

	pkgs, err := r.goListPackages(opts.Packages)
	if err != nil {
		return err
	}
	r.table.WriteHeader(out, len(pkgs))
	ctx := ratchetCtx{
		module:      module,
		srcPrefix:   opts.SrcPrefix,
		testDir:     opts.TestDir,
		minCoverage: opts.MinCoverage,
	}
	results := r.runPackages(pkgs, ctx, out)

	return r.summarize(out, results)
}

func (r *runner) runPackages(
	pkgs []string, ctx ratchetCtx, out io.Writer,
) []ratchetResult {
	run := func(i int) ratchetResult { return r.ratchetPackage(pkgs[i], ctx) }
	row := func(res ratchetResult) string { return res.output }
	return gocover.RunEach(out, len(pkgs), run, row)
}

func (r *runner) ratchetPackage(pkg string, ctx ratchetCtx) ratchetResult {
	relPkg := gocover.RelPkg(pkg, ctx.module)
	pkgDir := "./" + relPkg

	current, err := gocover.LookupThreshold(pkgDir)
	isNew := errors.Is(err, fs.ErrNotExist)
	if err != nil && !isNew {
		line := fmt.Sprintf(
			"%-6s  %8s  %8s  %s (%v)\n", "FAIL", "\u2014", "\u2014", relPkg, err,
		)
		return ratchetResult{output: line, updated: 0, unchanged: 0, failed: 1}
	}
	testPaths := gocover.BuildTestPaths(pkg, relPkg, ctx.srcPrefix, ctx.testDir)
	measured, err := r.measure(pkg, testPaths)
	if err != nil {
		line := fmt.Sprintf("%-6s  %8s  %8s  %s\n", "FAIL", "\u2014", "\u2014", relPkg)
		return ratchetResult{output: line, updated: 0, unchanged: 0, failed: 1}
	}

	if !measured.HasStatements {
		return noStatementsResult(relPkg)
	}
	if measured.Coverage < ctx.minCoverage {
		previous := "\u2014"
		if !isNew {
			previous = fmt.Sprintf("%.1f%%", current)
		}
		return belowMinResult(previous, measured.Coverage, ctx.minCoverage, relPkg)
	}
	if !isNew {
		return ratchetExisting(pkgDir+"/.covgate", current, measured.Coverage, relPkg)
	}
	return raiseCovgate(pkgDir+"/.covgate", "NEW", "\u2014", measured.Coverage, relPkg)
}

func (r *runner) summarize(out io.Writer, results []ratchetResult) error {
	updated, unchanged, failed := 0, 0, 0
	for _, res := range results {
		_, _ = fmt.Fprint(out, r.table.Rest(res.output))
		updated += res.updated
		unchanged += res.unchanged
		failed += res.failed
	}

	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintf(
		out, "Done. Updated: %d, Unchanged: %d, Failed: %d\n",
		updated, unchanged, failed,
	)
	if failed > 0 {
		return fmt.Errorf("%d package(s) failed", failed)
	}
	return nil
}

func noStatementsResult(relPkg string) ratchetResult {
	line := fmt.Sprintf(
		"%-6s  %8s  %8s  %s (no statements)\n", "SKIP", "\u2014", "\u2014", relPkg,
	)
	return ratchetResult{output: line, updated: 0, unchanged: 1, failed: 0}
}

func belowMinResult(
	previous string, actual, minCoverage float64, relPkg string,
) ratchetResult {
	line := fmt.Sprintf(
		"%-6s  %8s  %7.1f%%  %s (below min_coverage %.1f)\n",
		"SKIP", previous, actual, relPkg, minCoverage,
	)
	return ratchetResult{output: line, updated: 0, unchanged: 1, failed: 0}
}

func ratchetExisting(
	covgateFile string, current, actual float64, relPkg string,
) ratchetResult {
	previous := fmt.Sprintf("%.1f%%", current)
	if actual > current {
		return raiseCovgate(covgateFile, "UP", previous, actual, relPkg)
	}
	line := fmt.Sprintf("%-6s  %8s  %7.1f%%  %s\n", "OK", previous, actual, relPkg)
	return ratchetResult{output: line, updated: 0, unchanged: 1, failed: 0}
}

func raiseCovgate(
	path, status, previous string, actual float64, relPkg string,
) ratchetResult {
	if err := writeCovgate(path, actual); err != nil {
		line := fmt.Sprintf(
			"%-6s  %8s  %7.1f%%  %s (%v)\n", "FAIL", previous, actual, relPkg, err,
		)
		return ratchetResult{output: line, updated: 0, unchanged: 0, failed: 1}
	}
	line := fmt.Sprintf("%-6s  %8s  %7.1f%%  %s\n", status, previous, actual, relPkg)
	return ratchetResult{output: line, updated: 1, unchanged: 0, failed: 0}
}

func writeCovgate(path string, coverage float64) error {
	content := fmt.Sprintf("%.1f\n", coverage)
	//nolint:gosec // G306: intentional 0644
	return os.WriteFile(path, []byte(content), 0o644)
}
