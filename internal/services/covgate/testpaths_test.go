package covgate

import (
	"slices"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestCheckPackage_TestPaths(t *testing.T) {
	testutil.MakePkgDirs(t, pkgRel, "tests/foo")
	var ran []string
	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: func(_ string, paths []string) (gocover.Measurement, error) {
		ran = paths
		return fakeMeasure(90)("", nil)
	}}
	//nolint:exhaustruct // test uses partial initialization
	ctx := checkPackageCtx{
		module: modName, srcPrefix: "internal", testDir: "tests", minCoverage: 80,
		extraTests: gocover.ExtraTests{pkgRel: "./tests/shared/..."},
	}
	if res := run.checkPackage(pkgName, ctx); !res.passed {
		t.Errorf("expected pass: %s", res.output)
	}
	want := []string{pkgName, "./tests/shared/...", "./tests/foo"}
	if !slices.Equal(ran, want) {
		t.Errorf("ran %v, want %v", ran, want)
	}
}
