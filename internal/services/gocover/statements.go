package gocover

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"path"
	"path/filepath"

	"golang.org/x/tools/cover"
)

func countStatements(coverFile, pkg string) (statements, error) {
	generated, err := listGeneratedFiles(pkg)
	if err != nil {
		return statements{}, err
	}
	profiles, err := cover.ParseProfiles(coverFile)
	if err != nil {
		return statements{}, fmt.Errorf("parse coverage profile: %w", err)
	}
	var counted statements
	for _, profile := range profiles {
		if !generated[path.Base(profile.FileName)] {
			counted.addBlocks(profile.Blocks)
		}
	}
	return counted, nil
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

type statements struct {
	covered int
	total   int
}

func (s *statements) addBlocks(blocks []cover.ProfileBlock) {
	for _, block := range blocks {
		s.total += block.NumStmt
		if block.Count > 0 {
			s.covered += block.NumStmt
		}
	}
}

func (s *statements) percent() float64 {
	if s.total == 0 {
		return 0
	}
	return math.Round(float64(s.covered)/float64(s.total)*1000) / 10
}
