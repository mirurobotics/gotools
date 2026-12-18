package tempdir

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports t.TempDir references; use test_dirs.CreateTemp instead.
func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	var diags []analysis.Diagnostic
	for _, sel := range analysis.TestingHandleSelectors(file, "TempDir") {
		pos := fset.Position(sel.Pos())
		if analysis.NolintOnLines(fset, file, "tempdir", pos.Line, pos.Line) {
			continue
		}

		diags = append(diags, analysis.Diagnostic{
			File: filename,
			Line: pos.Line,
			Message: "t.TempDir() is not allowed; use test_dirs.CreateTemp(t)" +
				" to create temporary test directories",
		})
	}
	return diags
}
