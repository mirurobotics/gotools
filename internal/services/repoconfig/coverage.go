package repoconfig

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const lowestMinCoverage = 80.0

type CoveragePolicy struct {
	Min      float64            `yaml:"min_coverage"`
	Exempt   map[string]string  `yaml:"coverage_exempt"`
	BelowMin map[string]float64 `yaml:"coverage_below_min"`
}

func (p CoveragePolicy) validate() error {
	inRange := p.Min >= lowestMinCoverage && p.Min <= 100
	if !inRange {
		return fmt.Errorf(
			"min_coverage: %v is not between %v and 100", p.Min, lowestMinCoverage,
		)
	}
	for pkg, reason := range p.Exempt {
		if strings.TrimSpace(reason) == "" {
			return fmt.Errorf("coverage_exempt: %s: missing reason", pkg)
		}
		if _, ok := p.BelowMin[pkg]; ok {
			return fmt.Errorf(
				"%s is in both coverage_exempt and coverage_below_min", pkg,
			)
		}
	}
	for pkg, score := range p.BelowMin {
		isBelowMin := score >= 0 && score < p.Min
		if !isBelowMin {
			return fmt.Errorf(
				"coverage_below_min: %s: %v is not between 0 and min_coverage %v",
				pkg, score, p.Min,
			)
		}
	}
	return nil
}

func (p CoveragePolicy) validatePackageDirs(root string) error {
	listed := slices.Concat(
		slices.Collect(maps.Keys(p.Exempt)), slices.Collect(maps.Keys(p.BelowMin)),
	)
	for _, pkg := range listed {
		if !fs.ValidPath(pkg) {
			return fmt.Errorf(
				"%s: want a package path relative to the module, without ./", pkg,
			)
		}
		dir := filepath.Join(root, pkg)
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return fmt.Errorf("%s: package directory not found", pkg)
		}
		if _, err := os.Lstat(filepath.Join(dir, ".covgate")); err == nil {
			return fmt.Errorf("%s: delete its .covgate or its entry here", pkg)
		}
	}
	return nil
}
