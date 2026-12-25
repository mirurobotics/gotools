package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestCommands_RunTools(t *testing.T) {
	const (
		goPrintsArgs  = "echo \"go $*\"\n"
		gitPrintsTags = "if [ \"$1\" = tag ]; then\n" +
			"echo x1.0.0; echo x1.1.0-rc1; echo v9.0.0\n" +
			"else echo \"git $*\"; fi\n"
	)
	tests := []struct {
		args, want, skipped string
	}{
		{
			"coverage --no-html foo",
			"go test -coverprofile=coverage.out -coverpkg=./pkg/foo ./pkg/foo\n",
			"-html",
		},
		{"deps update", "go get -u ./...\n", ""},
		{"lint --no-golangci --deadcode=false", "go mod tidy\n", "golangci-lint"},
		{"tag current", "git describe --exact-match --tags HEAD\n", ""},
		{"tag latest", "v9.0.0\n", ""},
		{"tag latest x", "x1.1.0-rc1\n", ""},
		{"tag previous", "v9.0.0\n", ""},
		{"tag previous x", "x1.0.0\n", ""},
		{"test -- -v", "go test ./... -v\n", ""},
	}
	for _, tc := range tests {
		t.Run(tc.args, func(t *testing.T) {
			testutil.MakePkgDirs(t)
			testutil.FakeTool(t, "go", goPrintsArgs)
			testutil.FakeTool(t, "git", gitPrintsTags)
			out, err := execute(t, tc.args)
			if err != nil || !strings.Contains(out, tc.want) {
				t.Errorf("output = %q, %v; want %q", out, err, tc.want)
			}
			if tc.skipped != "" && strings.Contains(out, tc.skipped) {
				t.Errorf("output = %q, want no %q", out, tc.skipped)
			}

			testutil.FakeTool(t, "go", "exit 1\n")
			testutil.FakeTool(t, "git", "exit 1\n")
			if _, err := execute(t, tc.args); err == nil {
				t.Error("tools fail: expected error")
			}
		})
	}
}

func TestCommands_CoverageThresholds(t *testing.T) {
	testutil.WriteTestModule(t, "package mypkg\n\nfunc F() int { return 1 }\n",
		"package mypkg\n\nimport \"testing\"\n\nfunc TestF(*testing.T) { F() }\n")
	testutil.WriteCovgateFile(t, "mypkg", "90.0\n")

	out, err := execute(t, "covgate")
	if err == nil {
		t.Error("covgate: expected error for a loose .covgate")
	}
	testutil.AssertInOrder(t, out, "LOOSE", "90.0%", "mypkg", "update .covgate")
	out, err = execute(t, "covratchet")
	if err != nil {
		t.Fatal(err)
	}
	testutil.AssertInOrder(t, out, "UP", "90.0%", "100.0%", "mypkg")
	if _, err := execute(t, "covgate"); err != nil {
		t.Errorf("covgate after covratchet: %v", err)
	}
}

func execute(t *testing.T, args string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	root := NewRootCommand()
	root.SetOut(&out)
	root.SetArgs(strings.Fields(args))
	err := root.Execute()
	return out.String(), err
}
