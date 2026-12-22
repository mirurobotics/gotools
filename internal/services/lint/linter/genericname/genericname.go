package genericname

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

func Check(fset *token.FileSet, filename string, file *ast.File) []analysis.Diagnostic {
	name := file.Name.Name
	if !isGeneric(strings.TrimSuffix(name, "_test")) {
		return nil
	}
	if analysis.HasPackageNolint(fset, file, "genericname") {
		return nil
	}
	pos := fset.Position(file.Name.Pos())
	return []analysis.Diagnostic{{
		File: filename,
		Line: pos.Line,
		Message: fmt.Sprintf(
			"package name %q is generic; name the package for what it holds",
			name,
		),
	}}
}

func isGeneric(name string) bool {
	switch name {
	case "util", "utils", "helper", "helpers", "common", "misc":
		return true
	}
	return false
}
