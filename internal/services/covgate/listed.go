package covgate

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/mirurobotics/gotools/internal/services/repoconfig"
)

func validateListedPackages(policy repoconfig.CoveragePolicy) error {
	listed := slices.Concat(
		slices.Collect(maps.Keys(policy.Exempt)),
		slices.Collect(maps.Keys(policy.BelowMin)),
	)
	for _, pkg := range listed {
		if err := validateListedPackage(pkg); err != nil {
			return fmt.Errorf("%s: %s: %w", repoconfig.FileName, pkg, err)
		}
	}
	return nil
}

func validateListedPackage(pkg string) error {
	if !fs.ValidPath(pkg) {
		return fmt.Errorf("want a package path relative to the module, without ./")
	}
	if info, err := os.Stat(pkg); err != nil || !info.IsDir() {
		return fmt.Errorf("package directory not found")
	}
	if _, err := os.Lstat(filepath.Join(pkg, ".covgate")); err == nil {
		return fmt.Errorf("delete its .covgate or its entry here")
	}
	return nil
}
