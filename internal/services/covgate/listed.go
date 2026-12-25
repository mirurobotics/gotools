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
		if err := validatePackagePath(pkg); err != nil {
			return fmt.Errorf("%s: %s: %w", repoconfig.FileName, pkg, err)
		}
		if _, err := os.Lstat(filepath.Join(pkg, ".covgate")); err == nil {
			return fmt.Errorf(
				"%s: %s: is in coverage_exempt; delete its .covgate or its entry",
				repoconfig.FileName, pkg,
			)
		}
	}
	for _, pkg := range policy.BelowMin {
		if err := validatePackagePath(pkg); err != nil {
			return fmt.Errorf("%s: %s: %w", repoconfig.FileName, pkg, err)
		}
	}
	return nil
}

func validatePackagePath(pkg string) error {
	if !fs.ValidPath(pkg) {
		return fmt.Errorf("want a package path relative to the module, without ./")
	}
	if info, err := os.Stat(pkg); err != nil || !info.IsDir() {
		return fmt.Errorf("package directory not found")
	}
	return nil
}
