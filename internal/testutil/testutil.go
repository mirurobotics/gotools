package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// MakePkgDir chdirs into a temp dir and creates rel, returning its path.
func MakePkgDir(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(MakePkgDirs(t, rel), rel)
}

// WriteCovgateFile writes a .covgate threshold file in the given directory.
func WriteCovgateFile(t *testing.T, dir, val string) {
	t.Helper()
	path := filepath.Join(dir, ".covgate")
	//nolint:gosec // G306: test file
	err := os.WriteFile(path, []byte(val), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

// AssertInOrder checks that each string appears in out, in the given order.
func AssertInOrder(t testing.TB, out string, ordered ...string) {
	t.Helper()
	prev, prevIdx := "", -1
	for _, str := range ordered {
		idx := strings.Index(out, str)
		if idx < 0 {
			t.Errorf("output missing %q:\n%s", str, out)
			return
		}
		if idx <= prevIdx {
			t.Errorf(
				"expected %q (%d) after %q (%d):\n%s", str, idx, prev, prevIdx, out,
			)
		}
		prev, prevIdx = str, idx
	}
}

// AssertRowsOnce checks that each package ends exactly one line of out.
func AssertRowsOnce(t testing.TB, out string, pkgs ...string) {
	t.Helper()
	for _, pkg := range pkgs {
		if got := strings.Count(out, pkg+"\n"); got != 1 {
			t.Errorf("expected %s row once, got %d:\n%s", pkg, got, out)
		}
	}
}

type filePath = string

// WriteTestModule chdirs into a temp module whose mypkg holds lib and test.
func WriteTestModule(t *testing.T, lib, test string) {
	t.Helper()
	tmp := MakePkgDirs(t, "mypkg")
	pkg := filepath.Join(tmp, "mypkg")
	files := map[filePath]string{
		filepath.Join(tmp, "go.mod"):      "module testmod\n\ngo 1.23\n",
		filepath.Join(pkg, "lib.go"):      lib,
		filepath.Join(pkg, "lib_test.go"): test,
	}
	for path, content := range files {
		//nolint:gosec // G306: test file
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// MakePkgDirs chdirs into a temp dir, creates each rel in it, and returns the dir.
func MakePkgDirs(t *testing.T, rels ...string) string {
	t.Helper()
	tmp := t.TempDir()
	t.Chdir(tmp)
	for _, rel := range rels {
		//nolint:gosec // G301: test directory
		if err := os.MkdirAll(filepath.Join(tmp, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return tmp
}

// HasLineWith reports whether one line of out contains both marker and contains.
func HasLineWith(out, marker, contains string) bool {
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, marker) && strings.Contains(line, contains) {
			return true
		}
	}
	return false
}

// FakeTool puts a shell script called name first on the PATH.
func FakeTool(t *testing.T, name, body string) {
	t.Helper()
	dir := t.TempDir()
	script := []byte("#!/bin/sh\n" + body)
	//nolint:gosec // G306: test executable
	if err := os.WriteFile(filepath.Join(dir, name), script, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// RecordingTB counts Errorf and Fatalf calls instead of failing; Fatalf returns.
type RecordingTB struct {
	testing.TB
	Failures int
}

func (r *RecordingTB) Helper() {}

func (r *RecordingTB) Errorf(string, ...any) { r.Failures++ }

func (r *RecordingTB) Fatalf(string, ...any) { r.Failures++ }
