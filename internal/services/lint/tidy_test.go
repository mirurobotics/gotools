package lint

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	tidyGoMod   = "module example.com/tidy\n\ngo 1.25\n"
	untidyGoMod = tidyGoMod + "\nrequire example.com/dep v0.0.0\n" +
		"\nreplace example.com/dep => ./dep\n"
)

func TestRunGoModTidy_CheckTidy(t *testing.T) {
	chdirModule(t, tidyGoMod)
	if err := RunGoModTidy(io.Discard, io.Discard, false); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunGoModTidy_CheckUntidy(t *testing.T) {
	chdirModule(t, untidyGoMod)
	var out bytes.Buffer
	if err := RunGoModTidy(&out, io.Discard, false); err == nil {
		t.Error("expected error for an untidy go.mod")
	}
	if !strings.Contains(out.String(), "-require example.com/dep") {
		t.Errorf("diff not written to out: %q", out.String())
	}
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != untidyGoMod {
		t.Errorf("check mode changed go.mod: %q", data)
	}
}

func TestRunGoModTidy_Fix(t *testing.T) {
	chdirModule(t, untidyGoMod)
	if err := RunGoModTidy(io.Discard, io.Discard, true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "require") {
		t.Errorf("go.mod not tidied: %q", data)
	}
}

func TestRunLintSteps_TidyFailureKeepsLaterSteps(t *testing.T) {
	body := "if [ \"$*\" = \"mod tidy -diff\" ]; then exit 1; fi\n"
	t.Setenv("PATH", filepath.Dir(writeScript(t, "go", body)))
	//nolint:exhaustruct // only testing the tidy and golangci steps
	opts := LintOpts{NoGofumpt: true, Out: io.Discard, Err: io.Discard}
	report, err := runLintSteps(opts)
	if err != nil {
		t.Fatalf("unexpected fatal error: %v", err)
	}
	if !slices.Equal(report.failures, []string{"go mod tidy"}) {
		t.Errorf("failures = %v, want [%q]", report.failures, "go mod tidy")
	}
	want := []string{"go mod tidy", "golangci-lint"}
	if got := timingNames(report.timings); !slices.Equal(got, want) {
		t.Errorf("timings = %v, want %v", got, want)
	}
}

func TestRunLintSteps_FixTidiesModule(t *testing.T) {
	chdirModule(t, untidyGoMod)
	//nolint:exhaustruct // only testing the go mod tidy step
	opts := LintOpts{
		DoFix:      true,
		NoGofumpt:  true,
		NoGolangci: true,
		Out:        io.Discard,
		Err:        io.Discard,
	}
	report, err := runLintSteps(opts)
	if err != nil || len(report.failures) != 0 {
		t.Fatalf("failures = %v, err = %v; want none", report.failures, err)
	}
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "require") {
		t.Errorf("go.mod not tidied: %q", data)
	}
}

func chdirModule(t *testing.T, goMod string) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("dep", 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join("dep", "go.mod"), "module example.com/dep\n\ngo 1.25\n")
	writeFile(t, "go.mod", goMod)
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
