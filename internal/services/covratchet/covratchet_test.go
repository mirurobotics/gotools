package covratchet

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestWriteCovgate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".covgate")

	if err := writeCovgate(path, 85.5); err != nil {
		t.Fatal(err)
	}

	//nolint:gosec // G304: test file read
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "85.5\n" {
		t.Errorf("wrote %q, want %q", got, "85.5\n")
	}
}

func TestTable_Header(t *testing.T) {
	var buf bytes.Buffer
	table().WriteHeader(&buf, 0)
	out := buf.String()

	cols := []string{"STATUS", "PREVIOUS", "CURRENT", "PACKAGE"}
	for _, col := range cols {
		if !strings.Contains(out, col) {
			t.Errorf("output missing column %q", col)
		}
	}
	if !strings.Contains(out, "------") {
		t.Error("output missing separator line")
	}
}

func TestWriteCovgate_Error(t *testing.T) {
	err := writeCovgate("/nonexistent/dir/.covgate", 50.0)
	if err == nil {
		t.Error("expected error writing to bad dir")
	}
}

const (
	modName = "example.com/mod"
	pkgName = "example.com/mod/internal/foo"
	pkgRel  = "internal/foo"
)

func TestRatchetPackage_MeasureError(t *testing.T) {
	testutil.WriteCovgateFile(t, testutil.MakePkgDir(t, pkgRel), "80.0\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{
		measure: func(string, []string) (gocover.Measurement, error) {
			//nolint:exhaustruct // test uses partial initialization
			return gocover.Measurement{Output: []byte("boom")}, errors.New("exit 1")
		},
	}

	res := run.ratchetPackage(pkgName, ctx80())
	if res.updated != 0 || res.unchanged != 0 || res.failed != 1 {
		t.Errorf("got (%d,%d,%d), want (0,0,1)", res.updated, res.unchanged, res.failed)
	}
	want := "FAIL       80.0%         \u2014  internal/foo (exit 1)\n\nboom\n"
	if res.output != want {
		t.Errorf("got %q, want %q", res.output, want)
	}
}

func TestRatchetPackage_New(t *testing.T) {
	for relPkg, coverage := range map[gocover.RelPkgPath]float64{
		"at-min": 80, "above-min": 85,
	} {
		path := filepath.Join(testutil.MakePkgDir(t, relPkg), ".covgate")
		//nolint:exhaustruct // test uses partial initialization
		run := runner{measure: fakeMeasure(coverage)}
		res := run.ratchetPackage(modName+"/"+relPkg, ctx80())
		if res.updated != 1 || !strings.Contains(res.output, "NEW            \u2014") {
			t.Errorf("%s: updated = %d: %s", relPkg, res.updated, res.output)
		}
		//nolint:gosec // G304: test file read
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf("%.1f\n", coverage); string(data) != want {
			t.Errorf("%s: .covgate = %q, want %q", relPkg, data, want)
		}
	}
}

type resultRow = string

func TestRatchetPackage_New_Skip(t *testing.T) {
	const (
		belowMin = "SKIP           \u2014     79.9%  " +
			"internal/foo (below min_coverage 80.0)\n"
		noStatements = "SKIP           \u2014         \u2014  " +
			"internal/foo (no statements)\n"
	)
	for want, measured := range map[resultRow]gocover.Measurement{
		belowMin:     {Coverage: 79.9, HasStatements: true, Output: nil},
		noStatements: {Coverage: 0, HasStatements: false, Output: nil},
	} {
		path := filepath.Join(testutil.MakePkgDir(t, pkgRel), ".covgate")
		//nolint:exhaustruct // test uses partial initialization
		run := runner{measure: func(string, []string) (gocover.Measurement, error) {
			return measured, nil
		}}
		res := run.ratchetPackage(pkgName, ctx80())
		if res.updated != 0 || res.unchanged != 1 || res.failed != 0 {
			t.Errorf("%s: got %+v, want only unchanged", want, res)
		}
		if res.output != want {
			t.Errorf("got %q, want %q", res.output, want)
		}
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: stat .covgate = %v, want no file", want, err)
		}
	}
}

func TestRatchetPackage_Existing_NoStatements(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "90.0\n")
	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: func(string, []string) (gocover.Measurement, error) {
		return gocover.Measurement{}, nil
	}}
	res := run.ratchetPackage(pkgName, ctx80())
	want := "SKIP       90.0%         \u2014  internal/foo (no statements)\n"
	if res.updated != 0 || res.output != want {
		t.Errorf("updated = %d: %q", res.updated, res.output)
	}
	if current, err := gocover.LookupThreshold(dir); err != nil || current != 90 {
		t.Errorf("LookupThreshold() = %v, %v, want 90", current, err)
	}
}

