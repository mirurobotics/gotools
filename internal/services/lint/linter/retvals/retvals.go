package retvals

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	var diags []analysis.Diagnostic
	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || hasOneValue(funcDecl.Type.Results) {
			continue
		}
		first := fset.Position(funcDecl.Pos()).Line
		last := fset.Position(funcDecl.Type.End()).Line
		if analysis.NolintOnLines(fset, file, "retvals", first-1, last) {
			continue
		}

		diags = append(diags, analysis.Diagnostic{
			File: filename,
			Line: first,
			Message: fmt.Sprintf(
				"function %s returns %s; return one value, plus an error when"+
					" it can fail: a named type for several values, a"+
					" not-found error for a miss",
				funcDecl.Name.Name, formatResults(funcDecl.Type.Results)),
		})
	}
	return diags
}

func hasOneValue(results *ast.FieldList) bool {
	switch results.NumFields() {
	case 0, 1:
		return true
	case 2:
		return isError(results.List[len(results.List)-1].Type)
	}
	return false
}

func isError(expr ast.Expr) bool {
	ident := analysis.BaseIdent(expr)
	if ident == nil {
		return false
	}
	return ident.Name == "error" || strings.HasSuffix(ident.Name, "Error")
}

func formatResults(results *ast.FieldList) string {
	rendered := make([]string, 0, results.NumFields())
	for _, field := range results.List {
		for range max(1, len(field.Names)) {
			rendered = append(rendered, types.ExprString(field.Type))
		}
	}
	return "(" + strings.Join(rendered, ", ") + ")"
}
