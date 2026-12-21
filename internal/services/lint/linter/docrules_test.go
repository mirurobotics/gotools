package linter

import (
	"strings"
	"testing"
)

func TestRun_Check_DocLimits(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/doc.go", `// Package foo does things.
// At some length.
package foo
`)
	writeFile(t, dir+"/foo.go", `package foo

// F does a thing.
// At some length.
func F() {}
`)
	assertDocCheck(t, dir, 1, 20, "foo.go:3: doc comment is 2 lines")
}

func TestRun_Check_DocFileLimit(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/doc.go", `// Package foo does things.
// At some length.
// And more.
package foo
`)
	assertDocCheck(t, dir, 1, 2, "doc.go:1: doc comment is 3 lines (limit 2)")
}

func assertDocCheck(t *testing.T, dir string, docLines, docFileLines int, want string) {
	t.Helper()
	var out strings.Builder
	cfg := defaultCfg()
	cfg.MaxDocLines = docLines
	cfg.MaxDocFileLines = docFileLines
	cfg.Out = &out
	got, err := Run(dir, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.Diags != 1 || !strings.Contains(out.String(), want) {
		t.Errorf("got %d diagnostics, want 1 with %q:\n%s", got.Diags, want, &out)
	}
}

func TestRun_Check_FuncCommentRule(t *testing.T) {
	src := "package foo\n\nfunc F() {\n\t// note\n}\n"
	assertCommentRule(t, RuleFuncComment, src, "foo.go:4: comments")
}

func TestRun_Check_StrayCommentRule(t *testing.T) {
	src := "package foo\n\nfunc F() {}\n\n// note\n"
	assertCommentRule(t, RuleStrayComment, src, "foo.go:5: comment is not")
}

func TestRun_Check_PrivDocRule(t *testing.T) {
	src := "package foo\n\n// f does a thing.\nfunc f() {}\n"
	assertCommentRule(t, RulePrivDoc, src, "foo.go:3: comment on")
}

func TestRun_Check_DocRestateRule(t *testing.T) {
	src := "package foo\n\n// Run runs.\nfunc Run() {}\n"
	assertCommentRule(t, RuleDocRestate, src, "foo.go:3: doc comment for Run")
}

func TestRun_Check_CommentedCodeRule(t *testing.T) {
	src := "package foo\n\n// x := 1\nconst X = 1\n"
	assertCommentRule(t, RuleCommentedCode, src, "foo.go:3: commented-out code")
}

func assertCommentRule(t *testing.T, rule Rule, src, want string) {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir+"/foo.go", src)
	for _, exclude := range []bool{false, true} {
		var out strings.Builder
		cfg := defaultCfg()
		cfg.Exclude = map[Rule]bool{rule: exclude}
		cfg.Out = &out
		got, err := Run(dir, false, cfg)
		if err != nil {
			t.Fatal(err)
		}
		wantDiags := 1
		if exclude {
			wantDiags = 0
		}
		if got.Diags != wantDiags || strings.Contains(out.String(), want) == exclude {
			const msg = "%s exclude=%v: %d diagnostics:\n%s"
			t.Errorf(msg, rule, exclude, got.Diags, &out)
		}
	}
}
