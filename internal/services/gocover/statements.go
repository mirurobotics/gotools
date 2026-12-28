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
	handWritten, err := listHandWrittenFiles(pkg)
	if err != nil {
		return statements{}, err
	}
	profiles, err := cover.ParseProfiles(coverFile)
	if err != nil {
		return statements{}, fmt.Errorf("parse coverage profile: %w", err)
	}
	counted := statements{exist: len(handWritten) > 0, covered: 0, total: 0}
	for _, profile := range profiles {
		if handWritten[path.Base(profile.FileName)] {
			counted.addBlocks(profile.Blocks)
		}
	}
	return counted, nil
}

type fileName = string

func listHandWrittenFiles(pkg string) (map[fileName]bool, error) {
	const goFiles = `{{range .GoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}` +
		`{{range .CgoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}`
	out, err := ExecOutput(nil, "go", "list", "-f", goFiles, pkg)
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", pkg, err)
	}
	handWritten := make(map[fileName]bool)
	for _, file := range NonEmptyLines(out) {
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if !ast.IsGenerated(parsed) {
			addProfiledFiles(handWritten, fset, parsed)
		}
	}
	return handWritten, nil
}

func addProfiledFiles(names map[fileName]bool, fset *token.FileSet, file *ast.File) {
	ast.Inspect(file, func(node ast.Node) bool {
		var body *ast.BlockStmt
		switch function := node.(type) {
		case *ast.FuncDecl:
			if function.Name.Name == "_" {
				return false
			}
			body = function.Body
		case *ast.FuncLit:
			body = function.Body
		}
		if body != nil && len(body.List) > 0 {
			names[filepath.Base(fset.Position(node.Pos()).Filename)] = true
		}
		return true
	})
}

type statements struct {
	exist   bool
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
