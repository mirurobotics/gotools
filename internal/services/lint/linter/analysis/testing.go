package analysis

import (
	"go/ast"
	"slices"
)

// TestingHandleSelectors returns the selectors of methods on testing handles,
// matching handle names across the whole file.
func TestingHandleSelectors(file *ast.File, methods ...string) []*ast.SelectorExpr {
	pkg := TestingPkgName(file)
	if pkg == "" {
		return nil
	}

	handles := testingHandleNames(file, pkg)
	if len(handles) == 0 {
		return nil
	}

	var sels []*ast.SelectorExpr
	ast.Inspect(file, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if ok && isHandleMethod(sel, handles, methods) {
			sels = append(sels, sel)
		}
		return true
	})
	return sels
}

// TestingPkgName returns the local name of the testing import, or "".
func TestingPkgName(file *ast.File) string { return PkgImportName(file, "testing") }

func testingHandleNames(file *ast.File, pkg string) map[string]bool {
	names := make(map[string]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		field, ok := node.(*ast.Field)
		if !ok || !IsTestingHandle(field.Type, pkg) {
			return true
		}
		for _, name := range field.Names {
			names[name.Name] = true
		}
		return true
	})
	return names
}

func isHandleMethod(
	sel *ast.SelectorExpr, handles map[string]bool, methods []string,
) bool {
	return slices.Contains(methods, sel.Sel.Name) && handles[selectorBase(sel.X)]
}

func selectorBase(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	}
	return ""
}

// IsTestingType reports whether expr is a test handle or *testing.M.
func IsTestingType(expr ast.Expr, testingPkg string) bool {
	if IsTestingHandle(expr, testingPkg) {
		return true
	}
	name, isPtr := QualifiedTypeName(expr, testingPkg)
	return isPtr && name == "M"
}

// IsTestingHandle reports whether expr is *testing.T, B or F, or testing.TB.
func IsTestingHandle(expr ast.Expr, testingPkg string) bool {
	name, isPtr := QualifiedTypeName(expr, testingPkg)
	switch name {
	case "T", "B", "F":
		return isPtr
	case "TB":
		return !isPtr
	}
	return false
}

// IsTestingIface reports whether expr is TestingI or pkg.TestingI.
func IsTestingIface(expr ast.Expr) bool {
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		if _, isPkg := sel.X.(*ast.Ident); !isPkg {
			return false
		}
		expr = sel.Sel
	}
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == "TestingI"
}
