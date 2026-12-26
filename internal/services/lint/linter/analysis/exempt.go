package analysis

import (
	"go/ast"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// IsLintSource returns true if the file lives under the linter's own source tree.
func IsLintSource(filename string) bool {
	return strings.Contains(filename, "services/lint/")
}

// IsCmdSource returns true if the file lives under a cmd/ directory.
func IsCmdSource(filename string) bool { return strings.Contains(filename, "cmd/") }

// IsExampleFunc reports whether decl is a go test Example function in a test file.
func IsExampleFunc(filename string, decl *ast.FuncDecl) bool {
	if decl.Recv != nil || !IsTestFile(filename) {
		return false
	}
	return HasWordPrefix(decl.Name.Name, "Example")
}

func IsTestCode(filename string) bool {
	dirs := strings.Split(filepath.ToSlash(filename), "/")
	return IsTestFile(filename) || slices.Contains(dirs, "tests")
}

// IsTestFile returns true if the filename ends with _test.go.
func IsTestFile(filename string) bool { return strings.HasSuffix(filename, "_test.go") }

// IsTestFunc reports whether decl is a go test Test, Benchmark, Fuzz or Example func.
func IsTestFunc(decl *ast.FuncDecl) bool {
	if decl.Recv != nil {
		return false
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if HasWordPrefix(decl.Name.Name, prefix) {
			return true
		}
	}
	return false
}

func HasWordPrefix(name, prefix string) bool {
	suffix, ok := strings.CutPrefix(name, prefix)
	if !ok || suffix == "" {
		return ok
	}
	char, _ := utf8.DecodeRuneInString(suffix)
	return !unicode.IsLower(char)
}
