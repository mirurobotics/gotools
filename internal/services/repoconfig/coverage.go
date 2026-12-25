package repoconfig

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

const lowestMinCoverage = 80.0

type CoveragePolicy struct {
	Min      float64           `yaml:"min_coverage"`
	Exempt   map[string]string `yaml:"coverage_exempt"`
	BelowMin []string          `yaml:"coverage_below_min"`
}

func (p CoveragePolicy) validate() error {
	inRange := p.Min >= lowestMinCoverage && p.Min <= 100
	if !inRange {
		return fmt.Errorf(
			"min_coverage: %v is not between %v and 100", p.Min, lowestMinCoverage,
		)
	}
	for _, pkg := range slices.Concat(slices.Collect(maps.Keys(p.Exempt)), p.BelowMin) {
		if !fs.ValidPath(pkg) {
			return fmt.Errorf("%s: want a path like pkg/a from the module root", pkg)
		}
	}
	for pkg, reason := range p.Exempt {
		if strings.TrimSpace(reason) == "" {
			return fmt.Errorf("coverage_exempt: %s: missing reason", pkg)
		}
		if slices.Contains(p.BelowMin, pkg) {
			return fmt.Errorf(
				"%s is in both coverage_exempt and coverage_below_min", pkg,
			)
		}
	}
	return nil
}
