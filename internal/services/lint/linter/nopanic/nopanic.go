package nopanic

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	if isTestCode(filename) {
		return nil
	}

	var diags []analysis.Diagnostic
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := panickingName(call)
		if name == nil || isConstantRegexp(file, call) {
			return true
		}
		diags = append(diags, analysis.Diagnostic{
			File:    filename,
			Line:    fset.Position(name.Pos()).Line,
			Message: name.Name + " is not allowed; return an error instead",
		})
		return true
	})
	return diags
}

func isTestCode(filename string) bool {
	dirs := strings.Split(filepath.ToSlash(filename), "/")
	return analysis.IsTestFile(filename) || slices.Contains(dirs, "tests")
}

func panickingName(call *ast.CallExpr) *ast.Ident {
	switch fun := withoutTypeArgs(call.Fun).(type) {
	case *ast.Ident:
		if fun.Name == "panic" && fun.Obj == nil {
			return fun
		}
	case *ast.SelectorExpr:
		if isMust(fun.Sel.Name) || isLogPanic(fun.Sel.Name) {
			return fun.Sel
		}
	}
	return nil
}

func withoutTypeArgs(fun ast.Expr) ast.Expr {
	fun = ast.Unparen(fun)
	switch generic := fun.(type) {
	case *ast.IndexExpr:
		return ast.Unparen(generic.X)
	case *ast.IndexListExpr:
		return ast.Unparen(generic.X)
	}
	return fun
}

func isMust(name string) bool {
	suffix, ok := strings.CutPrefix(name, "Must")
	if !ok || suffix == "" {
		return ok
	}
	char, _ := utf8.DecodeRuneInString(suffix)
	return unicode.IsUpper(char)
}

func isLogPanic(name string) bool {
	switch name {
	case "Panic", "Panicf", "Panicln", "Panicw":
		return true
	}
	return false
}

func isConstantRegexp(file *ast.File, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !isRegexpCompile(sel.Sel.Name) || len(call.Args) != 1 {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Obj != nil || pkg.Name != analysis.PkgImportName(file, "regexp") {
		return false
	}
	return isConstantText(call.Args[0])
}

func isRegexpCompile(name string) bool {
	return name == "MustCompile" || name == "MustCompilePOSIX"
}

func isConstantText(expr ast.Expr) bool {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return true
	case *ast.BinaryExpr:
		return isConstantText(expr.X) && isConstantText(expr.Y)
	case *ast.Ident:
		return expr.Obj != nil && expr.Obj.Kind == ast.Con
	}
	return false
}
