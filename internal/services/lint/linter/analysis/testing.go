package analysis

import (
	"go/ast"
	"slices"
)

type testingHandles struct {
	params map[string]bool
	fields map[string]bool
}

// TestingHandleSelectors returns handle method selectors; params match in their decl.
func TestingHandleSelectors(file *ast.File, methods ...string) []*ast.SelectorExpr {
	pkg := TestingPkgName(file)
	if pkg == "" {
		return nil
	}

	fields := fieldHandleNames(file, pkg)
	var sels []*ast.SelectorExpr
	for _, decl := range file.Decls {
		handles := testingHandles{params: paramHandleNames(decl, pkg), fields: fields}
		sels = append(sels, handleMethodSelectors(decl, handles, methods)...)
	}
	return sels
}

// TestingPkgName returns the local name of the testing import, or "".
func TestingPkgName(file *ast.File) string { return PkgImportName(file, "testing") }

func fieldHandleNames(file *ast.File, pkg string) map[string]bool {
	names := make(map[string]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		if structType, ok := node.(*ast.StructType); ok {
			addHandleNames(names, structType.Fields, pkg)
		}
		return true
	})
	return names
}

func paramHandleNames(decl ast.Decl, pkg string) map[string]bool {
	names := make(map[string]bool)
	ast.Inspect(decl, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			addHandleNames(names, node.Recv, pkg)
		case *ast.FuncType:
			addHandleNames(names, node.Params, pkg)
			addHandleNames(names, node.Results, pkg)
		}
		return true
	})
	return names
}

func addHandleNames(names map[string]bool, fields *ast.FieldList, pkg string) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		if !IsTestingHandle(field.Type, pkg) {
			continue
		}
		for _, name := range field.Names {
			names[name.Name] = true
		}
	}
}

func handleMethodSelectors(
	decl ast.Decl, handles testingHandles, methods []string,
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
	sel *ast.SelectorExpr, handles testingHandles, methods []string,
) bool {
	base := BaseIdent(sel.X)
	if base == nil || !slices.Contains(methods, sel.Sel.Name) {
		return false
	}
	if _, isField := ast.Unparen(sel.X).(*ast.SelectorExpr); isField {
		return handles.fields[base.Name]
	}
	return handles.params[base.Name]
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
