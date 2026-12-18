package testskip

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

const wantMessage = "t.Skip is not allowed; gate platform-specific" +
	" tests with build tags instead"

type checkCase struct {
	filename string
	src      string
	wantN    int
	wantMsg  string
}

func TestCheck_TSkipFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	t.Skip("not on this platform")
}
`,
		wantN:   1,
		wantMsg: wantMessage,
	})
}

func TestCheck_TSkipfFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	t.Skipf("not on %s", "windows")
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_TSkipNowFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	t.SkipNow()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_BSkipFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func BenchmarkF(b *testing.B) {
	b.Skip()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_FSkipFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func FuzzF(f *testing.F) {
	f.Skip()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_TestingTBHandleFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "helper.go",
		src: `package foo

import "testing"

func helper(tb testing.TB) {
	tb.Skip()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_HandleHeldOnAFixtureStructFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

type fixture struct {
	t *testing.T
}

func (s *fixture) skip() {
	s.t.Skip()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_HandlePassedToAPlainHelperFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func run(t *testing.T) {
	t.Skip()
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

type fake struct{}

func (f fake) Skip() {}

func g() {
	t := fake{}
	t.Skip()
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_SkipOnNonHandleReceiverNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

type fake struct{}

func (f fake) Skip() {}

func TestF(t *testing.T) {
	other := fake{}
	other.Skip()
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_OtherHandleMethodsNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	t.Helper()
	t.Log("running")
	_ = t.Skipped()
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
	t.Skip() //nolint:testskip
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
	//nolint:testskip
	t.Skip()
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
	t.Skip() //nolint:tempdir
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_AliasedTestingImportFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import tst "testing"

func TestF(t *tst.T) {
	t.Skip()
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

func TestA(t *testing.T) { t.Skip() }
func TestB(t *testing.T) { t.SkipNow() }
`,
		wantN:   2,
		wantMsg: "",
	})
}

func TestCheck_NonTestingFieldTypesIgnored(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import (
	"os"
	"testing"
)

type fixture struct {
	f *os.File
	m *testing.M
	t *testing.T
}

func (s *fixture) skip() {
	s.t.Skip()
}

func (s *fixture) other() {
	s.m.Skip()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_TestingImportedButNoHandleDeclared(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

var _ = testing.Verbose

type fake struct{}

func (f fake) Skip() {}

func g() { fake{}.Skip() }
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_MethodValueFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

func TestF(t *testing.T) {
	fns := []func(){t.SkipNow}
	fns[0]()
}
`,
		wantN:   1,
		wantMsg: "",
	})
}

func TestCheck_CallExpressionReceiverNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "testing"

type fake struct{}

func (f fake) Skip() {}

func newFake() fake { return fake{} }

func TestF(t *testing.T) {
	newFake().Skip()
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func runCheckCase(t *testing.T, tc checkCase) {
	t.Helper()
	fset, file := linttest.Parse(t, tc.filename, tc.src)
	linttest.AssertCount(t, Check(fset, tc.filename, file), tc.wantN, tc.wantMsg)
}
