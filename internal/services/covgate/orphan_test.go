package covgate

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestRun_OrphanTests_RunsUnclaimedPackage(t *testing.T) {
	testutil.MakePkgDir(t, "internal/foo")

	var ranPaths [][]string
	job := orphanRunner(func(paths []string) ([]byte, error) {
		ranPaths = append(ranPaths, paths)
		return nil, nil
	})
	var patterns []string
	listTestPackages := job.goListTestPackages
	job.goListTestPackages = func(pattern string) ([]string, error) {
		patterns = append(patterns, pattern)
		return listTestPackages(pattern)
	}

	var buf bytes.Buffer
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{
		Out:              &buf,
		DefaultThreshold: 80.0,
		SrcPrefix:        "internal",
		TestDir:          "./tests",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(patterns) != 1 || patterns[0] != "./tests/..." {
		t.Errorf("expected one test-dir listing of ./tests/..., got %v", patterns)
	}
	if len(ranPaths) != 1 {
		t.Fatalf("expected exactly one orphan run, got %v", ranPaths)
	}
	if len(ranPaths[0]) != 1 || ranPaths[0][0] != "./tests/bar" {
		t.Errorf("expected orphan run of ./tests/bar, got %v", ranPaths[0])
	}
	assertOutput(t, buf.String(), []string{"tests/bar", "internal/foo"}, nil)
}

func TestRun_OrphanTests_FailureFailsGate(t *testing.T) {
	testutil.MakePkgDir(t, "internal/foo")

	job := orphanRunner(func([]string) ([]byte, error) {
		return []byte("--- FAIL: TestBroken\n"), fmt.Errorf("exit status 1")
	})

	var buf bytes.Buffer
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{
		Out:              &buf,
		DefaultThreshold: 80.0,
		SrcPrefix:        "internal",
		TestDir:          "./tests",
	})
	if err == nil {
		t.Fatal("expected error when an orphan test package fails")
	}
	out := buf.String()
	if !strings.Contains(out, "tests/bar (tests failed)") {
		t.Errorf("output missing orphan FAIL row: %s", out)
	}
	if !strings.Contains(out, "--- FAIL: TestBroken") {
		t.Errorf("output missing orphan test detail: %s", out)
	}
}

func TestRun_OrphanTests_NoTestDirSkipsLookup(t *testing.T) {
	testutil.MakePkgDir(t, "internal/foo")

	//nolint:exhaustruct // test uses partial initialization
	job := &runner{
		goModule: func() (string, error) { return modName, nil },
		goListPackages: func(string) ([]string, error) {
			return []string{modName + "/internal/foo"}, nil
		},
		goListTestPackages: func(string) ([]string, error) {
			t.Error("goListTestPackages must not be called without --test-dir")
			return nil, nil
		},
		measure: fakeMeasure(90.0),
	}

	var buf bytes.Buffer
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{Out: &buf, DefaultThreshold: 80.0, SrcPrefix: "internal"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRun_OrphanTests_ClaimedPackageNotDuplicated(t *testing.T) {
	testutil.MakePkgDir(t, "internal/foo")

	job := orphanRunner(func(paths []string) ([]byte, error) {
		if len(paths) == 1 && paths[0] == "./tests/foo" {
			t.Errorf("claimed test package scheduled as orphan: %v", paths)
		}
		return nil, nil
	})

	var buf bytes.Buffer
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{
		Out:              &buf,
		DefaultThreshold: 80.0,
		SrcPrefix:        "internal",
		TestDir:          "./tests",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRun_OrphanTests_ListedOrphanRunsOnceTestOnly(t *testing.T) {
	testutil.MakePkgDir(t, "internal/foo")

	var ranPaths [][]string
	job := orphanRunner(func(paths []string) ([]byte, error) {
		ranPaths = append(ranPaths, paths)
		return nil, nil
	})
	job.goListPackages = func(string) ([]string, error) {
		return []string{modName + "/internal/foo", modName + "/tests/bar"}, nil
	}
	var measured []string
	job.measure = func(pkg string, _ []string) (gocover.Measurement, error) {
		measured = append(measured, pkg)
		return gocover.Measurement{Coverage: 90.0, Output: nil}, nil
	}

	var buf bytes.Buffer
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{
		Out:              &buf,
		DefaultThreshold: 80.0,
		SrcPrefix:        "internal",
		TestDir:          "./tests",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(ranPaths) != 1 || len(ranPaths[0]) != 1 || ranPaths[0][0] != "./tests/bar" {
		t.Errorf("expected one test-only run of ./tests/bar, got %v", ranPaths)
	}
	if len(measured) != 1 || measured[0] != modName+"/internal/foo" {
		t.Errorf("expected only internal/foo measured, got %v", measured)
	}
}

func orphanRunner(runTests func([]string) ([]byte, error)) *runner {
	//nolint:exhaustruct // test uses partial initialization
	run := &runner{
		goModule: func() (string, error) { return modName, nil },
		goListPackages: func(string) ([]string, error) {
			return []string{modName + "/internal/foo", modName + "/cmd/tool"}, nil
		},
		goListTestPackages: func(string) ([]string, error) {
			return []string{modName + "/tests/foo", modName + "/tests/bar"}, nil
		},
		measure:  fakeMeasure(90.0),
		runTests: runTests,
	}
	return run
}

func TestFindOrphanTests_EmptySrcPrefixOrphansAll(t *testing.T) {
	//nolint:exhaustruct // test uses partial initialization
	run := &runner{
		goListTestPackages: func(string) ([]string, error) {
			return []string{modName + "/tests/foo"}, nil
		},
	}

	//nolint:exhaustruct // test uses partial initialization
	orphans, err := run.findOrphanTests(
		[]string{modName + "/internal/foo"}, modName,
		Opts{TestDir: "tests", SrcPrefix: ""},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(orphans) != 1 || orphans[0] != modName+"/tests/foo" {
		t.Errorf("expected tests/foo orphaned with no src-prefix, got %v", orphans)
	}
}

func TestRun_OrphanTests_ListError(t *testing.T) {
	testutil.MakePkgDir(t, "internal/foo")

	//nolint:exhaustruct // test uses partial initialization
	job := &runner{
		goModule: func() (string, error) { return modName, nil },
		goListPackages: func(string) ([]string, error) {
			return []string{modName + "/internal/foo"}, nil
		},
		goListTestPackages: func(string) ([]string, error) {
			return nil, fmt.Errorf("go list failed")
		},
		measure: fakeMeasure(90.0),
	}

	var buf bytes.Buffer
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{
		Out:              &buf,
		DefaultThreshold: 80.0,
		SrcPrefix:        "internal",
		TestDir:          "./tests",
	})
	if err == nil {
		t.Fatal("expected error when the test-dir listing fails")
	}
}
