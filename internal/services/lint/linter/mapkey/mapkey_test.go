package mapkey

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

func TestCheck_BuiltinKeys(t *testing.T) {
	for _, key := range []string{
		"string", "bool", "int", "int64", "uint8", "uintptr",
		"byte", "rune", "float64", "complex128",
	} {
		t.Run(key, func(t *testing.T) {
			src := "package foo\n\nvar m map[" + key + "]user\n"
			parsed := linttest.Parse(t, "foo.go", src)
			diags := Check(parsed.Fset, "foo.go", parsed.File)
			linttest.AssertLines(t, diags, []int{3}, wantMsg(key))
		})
	}
}

func TestCheck_OtherKeys(t *testing.T) {
	tests := []struct {
		name string
		decl string
	}{
		{"named type from another file", `var m map[userID]string`},
		{"named type", `type userID string; var m map[userID]string`},
		{"alias of a built-in", `type userID = string; var m map[userID]string`},
		{"type from another package", `var m map[uuid.UUID]string`},
		{"any", `var m map[any]string`},
		{"error", `var m map[error]string`},
		{"array", `var m map[[2]string]string`},
		{"struct", `var m map[struct{ id string }]string`},
		{"pointer", `var m map[*string]string`},
		{"type shadowing a built-in", `type string struct{}; var m map[string]int`},
		{"type parameter", `func f[K comparable](m map[K]int) {}`},
		{"type parameter shadowing a built-in", `type set[int comparable] map[int]bool`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertCount(t, "foo.go", "package foo\n\n"+tc.decl+"\n", 0)
		})
	}
}

func TestCheck_Positions(t *testing.T) {
	tests := []struct {
		name  string
		decl  string
		wantN int
	}{
		{"struct field", `type a struct{ m map[string]user }`, 1},
		{"parameter", `func f(m map[string]user) {}`, 1},
		{"result", `func f() map[string]user { return nil }`, 1},
		{"make", `func f() { _ = make(map[string]user) }`, 1},
		{"literal", `var m = map[string]user{"a": {}}`, 1},
		{"named map type", `type index map[string]user`, 1},
		{"parenthesized key", `var m map[(string)]user`, 1},
		{"nested maps", `var m map[string]map[int]user`, 2},
		{"map in a value", `var m map[userID][]map[string]user`, 1},
		{"built-in value", `var m map[userID]string`, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertCount(t, "foo.go", "package foo\n\n"+tc.decl+"\n", tc.wantN)
		})
	}
}

func TestCheck_TestCode(t *testing.T) {
	for _, filename := range []string{"internal/foo/foo_test.go", "tests/foo/foo.go"} {
		t.Run(filename, func(t *testing.T) {
			assertCount(t, filename, "package foo\n\nvar m map[string]user\n", 1)
		})
	}
}

func assertCount(t *testing.T, filename, src string, wantN int) {
	t.Helper()
	parsed := linttest.Parse(t, filename, src)
	diags := Check(parsed.Fset, filename, parsed.File)
	linttest.AssertCount(t, diags, wantN, "")
}

func TestCheck_EachKeyReportedOnItsLine(t *testing.T) {
	src := `package foo

type index map[string]user //nolint:mapkey

func f(
	byID map[userID]user,
	byName map[string]user,
) {
}
`
	parsed := linttest.Parse(t, "foo.go", src)
	diags := Check(parsed.Fset, "foo.go", parsed.File)
	linttest.AssertLines(t, diags, []int{3, 7}, wantMsg("string"))
}

func wantMsg(key string) string {
	return key + " is not allowed as a map key; use a named type instead"
}
