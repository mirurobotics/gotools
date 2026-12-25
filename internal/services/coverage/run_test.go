package coverage

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestRun(t *testing.T) {
	const testCmd = "test -coverprofile=coverage.out -coverpkg=./pkg/... " +
		"./pkg/... ./tests/..."
	tests := []struct {
		name   string
		noHTML bool
		want   []string
	}{
		{"summary only", true, []string{testCmd, "total: 90.0%"}},
		{
			"with HTML report", false,
			[]string{testCmd, "total: 90.0%", "tool cover -html=coverage.out"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testutil.MakePkgDirs(t)
			testutil.FakeTool(t, "go",
				"case \"$*\" in *-func=*) echo 'total: 90.0%' ;; "+
					"*) echo \"$*\" ;; esac\n")
			var out bytes.Buffer
			err := Run(Opts{
				SubPkg: "", SrcPrefix: "pkg", TestPrefix: "tests",
				NoHTML: tc.noHTML, Out: &out, Err: io.Discard,
			})
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Split(strings.TrimSpace(out.String()), "\n")
			if !slices.Equal(got, tc.want) {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRun_CommandFails(t *testing.T) {
	for _, failing := range []string{`test\ *`, "*-func=*", "*-html=*"} {
		t.Run(failing, func(t *testing.T) {
			testutil.MakePkgDirs(t)
			testutil.FakeTool(t, "go", "case \"$*\" in "+failing+") exit 1 ;; esac\n")
			//nolint:exhaustruct // nil writers fall back to the standard streams
			if err := Run(Opts{SrcPrefix: "pkg", TestPrefix: "tests"}); err == nil {
				t.Error("expected error")
			}
		})
	}
}
