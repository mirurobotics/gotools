package analysis

import "go/ast"

// BaseIdent returns the named type under pointers, parens, type args, and selectors.
func BaseIdent(expr ast.Expr) *ast.Ident {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr
	case *ast.StarExpr:
		return BaseIdent(expr.X)
	case *ast.ParenExpr:
		return BaseIdent(expr.X)
	case *ast.SelectorExpr:
		return expr.Sel
	case *ast.IndexExpr:
		return BaseIdent(expr.X)
	case *ast.IndexListExpr:
		return BaseIdent(expr.X)
	}
	return nil
}

type QualifiedType struct {
	Name  string
	IsPtr bool
}

// QualifiedTypeOf returns X and its pointer flag for pkg.X or *pkg.X, or a zero value.
func QualifiedTypeOf(expr ast.Expr, pkg string) QualifiedType {
	unqualified := QualifiedType{Name: "", IsPtr: false}
	if pkg == "" {
		return unqualified
	}
	star, isPtr := expr.(*ast.StarExpr)
	if isPtr {
		expr = star.X
	}
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return unqualified
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok || pkgIdent.Name != pkg {
		return unqualified
	}
	return QualifiedType{Name: sel.Sel.Name, IsPtr: isPtr}
}
