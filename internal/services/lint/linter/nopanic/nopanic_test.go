package nopanic

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

func TestCheck_Calls(t *testing.T) {
	tests := []struct {
		name  string
		stmt  string
		wantN int
	}{
		{"builtin panic", `panic("boom")`, 1},
		{"parenthesized panic", `(panic)("boom")`, 1},
		{"deferred panic", `defer panic("boom")`, 1},
		{"panic in a closure", `func() { panic("boom") }()`, 1},
		{"local func named panic", `panic := func(string) {}; panic("boom")`, 0},
		{"method named panic", `srv.panic("boom")`, 0},
		{"recover", `_ = recover()`, 0},
		{"Must", `template.Must(tmpl, err)`, 1},
		{"Must method", `ctx.MustGet("key")`, 1},
		{"chained Must method", `srv.ctx().MustGet("key")`, 1},
		{"nested Must calls", `template.Must(uuid.MustParse(id), err)`, 2},
		{"generic Must", `lo.Must[int](parse())`, 1},
		{"generic MustGet with two types", `di.MustGet[int, string](parse())`, 1},
		{"lowercase after Must", `box.Mustard()`, 0},
		{"unqualified Must", `MustParse("1")`, 0},
		{"Panic", `log.Panic("boom")`, 1},
		{"Panicf", `log.Panicf("%d", 1)`, 1},
		{"Panicln", `log.Panicln("boom")`, 1},
		{"Panicw", `logger.Panicw("boom", "key", 1)`, 1},
		{"other Panic name", `assert.Panics(t, run)`, 0},
		{"log.Fatal", `log.Fatal("boom")`, 0},
		{"os.Exit", `os.Exit(1)`, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertCount(t, "foo.go", inFunc(tc.stmt), tc.wantN)
		})
	}
}

func TestCheck_TestCode(t *testing.T) {
	tests := []struct {
		filename string
		wantN    int
	}{
		{"internal/foo/foo.go", 1},
		{"internal/foo/foo_test.go", 0},
		{"tests/foo/foo.go", 0},
		{"internal/tests/foo.go", 0},
		{"internal/contests/foo.go", 1},
		{"internal/tests.go", 1},
		{"internal/mock/foo.go", 1},
		{"internal/mocks/foo.go", 1},
	}
	for _, tc := range tests {
		t.Run(tc.filename, func(t *testing.T) {
			assertCount(t, tc.filename, inFunc(`panic("boom")`), tc.wantN)
		})
	}
}

func TestCheck_RegexpPattern(t *testing.T) {
	tests := []struct {
		name  string
		stmt  string
		wantN int
	}{
		{"literal", "regexp.MustCompile(`a+`)", 0},
		{"POSIX literal", "regexp.MustCompilePOSIX(`a+`)", 0},
		{"concatenated literals", "regexp.MustCompile((`a+` + `b`) + \"c\")", 0},
		{"package const", "regexp.MustCompile(`^` + pkgPattern)", 0},
		{"local const", "const pat = `a`; regexp.MustCompile(pat)", 0},
		{"local variable", "pat := `a` + pkgPattern; regexp.MustCompile(pat)", 0},
		{"local var declaration", "var pat = `a`; regexp.MustCompile(pat)", 0},
		{"variable of a variable", "a := `a`; b := a + `b`; regexp.MustCompile(b)", 0},
		{"reassigned", "pat := `a`; pat = arg; regexp.MustCompile(pat)", 1},
		{"appended to", "pat := `a`; pat += arg; regexp.MustCompile(pat)", 1},
		{
			"range target",
			"pat := `a`; for _, pat = range args {}; regexp.MustCompile(pat)",
			1,
		},
		{"address taken", "pat := `a`; fill(&pat); regexp.MustCompile(pat)", 1},
		{"no initial value", "var pat string; regexp.MustCompile(pat)", 1},
		{"range variable", "for _, pat := range args { regexp.MustCompile(pat) }", 1},
		{"parameter", "regexp.MustCompile(arg)", 1},
		{"partly run-time text", "regexp.MustCompile(`^` + arg)", 1},
		{"call result", "regexp.MustCompile(regexp.QuoteMeta(`a`))", 1},
		{"package variable", "regexp.MustCompile(pkgVar)", 1},
		{"name from another file", "regexp.MustCompile(otherPattern)", 1},
		{"other package", "pcre.MustCompile(`a`)", 1},
		{"variable named regexp", "regexp := pcre; regexp.MustCompile(`a`)", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertCount(t, "foo.go", inFunc(tc.stmt), tc.wantN)
		})
	}
}

func TestCheck_AliasedRegexpImport(t *testing.T) {
	src := "package foo\n\nimport re \"regexp\"\n\nvar pat = re.MustCompile(`a`)\n"
	assertCount(t, "foo.go", src, 0)
}

func inFunc(stmt string) string {
	return "package foo\n\nimport \"regexp\"\n\nconst pkgPattern = `a`\n\n" +
		"var pkgVar = `a`\n\nfunc f(arg string, args []string) {\n" + stmt + "\n}\n"
}

func assertCount(t *testing.T, filename, src string, wantN int) {
	t.Helper()
	parsed := linttest.Parse(t, filename, src)
	diags := Check(parsed.Fset, filename, parsed.File)
	linttest.AssertCount(t, diags, wantN, "")
}

func TestCheck_EachCallReportedOnItsLine(t *testing.T) {
	src := `package foo

func f() {
	panic("boom") //nolint:nopanic
	cfg.
		MustGet("key")
}
`
	parsed := linttest.Parse(t, "foo.go", src)
	diags := Check(parsed.Fset, "foo.go", parsed.File)
	linttest.AssertLines(t, diags, []int{4, 6}, "")
	linttest.AssertCount(t, diags, 2, "panic is not allowed; return an error instead")
}
