package covgate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/mirurobotics/gotools/internal/services/repoconfig"
)

func validateListedPackages(policy repoconfig.CoveragePolicy) error {
	for pkg := range policy.Exempt {
		if err := validateListedPackage(pkg, false); err != nil {
			return fmt.Errorf("%s: %s: %w", repoconfig.FileName, pkg, err)
		}
	}
	for _, pkg := range policy.BelowMin {
		if err := validateListedPackage(pkg, true); err != nil {
			return fmt.Errorf("%s: %s: %w", repoconfig.FileName, pkg, err)
		}
	}
	return nil
}

func validateListedPackage(pkg string, wantCovgate bool) error {
	if !fs.ValidPath(pkg) {
		return fmt.Errorf("want a package path relative to the module, without ./")
	}
	if info, err := os.Stat(pkg); err != nil || !info.IsDir() {
		return fmt.Errorf("package directory not found")
	}
	_, err := os.Lstat(filepath.Join(pkg, ".covgate"))
	hasCovgate := err == nil
	if hasCovgate && !wantCovgate {
		return fmt.Errorf("is in coverage_exempt; delete its .covgate or its entry")
	}
	if wantCovgate && !hasCovgate {
		return fmt.Errorf("is in coverage_below_min; add a .covgate with its score")
	}
	return nil
}
