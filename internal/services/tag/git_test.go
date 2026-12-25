package tag

import (
	"io"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestGitBackedHelpers(t *testing.T) {
	initRepo(t)
	testutil.RunGit(t, "tag", "v1.2.0")
	testutil.RunGit(t, "tag", "v1.10.0")
	testutil.RunGit(t, "tag", "v1.11.0-rc1")

	tags, err := GitTags(nil)
	if err != nil {
		t.Fatalf("GitTags: %v", err)
	}
	if len(tags) != 3 {
		t.Errorf("GitTags = %v, want 3 tags", tags)
	}
	if got, err := Previous("v", io.Discard); err != nil || got != "v1.10.0" {
		t.Errorf("Previous = %q, %v; want v1.10.0", got, err)
	}
	if got, err := Latest("v", io.Discard); err != nil || got != "v1.11.0-rc1" {
		t.Errorf("Latest = %q, %v; want v1.11.0-rc1", got, err)
	}
	if got, err := Current(nil); err != nil || !slices.Contains(tags, got) {
		t.Errorf("Current = %q, %v; want one of %v", got, err, tags)
	}
}

func TestGitBackedHelpers_Errors(t *testing.T) {
	initRepo(t)
	if _, err := Current(io.Discard); err == nil {
		t.Error("Current: want error when HEAD has no tag")
	}
	enterDir(t, t.TempDir())
	if _, err := GitTags(io.Discard); err == nil {
		t.Error("GitTags: want error outside a git repository")
	}
}

func initRepo(t *testing.T) {
	t.Helper()
	testutil.IsolateGit(t)
	enterDir(t, t.TempDir())
	testutil.RunGit(t, "init", "-q")
	testutil.RunGit(t,
		"-c", "user.name=test", "-c", "user.email=test@example.com",
		"commit", "-q", "--allow-empty", "-m", "init",
	)
}

func enterDir(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	t.Chdir(dir)
}
