package gocover

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestGetThreshold(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name    string
		content string
		exists  bool
		want    Threshold
		wantErr bool
	}{
		{"valid", "95.5\n", true, Threshold{Percent: 95.5, Explicit: true}, false},
		{"zero", "0\n", true, Threshold{Percent: 0.0, Explicit: true}, false},
		{"missing file", "", false, Threshold{Percent: 80.0, Explicit: false}, false},
		{"empty file", "", true, Threshold{Percent: 0, Explicit: false}, true},
		{"malformed", "8O.5\n", true, Threshold{Percent: 0, Explicit: false}, true},
		{"spaces", "9 \r\n", true, Threshold{Percent: 9, Explicit: true}, false},
		{"not a number", "NaN\n", true, Threshold{Percent: 0, Explicit: false}, true},
		{"negative", "-0.1\n", true, Threshold{Percent: 0, Explicit: false}, true},
		{"over hundred", "100.1\n", true, Threshold{Percent: 0, Explicit: false}, true},
		{"hundred", "100.0\n", true, Threshold{Percent: 100.0, Explicit: true}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pkgDir := filepath.Join(dir, tc.name)
			//nolint:gosec // G301: test directory
			_ = os.MkdirAll(pkgDir, 0o755)

			if tc.exists {
				covFile := filepath.Join(pkgDir, ".covgate")
				//nolint:gosec // G306: test file
				_ = os.WriteFile(covFile, []byte(tc.content), 0o644)
			}

			got, err := GetThreshold(pkgDir, 80.0)
			if (err != nil) != tc.wantErr {
				t.Fatalf("GetThreshold() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("GetThreshold() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestLookupThreshold_Present(t *testing.T) {
	dir := t.TempDir()
	covFile := filepath.Join(dir, ".covgate")
	//nolint:gosec // G306: test file
	if err := os.WriteFile(covFile, []byte("61.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	val, err := LookupThreshold(dir)
	if err != nil {
		t.Fatalf("LookupThreshold() error = %v for present .covgate", err)
	}
	if val != 61.5 {
		t.Errorf("LookupThreshold() = %v, want 61.5", val)
	}
}

func TestLookupThreshold_Missing(t *testing.T) {
	dir := t.TempDir()

	val, err := LookupThreshold(dir)
	if err == nil {
		t.Error("expected an error for missing .covgate")
	}
	if val != 0 {
		t.Errorf("LookupThreshold() = %v, want 0", val)
	}
}

func TestLookupThreshold_Malformed(t *testing.T) {
	dir := t.TempDir()
	covFile := filepath.Join(dir, ".covgate")
	//nolint:gosec // G306: test file
	if err := os.WriteFile(covFile, []byte("not-a-number\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	val, err := LookupThreshold(dir)
	if err == nil {
		t.Error("expected an error for malformed .covgate")
	}
	if val != 0 {
		t.Errorf("LookupThreshold() = %v, want 0", val)
	}
}

func TestRelPkg(t *testing.T) {
	tests := []struct {
		name   string
		pkg    string
		module string
		want   string
	}{
		{"normal", "github.com/foo/bar/pkg/errs", "github.com/foo/bar", "pkg/errs"},
		{"root", "github.com/foo/bar", "github.com/foo/bar", "."},
		{"no match", "github.com/other/pkg", "github.com/foo/bar", "."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RelPkg(tc.pkg, tc.module)
			if got != tc.want {
				t.Errorf(
					"RelPkg(%q, %q) = %q, want %q",
					tc.pkg, tc.module, got, tc.want,
				)
			}
		})
	}
}

func TestBuildTestPaths(t *testing.T) {
	dir := t.TempDir()
	testDir := filepath.Join(dir, "tests", "errs")
	//nolint:gosec // G301: test directory
	_ = os.MkdirAll(testDir, 0o755)

	tests := []struct {
		name      string
		pkg       string
		relPkg    string
		srcPrefix string
		tDir      string
		extra     map[string]string
		wantLen   int
	}{
		{"no test dir", "mod/pkg/errs", "pkg/errs", "pkg", "", nil, 1},
		{"empty prefix", "mod/pkg/errs", "pkg/errs", "", dir + "/tests", nil, 1},
		{"with test dir", "mod/pkg/errs", "pkg/errs", "pkg", dir + "/tests", nil, 2},
		{"test dir missing", "mod/pkg/foo", "pkg/foo", "pkg", dir + "/tests", nil, 1},
		{
			"extra tests of another package", "mod/pkg/foo", "pkg/foo", "pkg", "",
			map[string]string{"pkg/errs": "./tests/..."},
			1,
		},
		{
			"extra and mirrored tests", "mod/pkg/errs", "pkg/errs", "pkg", dir + "/tests",
			map[string]string{"pkg/errs": "./tests/..."},
			3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildTestPaths(tc.pkg, tc.relPkg, tc.srcPrefix, tc.tDir, tc.extra)
			if len(got) != tc.wantLen {
				t.Errorf("len = %d, want %d: %v", len(got), tc.wantLen, got)
			}
		})
	}
}

func TestMeasure(t *testing.T) {
	makeGoProject(t)

	measured, err := Measure("testmod/mypkg", []string{"testmod/mypkg"})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	if measured.Coverage < 100.0 {
		t.Errorf("expected 100%%, got %.1f%%", measured.Coverage)
	}
}

func TestMeasureWithEnv_AppliesExtraEnv(t *testing.T) {
	makeGoProject(t)

	measured, err := MeasureWithEnv(
		"testmod/mypkg",
		[]string{"testmod/mypkg"},
		[]string{"GOMAXPROCS=1"},
	)
	if err != nil {
		t.Fatalf("MeasureWithEnv: %v", err)
	}
	if measured.Coverage < 100.0 {
		t.Errorf("expected 100%%, got %.1f%%", measured.Coverage)
	}
}

func TestMeasure_TestFailure(t *testing.T) {
	testSrc := "package mypkg\n\n" +
		"import \"testing\"\n\n" +
		"func TestFail(t *testing.T) " +
		"{ t.Fatal(\"fail\") }\n"
	testutil.WriteTestModule(t, "package mypkg\n", testSrc)
	measured, err := Measure("testmod/mypkg", []string{"testmod/mypkg"})
	if err == nil {
		t.Fatal("expected error from failing test")
	}
	if len(measured.Output) == 0 {
		t.Error("expected non-empty output")
	}
}

func TestNonEmptyLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"empty", "", 0},
		{"single", "hello", 1},
		{"with blanks", "a\n\nb\n\nc", 3},
		{"only blanks", "\n\n\n", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NonEmptyLines(tc.input)
			if len(got) != tc.want {
				t.Errorf("len = %d, want %d", len(got), tc.want)
			}
		})
	}
}
