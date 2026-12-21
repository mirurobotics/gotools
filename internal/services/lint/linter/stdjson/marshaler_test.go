package stdjson

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

func TestCheck_MarshalJSONMethodSkipped(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

type T struct{ V int }

func (t T) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.V)
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_UnmarshalJSONMethodSkipped(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

type T struct{ V int }

func (t *T) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &t.V)
}
`,
		wantN:   0,
		wantMsg: "",
	})
}

func TestCheck_PlainMarshalJSONFunctionFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

func MarshalJSON(v any) ([]byte, error) {
	return json.Marshal(v)
}
`,
		wantN:   1,
		wantMsg: marshalMsg,
	})
}

func TestCheck_OtherMethodFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		filename: "foo.go",
		src: `package foo

import "encoding/json"

type T struct{ V int }

func (t T) Encode() ([]byte, error) {
	return json.Marshal(t.V)
}
`,
		wantN:   1,
		wantMsg: marshalMsg,
	})
}

func TestCheck_SkipEndsWithMarshalerMethod(t *testing.T) {
	src := `package foo

import "encoding/json"

type T struct{ V int }

func (t T) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.V)
}

func f(v any) ([]byte, error) {
	return json.Marshal(v)
}
`
	parsed := linttest.Parse(t, "foo.go", src)
	linttest.AssertLines(t, Check(parsed.Fset, "foo.go", parsed.File), []int{12}, "")
}
