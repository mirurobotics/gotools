package straycomment

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/linttest"
)

type checkCase struct {
	src       string
	wantLines []int
}

func TestCheck_SectionBannerFlaggedOncePerGroup(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `package foo

// ----------------
// Helpers
// ----------------

func f() {}
`,
		wantLines: []int{3},
	})
}

func TestCheck_LooseNoteInStructAndConstBlockFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `package foo

type T struct {
	A int

	// group of fields below

	B int
}

const (
	A = 1

	// more constants

	B = 2
)
`,
		wantLines: []int{6, 14},
	})
}

func TestCheck_AttachedCommentsAllowed(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `// Package foo is a package.
package foo

import (
	// fmt is used for printing.
	"fmt" // trailing

	// #include <stdlib.h>
	// #include <string.h>
	"C"
)

// T is a type.
type T struct {
	// A is a field.
	A int // trailing
}

// Group doc.
const (
	// A is a constant.
	A = 1 // trailing
)

// F prints.
func F() { fmt.Println() }
`,
		wantLines: nil,
	})
}

func TestCheck_CgoPreambleOnASingleImportAllowed(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `package foo

// #include <stdio.h>
// #include <stdlib.h>
import "C"
`,
		wantLines: nil,
	})
}

func TestCheck_HeaderDirectivesAndFuncCommentsSkipped(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `// Copyright 2026 Example.

//go:build linux

package foo

//go:generate echo hi

func f() {
	// funccomment handles this
}
`,
		wantLines: nil,
	})
}

func TestCheck_CommentAfterLastDeclarationFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `package foo

func f() {}

// TODO: more
`,
		wantLines: []int{5},
	})
}

func TestCheck_ImportCommentOnPackageClauseAllowed(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `package foo // import "example.com/foo"

func f() {}
`,
		wantLines: nil,
	})
}

func TestCheck_CommentInFunctionSignatureFlagged(t *testing.T) {
	runCheckCase(t, checkCase{
		src: `package foo

func f(
	// a is documented.
	a int,
) {
}
`,
		wantLines: []int{4},
	})
}

func runCheckCase(t *testing.T, tc checkCase) {
	t.Helper()
	parsed := linttest.Parse(t, "foo.go", tc.src)
	diags := Check(parsed.Fset, "foo.go", parsed.File)
	linttest.AssertLines(t, diags, tc.wantLines, message)
}
