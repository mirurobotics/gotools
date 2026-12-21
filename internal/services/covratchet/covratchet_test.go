package covratchet

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestReadCovgate(t *testing.T) {
	tests := []struct {
		name    string
		content string
		exists  bool
		want    string
	}{
		{"valid value", "85.5\n", true, "85.5"},
		{"zero", "0\n", true, "0"},
		{"missing file", "", false, ""},
		{"empty file", "", true, ""},
		{"with trailing space", "90.0  \n", true, "90.0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, ".covgate")
			if tc.exists {
				//nolint:gosec // G306: test file
				err := os.WriteFile(path, []byte(tc.content), 0o644)
				if err != nil {
					t.Fatal(err)
				}
			}
			got := readCovgate(path)
			if got != tc.want {
				t.Errorf("readCovgate() = %q, want %q", got, tc.want)
			}
		})
	}
}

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
	testutil.MakePkgDir(t, pkgRel)

	//nolint:exhaustruct // test uses partial initialization
	run := runner{
		measure: func(string, []string) (gocover.Measurement, error) {
			return gocover.Measurement{}, fmt.Errorf("tests failed")
		},
	}

	res := run.ratchetPackage(pkgName, modName, "", "")
	if res.updated != 0 || res.unchanged != 0 || res.failed != 1 {
		t.Errorf("got (%d,%d,%d), want (0,0,1)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "FAIL") {
		t.Errorf("missing FAIL: %s", res.output)
	}
}

func TestRatchetPackage_New(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, modName, "", "")
	if res.updated != 1 || res.unchanged != 0 || res.failed != 0 {
		t.Errorf("got (%d,%d,%d), want (1,0,0)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "NEW") {
		t.Errorf("missing NEW: %s", res.output)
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

func TestRatchetPackage_New_WriteError(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)

	//nolint:gosec // G302: test file permissions
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: test file permissions
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, modName, "", "")
	if res.updated != 0 || res.unchanged != 0 || res.failed != 1 {
		t.Errorf("got (%d,%d,%d), want (0,0,1)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "FAIL") {
		t.Errorf("missing FAIL: %s", res.output)
	}
}

func TestRatchetPackage_FromZero(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "0\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, modName, "", "")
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

	res := run.ratchetPackage(pkgName, modName, "", "")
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

	res := run.ratchetPackage(pkgName, modName, "", "")
	if res.updated != 0 || res.unchanged != 0 || res.failed != 1 {
		t.Errorf("got (%d,%d,%d), want (0,0,1)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "FAIL") {
		t.Errorf("missing FAIL: %s", res.output)
	}
}

func TestRatchetPackage_CorruptedCovgate(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "notanumber\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, modName, "", "")
	if res.updated != 0 || res.unchanged != 0 || res.failed != 1 {
		t.Errorf("got (%d,%d,%d), want (0,0,1)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "FAIL") {
		t.Errorf("missing FAIL in output: %s", res.output)
	}

	covFile := filepath.Join(dir, ".covgate")
	//nolint:gosec // G304: test file read
	data, err := os.ReadFile(covFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "notanumber\n" {
		t.Errorf(".covgate was overwritten: got %q, want %q", got, "notanumber\n")
	}
}

func TestRatchetPackage_Ok(t *testing.T) {
	dir := testutil.MakePkgDir(t, pkgRel)
	testutil.WriteCovgateFile(t, dir, "90.0\n")

	//nolint:exhaustruct // test uses partial initialization
	run := runner{measure: fakeMeasure(85.0)}

	res := run.ratchetPackage(pkgName, modName, "", "")
	if res.updated != 0 || res.unchanged != 1 || res.failed != 0 {
		t.Errorf("got (%d,%d,%d), want (0,1,0)", res.updated, res.unchanged, res.failed)
	}
	if !strings.Contains(res.output, "OK") {
		t.Errorf("missing OK: %s", res.output)
	}
}

func fakeMeasure(cov float64) func(string, []string) (gocover.Measurement, error) {
	return func(string, []string) (gocover.Measurement, error) {
		return gocover.Measurement{Coverage: cov, Output: nil}, nil
	}
}
