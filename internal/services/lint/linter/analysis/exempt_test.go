package analysis

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestIsTestFile(t *testing.T) {
	tests := []struct {
		name string
		file string
		want bool
	}{
		{"test file", "foo_test.go", true},
		{"regular file", "foo.go", false},
		{"suffix mismatch", "foo_test.go.bak", false},
		{"test in path", "test/foo.go", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsTestFile(tc.file); got != tc.want {
				t.Errorf("IsTestFile(%q) = %v, want %v", tc.file, got, tc.want)
			}
		})
	}
}

func TestIsTestCode(t *testing.T) {
	tests := []struct {
		file string
		want bool
	}{
		{"internal/foo/foo_test.go", true},
		{"tests/foo/foo.go", true},
		{"internal/tests/foo.go", true},
		{"internal/foo/foo.go", false},
		{"internal/contests/foo.go", false},
		{"internal/tests.go", false},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			if got := IsTestCode(tc.file); got != tc.want {
				t.Errorf("IsTestCode(%q) = %v, want %v", tc.file, got, tc.want)
			}
		})
	}
}

func TestIsLintSource(t *testing.T) {
	tests := []struct {
		file string
		want bool
	}{
		{"internal/services/lint/linter/foo.go", true},
		{"services/lint/config.go", true},
		{"pkg/server/handler.go", false},
		{"tools/lint/linter/foo.go", false},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			if got := IsLintSource(tc.file); got != tc.want {
				t.Errorf("IsLintSource(%q) = %v, want %v", tc.file, got, tc.want)
			}
		})
	}
}

func TestIsCmdSource(t *testing.T) {
	tests := []struct {
		file string
		want bool
	}{
		{"cmd/server/main.go", true},
		{"pkg/server/handler.go", false},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			if got := IsCmdSource(tc.file); got != tc.want {
				t.Errorf("IsCmdSource(%q) = %v, want %v", tc.file, got, tc.want)
			}
		})
	}
}

func TestIsExampleFunc(t *testing.T) {
	tests := []struct {
		name string
		file string
		src  string
		want bool
	}{
		{"bare Example", "foo_test.go", "func Example() {}", true},
		{"Example for a name", "foo_test.go", "func ExampleFoo() {}", true},
		{"Example with suffix", "foo_test.go", "func Example_suffix() {}", true},
		{"lowercase after prefix", "foo_test.go", "func Examplehelper() {}", false},
		{"method", "foo_test.go", "func (T) ExampleM() {}", false},
		{"other name", "foo_test.go", "func TestFoo() {}", false},
		{"not a test file", "foo.go", "func Example() {}", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsExampleFunc(tc.file, parseFunc(t, tc.src))
			if got != tc.want {
				t.Errorf("IsExampleFunc(%q, %q) = %v", tc.file, tc.src, got)
			}
		})
	}
}

func TestIsTestFunc(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want bool
	}{
		{"Test", "func TestFoo() {}", true},
		{"Benchmark", "func BenchmarkFoo() {}", true},
		{"Fuzz", "func FuzzFoo() {}", true},
		{"Example", "func ExampleFoo() {}", true},
		{"bare prefix", "func Test() {}", true},
		{"underscore after prefix", "func Test_foo() {}", true},
		{"digit after prefix", "func Test2() {}", true},
		{"lowercase after Test", "func Testable() {}", false},
		{"lowercase after Example", "func Examples() {}", false},
		{"lowercase after Benchmark", "func Benchmarks() {}", false},
		{"lowercase after Fuzz", "func Fuzzy() {}", false},
		{"method", "func (T) TestFoo() {}", false},
		{"other name", "func helper() {}", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsTestFunc(parseFunc(t, tc.src)); got != tc.want {
				t.Errorf("IsTestFunc(%q) = %v, want %v", tc.src, got, tc.want)
			}
		})
	}
}

func parseFunc(t *testing.T, src string) *ast.FuncDecl {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "x.go", "package x\n"+src, 0)
	if err != nil {
		t.Fatal(err)
	}
	decl, ok := file.Decls[0].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("first decl is %T, want *ast.FuncDecl", file.Decls[0])
	}
	return decl
}
