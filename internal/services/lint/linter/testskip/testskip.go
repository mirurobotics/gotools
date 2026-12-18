package testskip

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports t.Skip, t.Skipf and t.SkipNow references; gate tests with build tags.
func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	var diags []analysis.Diagnostic
	sels := analysis.TestingHandleSelectors(file, "Skip", "Skipf", "SkipNow")
	for _, sel := range sels {
		pos := fset.Position(sel.Pos())
		if analysis.NolintOnLines(fset, file, "testskip", pos.Line, pos.Line) {
			continue
		}

		diags = append(diags, analysis.Diagnostic{
			File: filename,
			Line: pos.Line,
			Message: "t." + sel.Sel.Name + " is not allowed; gate platform-specific" +
				" tests with build tags instead",
		})
	}
	return diags
}
