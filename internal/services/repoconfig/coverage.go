package repoconfig

import (
	"fmt"
	"strings"
)

const lowestMinCoverage = 80.0

func validateMinCoverage(percent float64) error {
	inRange := percent >= lowestMinCoverage && percent <= 100
	if !inRange {
		return fmt.Errorf(
			"min_coverage: %v is not between %v and 100", percent, lowestMinCoverage,
		)
	}
	return nil
}

func validateExtraTests(extraTests map[string]string) error {
	for pkg, path := range extraTests {
		if !strings.HasPrefix(path, "./") {
			return fmt.Errorf("extra_tests.%s: %q does not start with ./", pkg, path)
		}
	}
	return nil
}
