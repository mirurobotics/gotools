package covgate

import (
	"fmt"
	"strings"
	"time"

	"github.com/mirurobotics/gotools/internal/services/gocover"
)

type checkResult struct {
	output   string
	passed   bool
	duration time.Duration
}

type checkPackageCtx struct {
	module             string
	srcPrefix          string
	testDir            string
	extraTests         gocover.ExtraTests
	minCoverage        float64
	tightnessEnabled   bool
	tightnessTolerance float64
}

func (r *runner) checkPackage(pkg string, ctx checkPackageCtx) checkResult {
	relPkg := gocover.RelPkg(pkg, ctx.module)
	testPaths := gocover.BuildTestPaths(
		pkg, relPkg, ctx.srcPrefix, ctx.testDir, ctx.extraTests,
	)
	required, err := findRequirement(relPkg, ctx.minCoverage)
	if err != nil {
		return thresholdFailedResult(relPkg, err)
	}

	start := time.Now()
	measured, testErr := r.measure(pkg, testPaths)
	elapsed := time.Since(start)

	if testErr != nil {
		return testsFailedResult(relPkg, measured.Output, elapsed)
	}
	if !measured.HasStatements {
		return testsPassedResult(relPkg, elapsed)
	}
	judged := judgeCoverage(measured.Coverage, required, ctx)
	row := fmt.Sprintf(
		"%-7s  %7.1f%%  %7.1f%%  %8s  %s%s\n",
		judged.status, measured.Coverage, required.Percent,
		fmtDuration(elapsed), relPkg, judged.suffix,
	)
	return checkResult{row, judged.status == "PASS", elapsed}
}

func (r *runner) checkTestOnly(pkg string, ctx checkPackageCtx) checkResult {
	relPkg := gocover.RelPkg(pkg, ctx.module)
	start := time.Now()
	output, testErr := r.runTests([]string{"./" + relPkg})
	elapsed := time.Since(start)

	if testErr != nil {
		return testsFailedResult(relPkg, output, elapsed)
	}
	return testsPassedResult(relPkg, elapsed)
}

func findRequirement(relPkg string, minCoverage float64) (gocover.Threshold, error) {
	required, err := gocover.GetThreshold("./"+relPkg, minCoverage)
	if err != nil {
		return gocover.Threshold{}, err
	}
	if required.Percent < minCoverage {
		return gocover.Threshold{}, fmt.Errorf(
			".covgate %.1f is below min_coverage %.1f; raise it",
			required.Percent, minCoverage,
		)
	}
	return required, nil
}

func thresholdFailedResult(relPkg string, err error) checkResult {
	row := fmt.Sprintf(
		"%-7s  %8s  %8s  %8s  %s (%v)\n",
		"FAIL", "---", "---", "---", relPkg, err,
	)
	return checkResult{row, false, 0}
}

func testsFailedResult(
	relPkg string, output []byte, elapsed time.Duration,
) checkResult {
	var b strings.Builder
	_, _ = fmt.Fprintf(
		&b, "%-7s  %8s  %8s  %8s  %s\n",
		"FAIL", "---", "---", fmtDuration(elapsed),
		relPkg+" (tests failed)",
	)
	_, _ = fmt.Fprintln(&b)
	_, _ = fmt.Fprint(&b, string(output))
	_, _ = fmt.Fprintln(&b)
	return checkResult{b.String(), false, elapsed}
}

func testsPassedResult(relPkg string, elapsed time.Duration) checkResult {
	row := fmt.Sprintf(
		"%-7s  %8s  %8s  %8s  %s\n",
		"PASS", "---", "---", fmtDuration(elapsed), relPkg,
	)
	return checkResult{row, true, elapsed}
}

type verdict struct {
	status string
	suffix string
}

func judgeCoverage(
	coverage float64, required gocover.Threshold, ctx checkPackageCtx,
) verdict {
	if coverage < required.Percent {
		return verdict{"FAIL", ""}
	}
	gap := coverage - required.Percent
	canLag := ctx.tightnessEnabled && required.Explicit
	if canLag && gap > ctx.tightnessTolerance {
		return verdict{"LOOSE", fmt.Sprintf(
			" (required lags actual by %.1fpp; update .covgate to >= %.1f)",
			gap, coverage-ctx.tightnessTolerance,
		)}
	}
	return verdict{"PASS", ""}
}