func TestRatchetPackage_Existing_BelowMin(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "50.0\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(60.0)}

	res := run.ratchetPackage(pkgName, ctx80())
	if res.updated != 0 || res.unchanged != 1 || res.failed != 0 {
		t.Errorf("got (%d,%d,%d), want (0,1,0)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "SKIP       50.0%     60.0%") {
		t.Errorf("missing previous score: %q", res.output)
	}
	if current, err := gocover.LookupThreshold(dir); err != nil || current != 50 {
		t.Errorf("LookupThreshold() = %v, %v, want 50", current, err)
	}
}

func TestRatchetPackage_FromZero(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "0\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, ctx80())
	if res.updated != 1 || res.unchanged != 0 || res.failed != 0 {
		t.Errorf("got (%d,%d,%d), want (1,0,0)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "UP") {
		t.Errorf("missing UP: %s", res.output)
	}

	path := filepath.Join(dir, ".covgate")
	//nolint:gosec // G304: test file read
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "85.0\n" {
		t.Errorf(".covgate = %q, want %q", got, "85.0\n")
	}
}

func TestRatchetPackage_Up(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "70.0\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, ctx80())
	if res.updated != 1 || res.unchanged != 0 || res.failed != 0 {
		t.Errorf("got (%d,%d,%d), want (1,0,0)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "UP         70.0%     85.0%") {
		t.Errorf("missing UP: %s", res.output)
	}

	path := filepath.Join(dir, ".covgate")
	//nolint:gosec // G304: test file read
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "85.0\n" {
		t.Errorf(".covgate = %q, want %q", got, "85.0\n")
	}
}

func TestRatchetPackage_Up_WriteError(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "70.0\n")

	covFile := filepath.Join(dir, ".covgate")
	//nolint:gosec // G302: test file permissions
	if err := os.Chmod(covFile, 0o444); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: test file permissions
	t.Cleanup(func() { _ = os.Chmod(covFile, 0o644) })

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, ctx80())
	if res.updated != 0 || res.unchanged != 0 || res.failed != 1 {
		t.Errorf("got (%d,%d,%d), want (0,0,1)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "FAIL       70.0%     85.0%") {
		t.Errorf("missing FAIL: %s", res.output)
	}
}

func TestRatchetPackage_CorruptedCovgate(t *testing.T) {
	for _, content := range []string{"notanumber\n", ""} {
		t.Run(content, func(t *testing.T) {
			dir := testutil.MakePkgDir(t, pkgRel)
			testutil.WriteCovgateFile(t, dir, content)

			//nolint:exhaustruct // test uses partial initialization
			run := runner{measure: fakeMeasure(85.0)}

			res := run.ratchetPackage(pkgName, ctx80())
			if res.updated != 0 || res.unchanged != 0 || res.failed != 1 {
				t.Errorf(
					"got (%d,%d,%d), want (0,0,1)",
					res.updated, res.unchanged, res.failed,
				)
			}
			if !strings.Contains(res.output, "FAIL") {
				t.Errorf("missing FAIL in output: %s", res.output)
			}

			//nolint:gosec // G304: test file read
			data, err := os.ReadFile(filepath.Join(dir, ".covgate"))
			if err != nil {
				t.Fatal(err)
			}
			if got := string(data); got != content {
				t.Errorf(".covgate was overwritten: got %q, want %q", got, content)
			}
		})
	}
}

func TestRatchetPackage_Ok(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "90.0\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, ctx80())
	if res.updated != 0 || res.unchanged != 1 || res.failed != 0 {
		t.Errorf("got (%d,%d,%d), want (0,1,0)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "OK         90.0%     85.0%") {
		t.Errorf("missing OK: %s", res.output)
	}
}

func fakeMeasure(cov float64) func(string, []string) (gocover.Measurement, error) {
	return func(string, []string) (gocover.Measurement, error) {
		return gocover.Measurement{Coverage: cov, HasStatements: true, Output: nil}, nil
	}
}

func ctx80() ratchetCtx {
	return ratchetCtx{
		module: modName, srcPrefix: "", testDir: "", extraTests: nil, minCoverage: 80,
	}
}
