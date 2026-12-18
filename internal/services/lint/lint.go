package lint

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/mirurobotics/gotools/internal/services/lint/linter"
)

// LintOpts holds the options for the lint orchestrator.
type LintOpts struct {
	Paths string
	DoFix bool
	LinterFlags
	Deadcode        bool
	DeadcodeExclude string
	NoGofumpt       bool
	NoTidy          bool
	NoGolangci      bool
	NewFromRev      string
	// GOOS lists extra target platforms, comma-separated.
	GOOS string
	Out  io.Writer
	Err  io.Writer
}

// RunLint runs the custom linter, gofumpt, go mod tidy, golangci-lint, and deadcode.
func RunLint(opts LintOpts) error {
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	if opts.Err == nil {
		opts.Err = os.Stderr
	}

	totalStart := time.Now()
	failures, timings, fatal := runLintSteps(opts)
	printTimings(opts.Out, timings, time.Since(totalStart))

	if fatal != nil {
		return fatal
	}
	if len(failures) > 0 {
		return fmt.Errorf("lint failed: %s", strings.Join(failures, ", "))
	}

	_, _ = fmt.Fprintln(opts.Out, "Lint complete")
	return nil
}

type stepTiming struct {
	name     string
	duration time.Duration
}

func runLintSteps(
	opts LintOpts,
) (failures []string, timings []stepTiming, fatal error) {
	if opts.Paths != "" {
		start := time.Now()
		hadIssues, err := runCustomLinter(opts)
		timings = append(timings, stepTiming{"custom linter", time.Since(start)})
		if err != nil {
			return failures, timings, err
		}
		if hadIssues {
			failures = append(failures, "custom linter")
		}
	}

	if !opts.NoGofumpt {
		start := time.Now()
		err := RunGofumpt(opts.Out, opts.Err, opts.DoFix)
		timings = append(timings, stepTiming{"gofumpt", time.Since(start)})
		if err != nil {
			return failures, timings, fmt.Errorf("gofumpt: %w", err)
		}
	}

	fails, times := collectResults(runTidy(opts))
	failures = append(failures, fails...)
	timings = append(timings, times...)
	fails, times = runAnalyzers(opts)
	failures = append(failures, fails...)
	timings = append(timings, times...)

	if !opts.NoGolangci {
		fails, times = runGolangciTargets(opts)
		failures = append(failures, fails...)
		timings = append(timings, times...)
	}
	return failures, timings, nil
}

func runCustomLinter(opts LintOpts) (bool, error) {
	cfg, err := BuildLinterConfig(opts.LinterFlags)
	if err != nil {
		return false, err
	}
	cfg.Out = opts.Out
	cfg.Err = opts.Err

	totalDiags := 0
	for _, path := range strings.Split(opts.Paths, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		_, _ = fmt.Fprintf(opts.Out, "Running custom linter on %s...\n", path)
		diags, fixed, runErr := linter.Run(path, opts.DoFix, cfg)
		if runErr != nil {
			return false, fmt.Errorf("custom linter on %s: %w", path, runErr)
		}
		if opts.DoFix && fixed > 0 {
			_, _ = fmt.Fprintf(opts.Out, "%d file(s) fixed in %s.\n", fixed, path)
		}
		if diags > 0 {
			_, _ = fmt.Fprintf(opts.Out, "%d violation(s) found in %s.\n", diags, path)
		}
		totalDiags += diags
	}
	return totalDiags > 0, nil
}

func runTidy(opts LintOpts) []stepResult {
	if opts.NoTidy {
		return nil
	}
	return []stepResult{timedRun("go mod tidy", func() error {
		return RunGoModTidy(opts.Out, opts.Err, opts.DoFix)
	})}
}

type stepResult struct {
	timing stepTiming
	failed bool
}

func runAnalyzers(opts LintOpts) (failures []string, timings []stepTiming) {
	runGolangci := !opts.NoGolangci
	runDeadcode := opts.Deadcode

	if runGolangci && runDeadcode {
		return runAnalyzersParallel(opts)
	}
	var results []stepResult
	if runGolangci {
		results = append(results, timedRun("golangci-lint", func() error {
			return RunGolangci(opts.Out, opts.Err, opts.NewFromRev)
		}))
	}
	if runDeadcode {
		results = append(results, timedRun("deadcode", func() error {
			return RunDeadcode(opts.Out, opts.Err, opts.DeadcodeExclude)
		}))
	}
	return collectResults(results)
}

func runAnalyzersParallel(opts LintOpts) (failures []string, timings []stepTiming) {
	var (
		wg    sync.WaitGroup
		gcR   stepResult
		dcR   stepResult
		dcBuf bytes.Buffer
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		gcR = timedRun("golangci-lint", func() error {
			return RunGolangci(opts.Out, opts.Err, opts.NewFromRev)
		})
	}()
	go func() {
		defer wg.Done()
		dcR = timedRun("deadcode", func() error {
			return RunDeadcode(&dcBuf, opts.Err, opts.DeadcodeExclude)
		})
	}()
	wg.Wait()

	if dcBuf.Len() > 0 {
		_, _ = fmt.Fprint(opts.Out, dcBuf.String())
	}
	return collectResults([]stepResult{gcR, dcR})
}

func runGolangciTargets(opts LintOpts) (failures []string, timings []stepTiming) {
	targets := goosTargets(opts.GOOS)
	results := make([]stepResult, 0, len(targets))
	for _, goos := range targets {
		step := fmt.Sprintf("golangci-lint (%s)", goos)
		results = append(results, timedRun(step, func() error {
			return RunGolangciGOOS(opts.Out, opts.Err, opts.NewFromRev, goos)
		}))
	}
	return collectResults(results)
}

func goosTargets(raw string) []string {
	var targets []string
	seen := map[string]bool{runtime.GOOS: true}
	for _, goos := range strings.Split(raw, ",") {
		goos = strings.TrimSpace(goos)
		if goos == "" || seen[goos] {
			continue
		}
		seen[goos] = true
		targets = append(targets, goos)
	}
	return targets
}

func timedRun(name string, run func() error) stepResult {
	start := time.Now()
	err := run()
	return stepResult{timing: stepTiming{name, time.Since(start)}, failed: err != nil}
}

func collectResults(results []stepResult) (failures []string, timings []stepTiming) {
	for _, result := range results {
		timings = append(timings, result.timing)
		if result.failed {
			failures = append(failures, result.timing.name)
		}
	}
	return failures, timings
}

func printTimings(out io.Writer, timings []stepTiming, total time.Duration) {
	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintln(out, "Timings")
	_, _ = fmt.Fprintln(out, "-------")
	width := 16
	for _, timing := range timings {
		width = max(width, len(timing.name))
	}
	for _, timing := range timings {
		_, _ = fmt.Fprintf(
			out, "%-*s %7s\n", width, timing.name, fmtDuration(timing.duration),
		)
	}
	_, _ = fmt.Fprintf(out, "%-*s %7s\n", width, "total", fmtDuration(total))
}

func fmtDuration(dur time.Duration) string {
	dur = dur.Round(100 * time.Millisecond)
	if dur < time.Minute {
		return fmt.Sprintf("%.1fs", dur.Seconds())
	}
	mins := int(dur.Minutes())
	secs := dur - time.Duration(mins)*time.Minute
	return fmt.Sprintf("%dm%02.0fs", mins, secs.Seconds())
}
