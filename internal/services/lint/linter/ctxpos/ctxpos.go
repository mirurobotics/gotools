package ctxpos

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports functions whose context.Context parameter is not first.
func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	ctxPkg := analysis.ContextPkgName(file)
	if ctxPkg == "" {
		return nil
	}
	testingPkg := analysis.TestingPkgName(file)

	var diags []analysis.Diagnostic

	ast.Inspect(file, func(node ast.Node) bool {
		params := funcParams(node)
		if params == nil {
			return true
		}
		if ctxParamIndex(params, ctxPkg) <= 0 {
			return true
		}
		if !analysis.IsTestingType(params.List[0].Type, testingPkg) {
			position := fset.Position(node.Pos())
			diags = append(diags, analysis.Diagnostic{
				File:    filename,
				Line:    position.Line,
				Message: "context.Context should be the first parameter",
			})
		}
		return true
	})

	return diags
}

func funcParams(node ast.Node) *ast.FieldList {
	switch node := node.(type) {
	case *ast.FuncDecl:
		return node.Type.Params
	case *ast.FuncLit:
		return node.Type.Params
	}
	return nil
}

func ctxParamIndex(params *ast.FieldList, ctxPkg string) int {
	paramIdx := 0
	for _, field := range params.List {
		if analysis.IsContextType(field.Type, ctxPkg) {
			return paramIdx
		}
		names := len(field.Names)
		if names == 0 {
			names = 1
		}
		paramIdx += names
	}
	return -1
}
