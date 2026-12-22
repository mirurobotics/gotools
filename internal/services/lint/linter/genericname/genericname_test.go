package genericname

import (
	"fmt"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name      string
		wantLines []int
	}{
		{"util", []int{3}},
		{"utils", []int{3}},
		{"helper", []int{3}},
		{"helpers", []int{3}},
		{"common", []int{3}},
		{"misc", []int{3}},
		{"utils_test", []int{3}},
		{"cmdutil", nil},
		{"testutil", nil},
		{"test_utils", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := "// Package doc.\n\npackage " + tc.name + "\n"
			parsed := linttest.Parse(t, "foo.go", src)
			diags := Check(parsed.Fset, "foo.go", parsed.File)
			linttest.AssertLines(t, diags, tc.wantLines, wantMsg(tc.name))
		})
	}
}

func wantMsg(name string) string {
	const format = "package name %q is generic; name the package for what it holds"
	return fmt.Sprintf(format, name)
}
