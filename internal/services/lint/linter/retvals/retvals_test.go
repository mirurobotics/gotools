package retvals

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

const wantSuffix = "; return one value, plus an error when it can fail:" +
	" a named type for several values, a not-found error for a miss"

type checkCase struct {
	filename string
	src      string
	wantN    int
	wantMsg  string
}

func TestCheck_NoResultsNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() {}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_OneValueNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (int, error) { return 0, nil }

func g() int { return 0 }

func h() error { return nil }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NamedValueAndErrorNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (n int, err error) { return 0, nil }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_ValueAndBoolFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (int, bool) { return 0, false }
`,
		wantN:   1,
		wantMsg: "function f returns (int, bool)" + wantSuffix,
	})
}

func TestCheck_ThreeResultsFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (int, string, error) { return 0, "", nil }
`,
		wantN:   1,
		wantMsg: "function f returns (int, string, error)" + wantSuffix,
	})
}

func TestCheck_QualifiedPointerErrorTypeNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "example.com/errs"

func f() (int, *errs.Error) { return 0, nil }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_ErrorSuffixedTypeNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

type MyError struct{}

func f() (int, MyError) { return 0, MyError{} }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_ErrorAndErrorNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (error, error) { return nil, nil }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_ErrorFirstFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (error, int) { return nil, 0 }
`,
		wantN:   1,
		wantMsg: "function f returns (error, int)" + wantSuffix,
	})
}

func TestCheck_ErrorSliceFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (int, []error) { return 0, nil }
`,
		wantN:   1,
		wantMsg: "function f returns (int, []error)" + wantSuffix,
	})
}

func TestCheck_GroupedNamedResultsCountedIndividually(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (a, b int) { return 0, 0 }
`,
		wantN:   1,
		wantMsg: "function f returns (int, int)" + wantSuffix,
	})
}

func TestCheck_MethodFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

type S struct{}

func (s S) Get() (int, bool) { return 0, false }
`,
		wantN:   1,
		wantMsg: "function Get returns (int, bool)" + wantSuffix,
	})
}

func TestCheck_TestFileFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

func helper() (int, bool) { return 0, false }
`,
		wantN:   1,
		wantMsg: "function helper returns (int, bool)" + wantSuffix,
	})
}

func TestCheck_NonDeclarationsNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

type lookup func() (int, bool)

type getter interface {
	Get() (int, bool)
}

var find = func() (int, bool) { return 0, false }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NolintOnLineAboveFunc(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

//nolint:retvals
func f() (int, bool) { return 0, false }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NolintOnFuncLine(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f() (int, bool) { //nolint:retvals
	return 0, false
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NolintOtherRuleDoesNotExempt(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

//nolint:paramcount
func f() (int, bool) { return 0, false }
`,
		wantN:   1,
		wantMsg: "function f returns (int, bool)" + wantSuffix,
	})
}

func runCheckCase(t *testing.T, tc checkCase) {
	t.Helper()
	parsed := linttest.Parse(t, tc.filename, tc.src)
	diags := Check(parsed.Fset, tc.filename, parsed.File)
	linttest.AssertCount(t, diags, tc.wantN, tc.wantMsg)
}

func TestCheck_NolintOnLaterSignatureLineDoesNotExempt(t *testing.T) {
	src := `package foo

func f(
	a int,
) (int, bool) { //nolint:retvals
	return a, false
}
`
	want := "function f returns (int, bool)" + wantSuffix
	parsed := linttest.Parse(t, "foo.go", src)
	linttest.AssertLines(t, Check(parsed.Fset, "foo.go", parsed.File), []int{3}, want)
}

func TestCheck_MultipleFunctionsReportFuncLines(t *testing.T) {
	src := `package foo

func f() (int, bool) { return 0, false }

func g() (int, error) { return 0, nil }

func h() (string, bool) { return "", false }
`
	parsed := linttest.Parse(t, "foo.go", src)
	linttest.AssertLines(t, Check(parsed.Fset, "foo.go", parsed.File), []int{3, 7}, "")
}
