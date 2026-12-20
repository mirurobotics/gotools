package stdjson

import "testing"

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
