package linter

import (
	"strings"
	"testing"
)

const unorderedSrc = `package foo

func helper() {}

// Run starts the helper.
func Run() { helper() }
`

func TestRun_Fix_FuncOrder(t *testing.T) {
	got := runFix(t, defaultCfg(), unorderedSrc)
	assertFixed(t, got, fixResult{diags: 0, fixed: 1, src: `package foo

// Run starts the helper.
func Run() { helper() }

func helper() {}
`})
}

func TestRun_Fix_FuncOrderExcluded(t *testing.T) {
	got := runFix(t, cfgExcluding(RuleFuncOrder), unorderedSrc)
	assertFixed(t, got, fixResult{diags: 0, fixed: 0, src: unorderedSrc})
}

func TestAdoptFix_KeepsSourceWhenFixDoesNotParse(t *testing.T) {
	input, err := reparse("foo.go", []byte(unorderedSrc))
	if err != nil {
		t.Fatal(err)
	}
	got, err := adoptOrderFix(input, []byte("func {"))
	sameAST := got.fset == input.fset && got.f == input.f
	if err == nil || !sameAST || string(got.src) != unorderedSrc {
		t.Errorf("adoptOrderFix = %q, %v; want original and error", got.src, err)
	}
	var buf strings.Builder
	if count := warnFixSkipped(&buf, "foo.go", err); count != 1 {
		t.Errorf("warnFixSkipped counted %d, want 1", count)
	}
	want := "warning: foo.go: funcorder fix produced invalid Go: "
	if !strings.HasPrefix(buf.String(), want) {
		t.Errorf("warning = %q", buf.String())
	}
}

func TestRun_Check_FuncOrder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/foo.go", unorderedSrc)
	var out strings.Builder
	cfg := defaultCfg()
	cfg.Out = &out
	got, err := Run(dir, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := `foo.go:3: "helper" should be below its last caller "Run"`
	if got.Diags != 1 || !strings.Contains(out.String(), want) {
		t.Errorf("got %d diagnostics, want 1 with %q:\n%s", got.Diags, want, &out)
	}
}
