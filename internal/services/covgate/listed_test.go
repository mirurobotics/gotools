package covgate

import (
	"errors"
	"io"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestRun_ListedPackages(t *testing.T) {
	testutil.MakePkgDirs(t, "listed", "gated")
	testutil.WriteCovgateFile(t, "gated", "90.0\n")
	errStop := errors.New("stop")
	//nolint:exhaustruct // test uses partial initialization
	job := runner{goModule: func() (string, error) { return "", errStop }}
	for pkg, want := range map[string][2]bool{
		"listed": {true, false}, "gated": {false, true},
		"./listed": {false, false}, "missing": {false, false},
	} {
		exempt, belowMin := min80(), min80()
		exempt.Exempt = map[string]string{pkg: "generated"}
		belowMin.BelowMin = []string{pkg}
		//nolint:exhaustruct // test uses partial initialization
		exemptErr := job.run(Opts{Out: io.Discard, Policy: exempt})
		//nolint:exhaustruct // test uses partial initialization
		belowMinErr := job.run(Opts{Out: io.Discard, Policy: belowMin})
		got := [2]bool{errors.Is(exemptErr, errStop), errors.Is(belowMinErr, errStop)}
		if got != want {
			t.Errorf("%q: valid = %v, got %v, %v", pkg, want, exemptErr, belowMinErr)
		}
	}
}
