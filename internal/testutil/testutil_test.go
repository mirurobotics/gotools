package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMakePkgDir(t *testing.T) {
	dir := MakePkgDir(t, "pkg/a")
	WriteCovgateFile(t, dir, "80.0\n")
	data, err := os.ReadFile(filepath.Join("pkg", "a", ".covgate"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "80.0\n" {
		t.Errorf(".covgate = %q, want %q", got, "80.0\n")
	}
}

func TestAssertInOrder(t *testing.T) {
	tests := []struct {
		name    string
		ordered []string
		want    int
	}{
		{"in order", []string{"one", "two"}, 0},
		{"out of order", []string{"two", "one"}, 1},
		{"missing", []string{"three"}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &RecordingTB{TB: t, Failures: 0}
			AssertInOrder(recorder, "one two", tc.ordered...)
			if recorder.Failures != tc.want {
				t.Errorf("failures = %d, want %d", recorder.Failures, tc.want)
			}
		})
	}
}

func TestAssertRowsOnce(t *testing.T) {
	recorder := &RecordingTB{TB: t, Failures: 0}
	AssertRowsOnce(recorder, "PASS once\nPASS twice\nPASS twice\n", "once")
	if recorder.Failures != 0 {
		t.Errorf("row printed once: failures = %d, want 0", recorder.Failures)
	}
	AssertRowsOnce(recorder, "PASS once\nPASS twice\nPASS twice\n", "twice", "none")
	if recorder.Failures != 2 {
		t.Errorf("repeated and missing rows: failures = %d, want 2", recorder.Failures)
	}
}

func TestWriteTestModule(t *testing.T) {
	WriteTestModule(t, "package mypkg\n", "package mypkg_test\n")
	for _, name := range []string{"go.mod", "mypkg/lib.go", "mypkg/lib_test.go"} {
		if _, err := os.Stat(name); err != nil {
			t.Error(err)
		}
	}
}

func TestHasLineWith(t *testing.T) {
	out := "[1/2] pkg/a\n[2/2] pkg/b\n"
	if !HasLineWith(out, "[1/2]", "pkg/a") {
		t.Error("want a match when both strings are on one line")
	}
	if HasLineWith(out, "[1/2]", "pkg/b") {
		t.Error("want no match when the strings are on different lines")
	}
}

func TestFakeTool(t *testing.T) {
	FakeTool(t, "mytool", "echo \"ran $*\"\n")
	out, err := exec.CommandContext(t.Context(), "mytool", "a", "b").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); got != "ran a b\n" {
		t.Errorf("output = %q, want %q", got, "ran a b\n")
	}
}

func TestRecordingTB(t *testing.T) {
	recorder := &RecordingTB{TB: t, Failures: 0}
	recorder.Fatalf("failed")
	if recorder.Failures != 1 {
		t.Errorf("failures = %d, want 1", recorder.Failures)
	}
}
