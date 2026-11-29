package covgate

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestRun_Parallelism(t *testing.T) {
	testutil.MakePkgDirs(t, "pkg/a", "pkg/b", "pkg/c")
	out := runPkgs(t, false, "pkg/a", "pkg/b", "pkg/c")
	testutil.AssertInOrder(t, out, "pkg/a", "pkg/b", "pkg/c")
}

func TestRun_EmitsProgress(t *testing.T) {
	testutil.MakePkgDirs(t, "pkg/a", "pkg/b")
	out := runPkgs(t, true, "pkg/a", "pkg/b")
	for _, marker := range []string{"[1/2]", "[2/2]"} {
		if !testutil.HasLineWith(out, marker, "90.0%") {
			t.Errorf("expected %s progress line to include coverage data (90.0%%):\n%s",
				marker, out)
		}
	}
	if got := strings.Count(out, "STATUS"); got != 1 {
		t.Errorf("expected one STATUS header (progress IS the table); got %d:\n%s",
			got, out)
	}
	testutil.AssertInOrder(t, out, "Running 2 packages with parallelism=", "COUNT")
	testutil.AssertInOrder(t, out, "[1/2]", "All packages meet")
	testutil.AssertInOrder(t, out, "[2/2]", "All packages meet")
	testutil.AssertRowsOnce(t, out, "pkg/a", "pkg/b")
}

func runPkgs(t *testing.T, progress bool, rels ...string) string {
	t.Helper()
	pkgs := make([]string, 0, len(rels))
	for _, rel := range rels {
		pkgs = append(pkgs, modName+"/"+rel)
	}
	var buf bytes.Buffer
	//nolint:exhaustruct // test uses partial initialization
	job := runner{
		goModule:       func() (string, error) { return modName, nil },
		goListPackages: func(string) ([]string, error) { return pkgs, nil },
		measure:        fakeMeasure(90.0),
		progress:       gocover.Progress{Enabled: progress, Table: table()},
	}
	//nolint:exhaustruct // test uses partial initialization
	err := job.run(Opts{Out: &buf, DefaultThreshold: 80.0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return buf.String()
}
