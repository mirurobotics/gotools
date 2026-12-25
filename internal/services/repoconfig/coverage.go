package repoconfig

import "fmt"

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
