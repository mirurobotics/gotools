package errmsgassert

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

const wantMsg = "Error() text is not allowed in tests; assert the" +
	" error code or type instead"

type checkCase struct {
	filename string
	src      string
	wantN    int
	wantMsg  string
}

func TestCheck_AssertArgumentFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	err := run()
	assert.Equal(t, "boom", err.Error())
}
`,
		wantN:   1,
		wantMsg: wantMsg,
	})
}

func TestCheck_SubstringCheckFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import (
	"strings"
	"testing"
)

func TestF(t *testing.T) {
	if err := run(); !strings.Contains(err.Error(), "boom") {
		t.Fatal("wrong error")
	}
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_ComparisonFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	if run().Error() != "boom" {
		t.Fatal("wrong error")
	}
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_HelperWithTestingImportFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "helper.go",
		src: `package foo

import "testing"

func assertMsg(tb testing.TB, err error, want string) {
	if err.Error() != want {
		tb.Fatal("wrong error")
	}
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_TestFileWithoutTestingImportFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

func (s *Suite) TestRun() {
	s.Equal("boom", run().Error())
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_NoTestingImportNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func describe(err error) string {
	return err.Error()
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_HandleErrorWithoutArgsNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	t.Error()
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_ErrorWithArgsNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	t.Error("wrong error")
	log.Error("wrong error")
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_ChainedLoggerCallNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	log.Error().Msg("boom")
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_MethodValueNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	describe := run().Error
	_ = describe
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NolintCommentOnSameLine(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	_ = run().Error() //nolint:errmsgassert
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NolintOnDifferentLineDoesNotExempt(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	//nolint:errmsgassert
	_ = run().Error()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_NolintOtherRuleDoesNotExempt(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	_ = run().Error() //nolint:testskip
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_WrappedReceiverReportsErrorLine(t *testing.T) {
	src := `package foo

import "testing"

func TestF(t *testing.T) {
	_ = run(
		1,
	).Error()
	_ = run(
		2,
	).Error() //nolint:errmsgassert
}
`
	fset, file := linttest.Parse(t, "foo_test.go", src)
	linttest.AssertLines(t, Check(fset, "foo_test.go", file), []int{8}, "")
}

func TestCheck_AliasedTestingImportFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import tst "testing"

func TestF(t *tst.T) {
	_ = run().Error()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_MultipleCallsFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestA(t *testing.T) { _ = run().Error() }
func TestB(t *testing.T) { _ = run().Error() }
`,
		wantN:   2,
		wantMsg: "",
	})
}

func runCheckCase(t *testing.T, tc checkCase) {
	t.Helper()
	fset, file := linttest.Parse(t, tc.filename, tc.src)
	linttest.AssertCount(t, Check(fset, tc.filename, file), tc.wantN, tc.wantMsg)
}
