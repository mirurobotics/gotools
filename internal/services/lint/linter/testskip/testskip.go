package testskip

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports t.Skip, t.Skipf and t.SkipNow references; gate tests with build tags.
func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	pkg := analysis.TestingPkgName(file)
	if pkg == "" {
		return nil
	}

	handles := handleNames(file, pkg)
	if len(handles) == 0 {
		return nil
	}

	var diags []analysis.Diagnostic

	ast.Inspect(file, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if !ok || !isSkip(sel.Sel.Name) || !handles[baseName(sel.X)] {
			return true
		}

		pos := fset.Position(sel.Pos())
		if analysis.NolintOnLines(fset, file, "testskip", pos.Line, pos.Line) {
			return true
		}

		diags = append(diags, analysis.Diagnostic{
			File: filename,
			Line: pos.Line,
			Message: "t." + sel.Sel.Name + " is not allowed; gate platform-specific" +
				" tests with build tags instead",
		})

		return true
	})

	return diags
}

func handleNames(file *ast.File, pkg string) map[string]bool {
	names := make(map[string]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		field, ok := node.(*ast.Field)
		if !ok || !analysis.IsTestingHandle(field.Type, pkg) {
			return true
		}
		for _, name := range field.Names {
			names[name.Name] = true
		}
		return true
	})
	return names
}

func isSkip(name string) bool {
	switch name {
	case "Skip", "Skipf", "SkipNow":
		return true
	}
	return false
}

func baseName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	}
	return ""
}
