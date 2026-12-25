package repoconfig

import (
	"fmt"
	"strings"
)

const lowestMinCoverage = 80.0

type rawCoverage struct {
	Min      float64             `yaml:"min_coverage"`
	Exempt   map[string]string   `yaml:"coverage_exempt"`
	BelowMin map[string]*float64 `yaml:"coverage_below_min"`
}

func (raw rawCoverage) toPolicy() (CoveragePolicy, error) {
	belowMin := make(map[string]float64, len(raw.BelowMin))
	for pkg, score := range raw.BelowMin {
		if score == nil {
			return CoveragePolicy{}, fmt.Errorf(
				"coverage_below_min: %s: missing score", pkg,
			)
		}
		belowMin[pkg] = *score
	}
	policy := CoveragePolicy{Min: raw.Min, Exempt: raw.Exempt, BelowMin: belowMin}
	return policy, policy.validate()
}

type CoveragePolicy struct {
	Min      float64
	Exempt   map[string]string
	BelowMin map[string]float64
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
