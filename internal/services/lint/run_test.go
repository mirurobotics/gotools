package lint

import (
	"bytes"
	"io"
	"slices"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter"
	"github.com/mirurobotics/gotools/internal/testutil"
)

const collapsible = "package foo\n\nfunc f() {\n\tg(\n\t\t1,\n\t)\n}\n"

func TestRunCheck(t *testing.T) {
	testutil.MakePkgDirs(t, "foo")
	writeFile(t, "foo/foo.go", collapsible)
	check := func(flags LinterFlags) (linter.Summary, error) {
		return RunCheck(CheckOpts{
			Path: "foo", DoFix: false, LinterFlags: flags, Out: nil, Err: nil,
		})
	}

	want := linter.Summary{Diags: 1, FilesFixed: 0}
	if summary, err := check(collapseFlags()); err != nil || summary != want {
		t.Errorf("RunCheck() = %+v, %v; want %+v", summary, err, want)
	}
	//nolint:exhaustruct // only testing rule
	if _, err := check(LinterFlags{Rule: "nonexistent"}); err == nil {
		t.Error("expected error for unknown rule")
	}
}

func TestRunLintSteps_CustomLinter(t *testing.T) {
	testutil.MakePkgDirs(t, "foo")
	writeFile(t, "foo/foo.go", collapsible)
	opts := customLinterOpts("foo, ,")

	report, err := runLintSteps(opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"custom linter"}; !slices.Equal(report.failures, want) {
		t.Errorf("check: failures = %v, want %v", report.failures, want)
	}

	opts.DoFix = true
	report, err = runLintSteps(opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.failures) != 0 {
		t.Errorf("fix: failures = %v, want none", report.failures)
	}
}

func TestRunLint_CustomLinterFails(t *testing.T) {
	testutil.MakePkgDirs(t, "foo")
	writeFile(t, "foo/foo.go", collapsible)
	unknownRule := customLinterOpts("foo")
	unknownRule.Rule = "nonexistent"
	for name, opts := range map[string]LintOpts{
		"violations":   customLinterOpts("foo"),
		"missing path": customLinterOpts("missing"),
		"unknown rule": unknownRule,
	} {
		if err := RunLint(opts); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestRunLint_GofumptFails(t *testing.T) {
	testutil.FakeTool(t, "go", "exit 1\n")
	opts := customLinterOpts("")
	opts.NoGofumpt = false
	for _, doFix := range []bool{false, true} {
		opts.DoFix = doFix
		if err := RunLint(opts); err == nil {
			t.Errorf("fix=%v: expected error", doFix)
		}
	}
}

func customLinterOpts(paths string) LintOpts {
	//nolint:exhaustruct // only the custom linter runs
	return LintOpts{
		Paths: paths, LinterFlags: collapseFlags(),
		NoGofumpt: true, NoTidy: true, NoGolangci: true,
		Out: io.Discard, Err: io.Discard,
	}
}

func collapseFlags() LinterFlags {
	//nolint:exhaustruct // only the collapse rule runs
	return LinterFlags{Rule: "collapse", MaxLineWidth: 88, TabWidth: 4}
}

func TestRunGofumpt_Check(t *testing.T) {
	testutil.FakeTool(t, "go", "")
	if err := RunGofumpt(io.Discard, io.Discard, false); err != nil {
		t.Errorf("formatted files: %v", err)
	}

	testutil.FakeTool(t, "go", "echo foo.go\n")
	var out bytes.Buffer
	if err := RunGofumpt(&out, io.Discard, false); err == nil {
		t.Error("expected error for unformatted files")
	}
	testutil.AssertRowsOnce(t, out.String(), "foo.go")
}

func TestRunDeadcode_Findings(t *testing.T) {
	testutil.FakeTool(t, "go", "echo 'foo.go:1:1: unreachable func: f'\n")
	var out bytes.Buffer
	if err := RunDeadcode(&out, io.Discard, ""); err == nil {
		t.Error("expected error for dead code")
	}
	testutil.AssertRowsOnce(t, out.String(), "foo.go:1:1: unreachable func: f")
	if err := RunDeadcode(io.Discard, io.Discard, "func: f"); err != nil {
		t.Errorf("excluded finding: %v", err)
	}
}

func TestRunDeadcode_ToolFails(t *testing.T) {
	testutil.FakeTool(t, "go", "echo 'no such tool' >&2\nexit 1\n")
	var errOut bytes.Buffer
	if err := RunDeadcode(io.Discard, &errOut, ""); err == nil {
		t.Error("expected error")
	}
	testutil.AssertInOrder(t, errOut.String(), "no such tool")
}
