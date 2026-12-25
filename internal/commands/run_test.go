package commands

import (
	"os"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestCommands_RunTools(t *testing.T) {
	for _, args := range []string{
		"coverage --no-html foo",
		"covgate",
		"covratchet",
		"deps update",
		"lint --no-golangci",
		"tag current",
		"tag latest",
		"tag latest v",
		"tag previous",
		"tag previous v",
		"test -- -v",
	} {
		t.Run(args, func(t *testing.T) {
			testutil.MakePkgDirs(t)
			testutil.FakeTool(t, "go", "")
			testutil.FakeTool(t, "git", "echo v1.2.3\n")
			if err := execute(args); err != nil {
				t.Errorf("tools succeed: %v", err)
			}

			testutil.FakeTool(t, "go", "exit 1\n")
			testutil.FakeTool(t, "git", "exit 1\n")
			if err := execute(args); err == nil {
				t.Error("tools fail: expected error")
			}
		})
	}
}

func TestCheckCommand_FailsOnViolations(t *testing.T) {
	testutil.MakePkgDirs(t, "foo")
	source := []byte("package foo\n\nfunc f() {\n\tg(\n\t\t1,\n\t)\n}\n")
	if err := os.WriteFile("foo/foo.go", source, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := execute("check --path foo --rule collapse"); err == nil {
		t.Error("expected error for a violation")
	}
	if err := execute("check --path foo --rule collapse --fix"); err != nil {
		t.Errorf("fixed violation: %v", err)
	}
	if err := execute("check --path foo --rule nonexistent"); err == nil {
		t.Error("expected error for an unknown rule")
	}
}

func execute(args string) error {
	root := NewRootCommand()
	root.SetArgs(strings.Fields(args))
	return root.Execute()
}
