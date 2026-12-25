package covgate

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/repoconfig"
	"github.com/mirurobotics/gotools/internal/testutil"
)

const baseConfig = "min_coverage: 90\n" +
	"coverage_exempt:\n  exempt: generated\n" +
	"coverage_below_min: [listed]\n"

func TestCompareWithBase(t *testing.T) {
	commitBase(t, baseConfig)

	tests := []struct {
		name    string
		pkg     string
		score   float64
		wantErr string
	}{
		{"kept score", "listed", 50, ""},
		{"raised score", "listed", 60, ""},
		{"lowered score", "listed", 49.9, "49.9 is below the 50.0 required"},
		{"newly listed at its .covgate", "gated", 40, ""},
		{"newly listed below its .covgate", "gated", 39.9, "below the 40.0 required"},
		{".covgate above the minimum", "strict", 90, ""},
		{"new package at the old minimum", "added", 90, ""},
		{"new package below the minimum", "added", 89.9, "below the 90.0 required"},
		{"previously exempt", "exempt", 0, ""},
		{"malformed .covgate", "malformed", 50, "parse HEAD:malformed/.covgate"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			policy := listBelowMin(t, tc.pkg, tc.score)
			assertErrContains(t, compareWithBase(policy, "HEAD"), tc.wantErr)
		})
	}
}

func TestCompareWithBase_NoConfigAtBase(t *testing.T) {
	commitBase(t, "")

	assertErrContains(t, compareWithBase(listBelowMin(t, "added", 80), "HEAD"), "")
	err := compareWithBase(listBelowMin(t, "added", 79.9), "HEAD")
	assertErrContains(t, err, "below the 80.0 required")
}

func TestCompareWithBase_InModuleSubdirectory(t *testing.T) {
	commitBase(t, baseConfig)
	t.Chdir("module")

	err := compareWithBase(listBelowMin(t, "listed", 30), "HEAD")
	assertErrContains(t, err, "")
}

func TestCompareWithBase_Errors(t *testing.T) {
	commitBase(t, "min_coverage: 10\n")

	policy := listBelowMin(t, "listed", 50)
	assertErrContains(t, compareWithBase(policy, "HEAD"), "min_coverage: 10")
	assertErrContains(t, compareWithBase(policy, "missing"), "git ls-tree missing")
}

func TestRun_ComparesWithBase(t *testing.T) {
	commitBase(t, baseConfig)

	//nolint:exhaustruct // test uses partial initialization
	job := runner{}
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{Policy: listBelowMin(t, "listed", 10), BaseRef: "HEAD"})
	assertErrContains(t, err, "below the 50.0 required")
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
	runGit(t, "init", "--quiet")
	runGit(t, "add", ".")
	runGit(
		t, "-c", "user.name=test", "-c", "user.email=test@example.com",
		"commit", "--quiet", "--message", "base",
	)
}

func runGit(t *testing.T, args ...string) {
	t.Helper()
	//nolint:gosec // G204: trusted test arguments
	cmd := exec.CommandContext(t.Context(), "git", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func listBelowMin(t *testing.T, pkg string, score float64) repoconfig.CoveragePolicy {
	t.Helper()
	testutil.WriteCovgateFile(t, pkg, fmt.Sprintf("%.1f\n", score))
	//nolint:exhaustruct // test uses partial initialization
	return repoconfig.CoveragePolicy{Min: 95, BelowMin: []string{pkg}}
}

func assertErrContains(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to contain %q", err, want)
	}
}
