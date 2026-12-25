package covgate

import (
	"fmt"
	"strings"
	"time"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/services/repoconfig"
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
	policy             repoconfig.CoveragePolicy
	tightnessEnabled   bool
	tightnessTolerance float64
}

func (r *runner) checkPackage(pkg string, ctx checkPackageCtx) checkResult {
	relPkg := gocover.RelPkg(pkg, ctx.module)
	testPaths := gocover.BuildTestPaths(pkg, relPkg, ctx.srcPrefix, ctx.testDir)
	if _, ok := ctx.policy.Exempt[relPkg]; ok {
		return r.checkTests(relPkg, testPaths)
	}
	required, err := findRequirement(relPkg, ctx.policy)
	if err != nil {
		return thresholdFailedResult(relPkg, err)
	}

	start := time.Now()
	measured, testErr := r.measure(pkg, testPaths)
	elapsed := time.Since(start)

	if testErr != nil {
		return testsFailedResult(relPkg, measured.Output, elapsed)
	}
	judged := judgeCoverage(measured.Coverage, required, ctx)
	row := fmt.Sprintf(
		"%-7s  %7.1f%%  %7.1f%%  %8s  %s%s\n",
		judged.status, measured.Coverage, required.percent,
		fmtDuration(elapsed), relPkg, judged.suffix,
	)
	return checkResult{row, judged.status == "PASS", elapsed}
}

func (r *runner) checkTestOnly(pkg string, ctx checkPackageCtx) checkResult {
	relPkg := gocover.RelPkg(pkg, ctx.module)
	return r.checkTests(relPkg, []string{"./" + relPkg})
}

func (r *runner) checkTests(relPkg string, testPaths []string) checkResult {
	start := time.Now()
	output, testErr := r.runTests(testPaths)
	elapsed := time.Since(start)

	if testErr != nil {
		return testsFailedResult(relPkg, output, elapsed)
	}

	var b strings.Builder
	_, _ = fmt.Fprintf(
		&b, "%-7s  %8s  %8s  %8s  %s\n",
		"PASS", "---", "---", fmtDuration(elapsed), relPkg,
	)
	return checkResult{b.String(), true, elapsed}
}

type requirement struct {
	percent float64
	source  requirementSource
}

func findRequirement(
	relPkg string, policy repoconfig.CoveragePolicy,
) (requirement, error) {
	if score, ok := policy.BelowMin[relPkg]; ok {
		return requirement{score, fromBelowMin}, nil
	}
	threshold, err := gocover.GetThreshold("./"+relPkg, policy.Min)
	if err != nil {
		return requirement{}, err
	}
	if !threshold.Explicit {
		return requirement{policy.Min, fromMinCoverage}, nil
	}
	meetsMin := threshold.Percent >= policy.Min
	if !meetsMin {
		return requirement{}, fmt.Errorf(
			".covgate %.1f is below min_coverage %.1f; raise it or delete it",
			threshold.Percent, policy.Min,
		)
	}
	return requirement{threshold.Percent, fromCovgateFile}, nil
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

type requirementSource string

const (
	fromMinCoverage requirementSource = "min_coverage in " + repoconfig.FileName
	fromBelowMin    requirementSource = "coverage_below_min in " + repoconfig.FileName
	fromCovgateFile requirementSource = ".covgate"
)

type verdict struct {
	status string
	suffix string
}

func judgeCoverage(
	coverage float64, required requirement, ctx checkPackageCtx,
) verdict {
	if coverage < required.percent {
		return verdict{"FAIL", ""}
	}
	if required.source == fromBelowMin && coverage >= ctx.policy.Min {
		return verdict{"FAIL", fmt.Sprintf(
			" (meets min_coverage %.1f; remove it from %s)",
			ctx.policy.Min, required.source,
		)}
	}
	gap := coverage - required.percent
	canLag := ctx.tightnessEnabled && required.source != fromMinCoverage
	if canLag && gap > ctx.tightnessTolerance {
		return verdict{"LOOSE", fmt.Sprintf(
			" (required lags actual by %.1fpp; update %s to >= %.1f)",
			gap, required.source, coverage-ctx.tightnessTolerance,
		)}
	}
	return verdict{"PASS", ""}
}
