package testutil

import (
	"os"
	"testing"
)

func TestRunGit_IgnoresCallersRepository(t *testing.T) {
	t.Setenv("GIT_DIR", "elsewhere")
	IsolateGit(t)
	t.Chdir(t.TempDir())
	RunGit(t, "init", "--quiet")
	if _, err := os.Stat(".git"); err != nil {
		t.Errorf("repository not created here: %v", err)
	}

	//nolint:exhaustruct // counts start at zero
	recorder := &RecordingTB{TB: t}
	RunGit(recorder, "no-such-command")
	if recorder.Failures != 1 {
		t.Errorf("failures = %d, want 1", recorder.Failures)
	}
}
