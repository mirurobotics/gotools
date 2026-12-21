package stdjson

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

const marshalMsg = "json.Marshal is not allowed; use jsonx.Marshal"

const indentMsg = "json.MarshalIndent is not allowed;" +
	" use jsonx.Marshal with jsonx.IndentWith"

const unmarshalMsg = "json.Unmarshal is not allowed; use jsonx.Unmarshal"

type checkCase struct {
	filename string
	src      string
	wantN    int
	wantMsg  string
}

func TestCheck_NoJSONImportNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

func f(v any) ([]byte, error) {
	return json.Marshal(v)
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_MarshalFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func f(v any) ([]byte, error) {
	return json.Marshal(v)
}
`,
		wantN:   1,
		wantMsg: marshalMsg,
	})
}

func TestCheck_MarshalIndentFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func f(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
`,
		wantN:   1,
		wantMsg: indentMsg,
	})
}

func TestCheck_UnmarshalFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func f(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
`,
		wantN:   1,
		wantMsg: unmarshalMsg,
	})
}

func TestCheck_FunctionValueFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func f() func([]byte, any) error {
	return json.Unmarshal
}
`,
		wantN:   1,
		wantMsg: unmarshalMsg,
	})
}

func TestCheck_AliasedImportFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import stdjson "encoding/json"

func f(v any) ([]byte, error) {
	return stdjson.Marshal(v)
}
`,
		wantN:   1,
		wantMsg: marshalMsg,
	})
}

func TestCheck_OtherPackageNamedJSONNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "example.com/json"

func f(v any) ([]byte, error) {
	return json.Marshal(v)
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_SelectorOnNonIdentNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func f(v any) ([]byte, error) {
	return a.json.Marshal(v)
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_OtherJSONFunctionsNotFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import (
	"encoding/json"
	"io"
)

func f(r io.Reader, raw json.RawMessage) bool {
	_ = json.NewDecoder(r)
	return json.Valid(raw)
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NolintCommentOnSameLine(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func f(v any) ([]byte, error) {
	return json.Marshal(v) //nolint:stdjson
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_NolintOnDifferentLineDoesNotExempt(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func f(v any) ([]byte, error) {
	//nolint:stdjson
	return json.Marshal(v)
}
`,
		wantN:   1,
		wantMsg: marshalMsg,
	})
}

func TestCheck_TestFileNotExempt(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo_test.go",
		src: `package foo

import "encoding/json"

func f(v any) ([]byte, error) {
	return json.Marshal(v)
}
`,
		wantN:   1,
		wantMsg: marshalMsg,
	})
}

func runCheckCase(t *testing.T, tc checkCase) {
	t.Helper()
	parsed := linttest.Parse(t, tc.filename, tc.src)
	diags := Check(parsed.Fset, tc.filename, parsed.File)
	linttest.AssertCount(t, diags, tc.wantN, tc.wantMsg)
}

func TestCheck_EachUseReportedOnItsLine(t *testing.T) {
	src := `package foo

import "encoding/json"

func f(v any) {
	data, _ := json.Marshal(v)
	_ = json.Unmarshal(data, &v)
}
`
	parsed := linttest.Parse(t, "foo.go", src)
	linttest.AssertLines(t, Check(parsed.Fset, "foo.go", parsed.File), []int{6, 7}, "")
}
