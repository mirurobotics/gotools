package jsonx

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports uses of encoding/json's Marshal, MarshalIndent and Unmarshal.
func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	jsonPkg := analysis.PkgImportName(file, "encoding/json")
	if jsonPkg == "" || file.Name.Name == "jsonx" {
		return nil
	}

	var diags []analysis.Diagnostic

	ast.Inspect(file, func(node ast.Node) bool {
		decl, isFunc := node.(*ast.FuncDecl)
		if isFunc && isMarshalerMethod(decl) {
			return false
		}
		sel, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		replacement := replacementFor(sel, jsonPkg)
		if replacement == "" {
			return true
		}

		pos := fset.Position(sel.Pos())
		if analysis.NolintOnLines(fset, file, "jsonx", pos.Line, pos.Line) {
			return true
		}

		diags = append(diags, analysis.Diagnostic{
			File:    filename,
			Line:    pos.Line,
			Message: "json." + sel.Sel.Name + " is not allowed; use " + replacement,
		})

		return true
	})

	return diags
}

func isMarshalerMethod(decl *ast.FuncDecl) bool {
	if decl.Recv == nil {
		return false
	}
	return decl.Name.Name == "MarshalJSON" || decl.Name.Name == "UnmarshalJSON"
}

func replacementFor(sel *ast.SelectorExpr, jsonPkg string) string {
	ident, ok := sel.X.(*ast.Ident)
	if !ok || ident.Name != jsonPkg {
		return ""
	}
	return replacements()[sel.Sel.Name]
}

func replacements() map[string]string {
	return map[string]string{
		"Marshal":       "jsonx.Marshal",
		"MarshalIndent": "jsonx.Marshal with jsonx.IndentWith",
		"Unmarshal":     "jsonx.Unmarshal",
	}
}
