package errmsgassert

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports err.Error() calls in test code; assert the error code or type instead.
func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	if analysis.TestingPkgName(file) == "" {
		return nil
	}

	handleCalls := handleErrorSelectors(file)
	var diags []analysis.Diagnostic
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || !isErrorCall(call, handleCalls) {
			return true
		}
		line := fset.Position(call.Pos()).Line
		if analysis.NolintOnLines(fset, file, "errmsgassert", line, line) {
			return true
		}

		diags = append(diags, analysis.Diagnostic{
			File: filename,
			Line: line,
			Message: "Error() text is not allowed in tests; assert the" +
				" error code or type instead",
		})
		return true
	})
	return diags
}

func handleErrorSelectors(file *ast.File) map[*ast.SelectorExpr]bool {
	sels := make(map[*ast.SelectorExpr]bool)
	for _, sel := range analysis.TestingHandleSelectors(file, "Error") {
		sels[sel] = true
	}
	return sels
}

func isErrorCall(call *ast.CallExpr, handleCalls map[*ast.SelectorExpr]bool) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Error" && len(call.Args) == 0 && !handleCalls[sel]
}
