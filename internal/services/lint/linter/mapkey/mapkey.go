package mapkey

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	var diags []analysis.Diagnostic
	ast.Inspect(file, func(node ast.Node) bool {
		mapType, ok := node.(*ast.MapType)
		if !ok {
			return true
		}
		key, ok := ast.Unparen(mapType.Key).(*ast.Ident)
		if !ok || !isBasicType(key) {
			return true
		}
		diags = append(diags, analysis.Diagnostic{
			File:    filename,
			Line:    fset.Position(key.Pos()).Line,
			Message: key.Name + " is not allowed as a map key; use a named type instead",
		})
		return true
	})
	return diags
}

func isBasicType(ident *ast.Ident) bool {
	if ident.Obj != nil {
		return false
	}
	typeName, ok := types.Universe.Lookup(ident.Name).(*types.TypeName)
	if !ok {
		return false
	}
	_, ok = typeName.Type().(*types.Basic)
	return ok
}
