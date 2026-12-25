package gocover

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func dropGenerated(coverFile, pkg string) (bool, error) {
	generated, err := listGeneratedFiles(pkg)
	if err != nil {
		return false, err
	}
	//nolint:gosec // G304: trusted file path
	data, err := os.ReadFile(coverFile)
	if err != nil {
		return false, err
	}
	var kept strings.Builder
	hasStatements := false
	for line := range strings.Lines(string(data)) {
		file, block, isBlock := strings.Cut(line, ".go:")
		if isBlock && generated[path.Base(file)+".go"] {
			continue
		}
		kept.WriteString(line)
		if isBlock && strings.Fields(block)[1] != "0" {
			hasStatements = true
		}
	}
	return hasStatements, os.WriteFile(coverFile, []byte(kept.String()), 0o600)
}

func listGeneratedFiles(pkg string) (map[string]bool, error) {
	const goFiles = `{{range .GoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}` +
		`{{range .CgoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}`
	out, err := ExecOutput(nil, "go", "list", "-f", goFiles, pkg)
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", pkg, err)
	}
	generated := make(map[string]bool)
	for _, file := range NonEmptyLines(out) {
		mode := parser.ParseComments | parser.PackageClauseOnly
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, mode)
		if err != nil {
			return nil, err
		}
		generated[filepath.Base(file)] = ast.IsGenerated(parsed)
	}
	return generated, nil
}
