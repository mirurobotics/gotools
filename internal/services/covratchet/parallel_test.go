package covratchet

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestRun_EmitsProgress(t *testing.T) {
	testutil.MakePkgDirs(t, "pkg/a", "pkg/b")
	testutil.WriteCovgateFile(t, "pkg/a", "80.0\n")
	testutil.WriteCovgateFile(t, "pkg/b", "80.0\n")
	out := runPkgs(t, "pkg/a", "pkg/b")
	for _, marker := range []string{"[1/2]", "[2/2]"} {
		if !testutil.HasLineWith(out, marker, "pkg/") {
			t.Errorf("expected %s progress line to include the package path:\n%s",
				marker, out)
		}
	}
	if got := strings.Count(out, "STATUS"); got != 1 {
		t.Errorf("expected one STATUS header (progress IS the table); got %d:\n%s",
			got, out)
	}
	testutil.AssertInOrder(t, out, "Running 2 packages with parallelism=", "COUNT")
	testutil.AssertInOrder(t, out, "[1/2]", "Done.")
	testutil.AssertInOrder(t, out, "[2/2]", "Done.")
	testutil.AssertRowsOnce(t, out, "pkg/a", "pkg/b")
}

func runPkgs(t *testing.T, rels ...string) string {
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
		table:          table(),
	}
	//nolint:exhaustruct // test uses partial initialization
	if err := job.run(Opts{Out: &buf}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return buf.String()
}
