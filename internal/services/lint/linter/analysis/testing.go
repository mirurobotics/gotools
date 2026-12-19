package analysis

import (
	"go/ast"
	"maps"
	"slices"
)

// TestingHandleSelectors returns handle method selectors; params match in their decl.
func TestingHandleSelectors(file *ast.File, methods ...string) []*ast.SelectorExpr {
	pkg := TestingPkgName(file)
	if pkg == "" {
		return nil
	}

	fields := structHandleNames(file, pkg)
	var sels []*ast.SelectorExpr
	for _, decl := range file.Decls {
		handles := testingHandleNames(decl, pkg)
		maps.Copy(handles, fields)
		sels = append(sels, handleMethodSelectors(decl, handles, methods)...)
	}
	return sels
}

// TestingPkgName returns the local name of the testing import, or "".
func TestingPkgName(file *ast.File) string { return PkgImportName(file, "testing") }

func structHandleNames(file *ast.File, pkg string) map[string]bool {
	names := make(map[string]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		if structType, ok := node.(*ast.StructType); ok {
			maps.Copy(names, testingHandleNames(structType, pkg))
		}
		return true
	})
	return names
}

func testingHandleNames(root ast.Node, pkg string) map[string]bool {
	names := make(map[string]bool)
	ast.Inspect(root, func(node ast.Node) bool {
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

func handleMethodSelectors(
	decl ast.Decl, handles map[string]bool, methods []string,
) []*ast.SelectorExpr {
	var sels []*ast.SelectorExpr
	ast.Inspect(decl, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if ok && isHandleMethod(sel, handles, methods) {
			sels = append(sels, sel)
		}
		return true
	})
	return sels
}

func isHandleMethod(
	sel *ast.SelectorExpr, handles map[string]bool, methods []string,
) bool {
	base := BaseIdent(sel.X)
	return base != nil && handles[base.Name] && slices.Contains(methods, sel.Sel.Name)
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
