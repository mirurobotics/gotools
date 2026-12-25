package covgate

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/services/repoconfig"
)

func compareWithBase(policy repoconfig.CoveragePolicy, baseRef string) error {
	if baseRef == "" {
		return nil
	}
	data, err := readAtRef(baseRef, repoconfig.FileName)
	if err != nil {
		return err
	}
	base, err := repoconfig.Parse(baseRef+":"+repoconfig.FileName, data)
	if err != nil {
		return err
	}
	var lowered []error
	for _, pkg := range slices.Sorted(maps.Keys(policy.BelowMin)) {
		required, err := findBaseRequirement(pkg, base.Coverage, baseRef)
		if err != nil {
			return err
		}
		if score := policy.BelowMin[pkg]; score < required {
			lowered = append(lowered, fmt.Errorf(
				"%s: coverage_below_min: %s: %.1f is below the %.1f required at %s",
				repoconfig.FileName, pkg, score, required, baseRef,
			))
		}
	}
	return errors.Join(lowered...)
}

func findBaseRequirement(
	pkg string, base repoconfig.CoveragePolicy, baseRef string,
) (float64, error) {
	if _, ok := base.Exempt[pkg]; ok {
		return 0, nil
	}
	if score, ok := base.BelowMin[pkg]; ok {
		return score, nil
	}
	covgateFile := path.Join(pkg, ".covgate")
	data, err := readAtRef(baseRef, covgateFile)
	if err != nil {
		return 0, err
	}
	if data == nil {
		return base.Min, nil
	}
	percent, err := gocover.ParseThreshold(baseRef+":"+covgateFile, data)
	return min(percent, base.Min), err
}

func readAtRef(ref, file string) ([]byte, error) {
	listed, err := gocover.ExecOutput(nil, "git", "ls-tree", "--name-only", ref, file)
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s %s: %w", ref, file, err)
	}
	if listed == "" {
		return nil, nil
	}
	content, err := gocover.ExecOutput(nil, "git", "show", ref+":./"+file)
	return []byte(content), err
}
