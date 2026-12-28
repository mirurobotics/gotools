package analysis

import (
	"go/ast"
	"slices"
)

// TestingHandleSelectors returns handle method selectors; idents resolve by scope.
func TestingHandleSelectors(file *ast.File, methods ...string) []*ast.SelectorExpr {
	pkg := TestingPkgName(file)
	if pkg == "" {
		return nil
	}

	selectorNames := selectorHandleNames(file, pkg)
	var sels []*ast.SelectorExpr
	ast.Inspect(file, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if ok && isHandleMethod(sel, pkg, selectorNames, methods) {
			sels = append(sels, sel)
		}
		return true
	})
	return sels
}

// TestingPkgName returns the local name of the testing import, or "".
func TestingPkgName(file *ast.File) string { return PkgImportName(file, "testing") }

type handleName = string

func selectorHandleNames(file *ast.File, pkg string) map[handleName]bool {
	names := make(map[handleName]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.StructType:
			addHandleNames(names, node.Fields, pkg)
		case *ast.FuncDecl:
			addHandleNames(names, node.Type.Params, pkg)
		}
		return true
	})
	return names
}

func addHandleNames(names map[handleName]bool, fields *ast.FieldList, pkg string) {
	for _, field := range fields.List {
		if !IsTestingHandle(field.Type, pkg) {
			continue
		}
		for _, name := range field.Names {
			names[name.Name] = true
		}
	}
}

func isHandleMethod(
	sel *ast.SelectorExpr, pkg string,
	selectorNames map[handleName]bool, methods []string,
) bool {
	base := BaseIdent(sel.X)
	if base == nil || !slices.Contains(methods, sel.Sel.Name) {
		return false
	}
	if isFieldAccess(sel.X) {
		return selectorNames[base.Name]
	}
	if base.Obj == nil {
		return false
	}
	decl, ok := base.Obj.Decl.(*ast.Field)
	return ok && IsTestingHandle(decl.Type, pkg)
}

func isFieldAccess(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.ParenExpr:
		return isFieldAccess(expr.X)
	case *ast.StarExpr:
		return isFieldAccess(expr.X)
	case *ast.SelectorExpr:
		return true
	}
	return false
}

// IsTestingType reports whether expr is a test handle or *testing.M.
func IsTestingType(expr ast.Expr, testingPkg string) bool {
	if IsTestingHandle(expr, testingPkg) {
		return true
	}
	typ := QualifiedTypeOf(expr, testingPkg)
	return typ.IsPtr && typ.Name == "M"
}

// IsTestingHandle reports whether expr is *testing.T, B or F, or testing.TB.
func IsTestingHandle(expr ast.Expr, testingPkg string) bool {
	typ := QualifiedTypeOf(expr, testingPkg)
	switch typ.Name {
	case "T", "B", "F":
		return typ.IsPtr
	case "TB":
		return !typ.IsPtr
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
