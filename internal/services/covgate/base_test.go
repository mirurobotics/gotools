package covgate

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/repoconfig"
	"github.com/mirurobotics/gotools/internal/testutil"
)

const baseConfig = "min_coverage: 90\n" +
	"coverage_exempt:\n  exempt: generated\n" +
	"coverage_below_min: [listed]\n"

func TestCheckPackage_ComparesWithBase(t *testing.T) {
	commitBase(t, baseConfig)

	tests := []struct {
		name  string
		pkg   string
		score float64
		want  string
	}{
		{"kept score", "listed", 50, "PASS"},
		{"raised score", "listed", 60, "PASS"},
		{"lowered score", "listed", 49.96, "49.96 is below the 50 required at HEAD"},
		{"newly listed at its .covgate", "gated", 40, "PASS"},
		{"newly listed below its .covgate", "gated", 39.9, "below the 40 required"},
		{".covgate above the minimum", "strict", 90, "PASS"},
		{"new package at the old minimum", "added", 90, "PASS"},
		{"new package below the minimum", "added", 89.9, "below the 90 required"},
		{"previously exempt", "exempt", 0, "PASS"},
		{"malformed .covgate", "malformed", 50, "parse HEAD:malformed/.covgate"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testutil.WriteCovgateFile(t, tc.pkg, fmt.Sprintf("%v\n", tc.score))
			out := runAgainstBase(t, "HEAD", tc.score, tc.pkg)
			testutil.AssertInOrder(t, out, tc.want)
		})
	}
}

func TestRun_ReportsEveryLoweredScore(t *testing.T) {
	commitBase(t, "")
	testutil.WriteCovgateFile(t, "listed", "10\n")
	testutil.WriteCovgateFile(t, "added", "79.9\n")

	out := runAgainstBase(t, "HEAD", 79.9, "listed", "added")
	for _, want := range []string{
		"listed (.covgate 10 is below the 50", "added (.covgate 79.9 is below the 80",
	} {
		testutil.AssertInOrder(t, out, want)
	}
}

func TestFindRequirement_ComparesListedPackagesOnly(t *testing.T) {
	commitBase(t, baseConfig)
	policy := min80()
	policy.BelowMin = []string{"listed"}
	//nolint:exhaustruct // test uses partial initialization
	base, err := loadBasePolicy(Opts{Policy: policy, BaseRef: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	//nolint:exhaustruct // test uses partial initialization
	ctx := checkPackageCtx{policy: policy, base: base}
	required, err := findRequirement("added", ctx)
	if err != nil || required.percent != 80 {
		t.Errorf("unlisted package: requirement = %+v, %v; want 80", required, err)
	}
}

func TestRun_ComparesWithBaseInModuleSubdirectory(t *testing.T) {
	commitBase(t, baseConfig)
	t.Chdir("module")

	out := runAgainstBase(t, "HEAD", 30, "listed")
	testutil.AssertInOrder(t, out, "PASS")
}

func TestRun_BaseErrors(t *testing.T) {
	commitBase(t, "min_coverage: 10\n")

	out := runAgainstBase(t, "HEAD", 50, "listed")
	testutil.AssertInOrder(t, out, "min_coverage: 10")
	out = runAgainstBase(t, "missing", 50, "listed")
	testutil.AssertInOrder(t, out, "git ls-tree missing")
	out = runAgainstBase(t, "HEAD", 90)
	testutil.AssertInOrder(t, out, "All packages meet")

	testutil.FakeTool(t, "git", "[ \"$1\" = ls-tree ] && echo gotools.yaml\n")
	out = runAgainstBase(t, "HEAD", 50, "listed")
	testutil.AssertInOrder(t, out, "git show HEAD:./gotools.yaml")
	testutil.FakeTool(t, "git", "[ \"$4\" = gotools.yaml ]\n")
	out = runAgainstBase(t, "HEAD", 50, "listed")
	testutil.AssertInOrder(t, out, "git ls-tree HEAD listed/.covgate")
}

func commitBase(t *testing.T, config string) {
	t.Helper()
	testutil.MakePkgDirs(t,
		"listed", "gated", "strict", "malformed", "added", "exempt", "module/listed")
	testutil.WriteCovgateFile(t, "listed", "50.0\n")
	testutil.WriteCovgateFile(t, "module/listed", "30.0\n")
	testutil.WriteCovgateFile(t, "gated", "40.0\n")
	testutil.WriteCovgateFile(t, "strict", "100.0\n")
	testutil.WriteCovgateFile(t, "malformed", "8O.5\n")
	files := map[string]string{"module/gotools.yaml": "coverage_below_min: [listed]\n"}
	if config != "" {
		files[repoconfig.FileName] = config
	}
	for path, content := range files {
		//nolint:gosec // G306: test file
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	testutil.IsolateGit(t)
	testutil.RunGit(t, "init", "--quiet")
	testutil.RunGit(t, "add", ".")
	testutil.RunGit(
		t, "-c", "user.name=test", "-c", "user.email=test@example.com",
		"commit", "--quiet", "--message", "base",
	)
}

func runAgainstBase(t *testing.T, ref string, coverage float64, pkgs ...string) string {
	t.Helper()
	paths := make([]string, len(pkgs))
	for i, pkg := range pkgs {
		paths[i] = modName + "/" + pkg
	}
	//nolint:exhaustruct // test uses partial initialization
	job := runner{
		goModule:       func() (string, error) { return modName, nil },
		goListPackages: func(string) ([]string, error) { return paths, nil },
		measure:        fakeMeasure(coverage),
	}
	var out bytes.Buffer
	policy := repoconfig.CoveragePolicy{Min: 95, Exempt: nil, BelowMin: pkgs}
	//nolint:exhaustruct // test uses partial initialization
	if err := job.run(Opts{Out: &out, Policy: policy, BaseRef: ref}); err != nil {
		_, _ = fmt.Fprintln(&out, err)
	}
	return out.String()
}
