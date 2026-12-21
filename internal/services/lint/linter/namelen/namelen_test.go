package namelen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

func TestCheck_LocalDefine(t *testing.T) {
	fits := boundaryName("local", MaxLocalNameLen)
	over := overName(fits)
	src := fmt.Sprintf(`package foo

func run() {
	%s := 1
	%s := 2
}
`, fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_LocalVar(t *testing.T) {
	fits := boundaryName("local", MaxLocalNameLen)
	over := overName(fits)
	src := fmt.Sprintf(`package foo

func run() {
	var %s int
	var %s int
}
`, fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_RangeVars(t *testing.T) {
	fits := boundaryName("local", MaxLocalNameLen)
	over := overName(fits)
	src := fmt.Sprintf(`package foo

func run(items []int) {
	for %s, %s := range items {
	}
}
`, fits, over)
	assertReported(t, src, 4, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_Params(t *testing.T) {
	fits := boundaryName("param", MaxLocalNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\nfunc run(%s, %s int) {}\n", fits, over)
	assertReported(t, src, 3, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_NamedResults(t *testing.T) {
	fits := boundaryName("result", MaxLocalNameLen)
	over := overName(fits)
	src := fmt.Sprintf(`package foo

func run() (%s, %s int) { return 0, 0 }
`, fits, over)
	assertReported(t, src, 3, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_FuncLitParams(t *testing.T) {
	fits := boundaryName("param", MaxLocalNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\nvar handler = func(%s, %s int) {}\n", fits, over)
	assertReported(t, src, 3, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_MultiByteNameCountsRunes(t *testing.T) {
	fits, over := strings.Repeat("ä", 20), strings.Repeat("ä", 21)
	src := fmt.Sprintf(`package foo

func run() {
	%s := 1
	%s := 2
}
`, fits, over)
	assertReported(t, src, 5, fmt.Sprintf("name %q is 21 chars (limit 20)", over))
}

func TestCheck_Message(t *testing.T) {
	src := "package foo\n\nfunc run() {\n\tabcdefghijklmnopqrstu := 1\n}\n"
	assertReported(t, src, 4, `name "abcdefghijklmnopqrstu" is 21 chars (limit 20)`)
}

func TestCheck_Nolint(t *testing.T) {
	over := overName(boundaryName("local", MaxLocalNameLen))
	src := fmt.Sprintf(`package foo

func run() {
	%s := 1 //nolint:namelen // generated name
}
`, over)
	parsed := linttest.Parse(t, "foo.go", src)
	linttest.AssertLines(t, Check(parsed.Fset, "foo.go", parsed.File), nil, "")
}

func TestCheck_NolintOtherRuleDoesNotExempt(t *testing.T) {
	over := overName(boundaryName("local", MaxLocalNameLen))
	src := fmt.Sprintf(`package foo

func run() {
	%s := 1 //nolint:funclen // wrong rule
}
`, over)
	assertReported(t, src, 4, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_NolintOnDifferentLineDoesNotExempt(t *testing.T) {
	over := overName(boundaryName("local", MaxLocalNameLen))
	src := fmt.Sprintf(`package foo

func run() {
	//nolint:namelen // only covers its own line
	%s := 1
}
`, over)
	assertReported(t, src, 5, wantMsg(over, MaxLocalNameLen))
}

func TestCheck_TestFuncInNonTestFile(t *testing.T) {
	fits := boundaryName("Test", MaxTestNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\nfunc %s() {}\n\nfunc %s() {}\n", fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxTestNameLen))
}

func TestCheck_TestablePrefixGetsNameLimit(t *testing.T) {
	fits := boundaryName("Testable", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\nfunc %s() {}\n\nfunc %s() {}\n", fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxNameLen))
}

func TestCheck_PackageVar(t *testing.T) {
	fits := boundaryName("pkgVar", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\nvar %s = 1\n\nvar %s = 2\n", fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxNameLen))
}

func TestCheck_Const(t *testing.T) {
	fits := boundaryName("Const", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\nconst %s = 1\n\nconst %s = 2\n", fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxNameLen))
}

func TestCheck_Type(t *testing.T) {
	fits := boundaryName("Type", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\ntype %s int\n\ntype %s int\n", fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxNameLen))
}

func TestCheck_StructField(t *testing.T) {
	fits := boundaryName("field", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf(`package foo

type point struct {
	%s int
	%s int
}
`, fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxNameLen))
}

func TestCheck_Func(t *testing.T) {
	fits := boundaryName("run", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf("package foo\n\nfunc %s() {}\n\nfunc %s() {}\n", fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxNameLen))
}

func TestCheck_Method(t *testing.T) {
	fits := boundaryName("Get", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf(`package foo

type repo struct{}

func (r repo) %s() {}

func (r repo) %s() {}
`, fits, over)
	assertReported(t, src, 7, wantMsg(over, MaxNameLen))
}

func TestCheck_IfaceMethod(t *testing.T) {
	fits := boundaryName("Get", MaxNameLen)
	over := overName(fits)
	src := fmt.Sprintf(`package foo

type store interface {
	%s()
	%s()
}
`, fits, over)
	assertReported(t, src, 5, wantMsg(over, MaxNameLen))
}

func boundaryName(prefix string, limit int) string {
	return prefix + strings.Repeat("X", limit-len(prefix))
}

func overName(fits string) string { return fits + "X" }

func assertReported(t *testing.T, src string, line int, msg string) {
	t.Helper()
	parsed := linttest.Parse(t, "foo.go", src)
	linttest.AssertLines(t, Check(parsed.Fset, "foo.go", parsed.File), []int{line}, msg)
}

func wantMsg(name string, limit int) string {
	return fmt.Sprintf("name %q is %d chars (limit %d)", name, len(name), limit)
}
