package errmsgassert

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports err.Error() calls in test code; assert the error code or type instead.
func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	if !analysis.IsTestFile(filename) && analysis.TestingPkgName(file) == "" {
		return nil
	}

	var diags []analysis.Diagnostic
	for _, sel := range errorTextSelectors(file) {
		pos := fset.Position(sel.Sel.Pos())
		if analysis.NolintOnLines(fset, file, "errmsgassert", pos.Line, pos.Line) {
			continue
		}

		diags = append(diags, analysis.Diagnostic{
			File: filename,
			Line: pos.Line,
			Message: "Error() text is not allowed in tests; assert the" +
				" error code or type instead",
		})
	}
	return diags
}

func errorTextSelectors(file *ast.File) []*ast.SelectorExpr {
	handleCalls := handleErrorSelectors(file)
	chained := make(map[*ast.CallExpr]bool)
	var sels []*ast.SelectorExpr
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.SelectorExpr:
			if call, ok := node.X.(*ast.CallExpr); ok {
				chained[call] = true
			}
		case *ast.CallExpr:
			if sel := errorTextSelector(node, handleCalls, chained); sel != nil {
				sels = append(sels, sel)
			}
		}
		return true
	})
	return sels
}

func handleErrorSelectors(file *ast.File) map[*ast.SelectorExpr]bool {
	sels := make(map[*ast.SelectorExpr]bool)
	for _, sel := range analysis.TestingHandleSelectors(file, "Error") {
		sels[sel] = true
	}
	return sels
}

func errorTextSelector(
	call *ast.CallExpr,
	handleCalls map[*ast.SelectorExpr]bool,
	chained map[*ast.CallExpr]bool,
) *ast.SelectorExpr {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Error" || len(call.Args) > 0 {
		return nil
	}
	if handleCalls[sel] || chained[call] {
		return nil
	}
	return sel
}
