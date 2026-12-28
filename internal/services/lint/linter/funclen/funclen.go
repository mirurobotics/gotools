package funclen

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
)

// Check reports functions over maxLen code lines; a multi-line literal counts as one.
func Check(
	fset *token.FileSet,
	filename string,
	file *ast.File,
	src []byte,
	maxLen int,
) []analysis.Diagnostic {
	if maxLen <= 0 {
		return nil
	}
	allLines := bytes.Split(src, []byte("\n"))

	var diags []analysis.Diagnostic
	ast.Inspect(file, func(node ast.Node) bool {
		labeled := funcBody(node)
		if labeled.body == nil {
			return true
		}
		count := countLines(fset, labeled.body, allLines)
		if count <= maxLen {
			return true
		}
		pos := fset.Position(node.Pos())
		if analysis.NolintOnLines(fset, file, "funclen", pos.Line-1, pos.Line) {
			return true
		}
		diags = append(diags, analysis.Diagnostic{
			File: filename,
			Line: pos.Line,
			Message: fmt.Sprintf(
				"%s is %d lines (limit %d)",
				labeled.label,
				count,
				maxLen,
			),
		})
		return true
	})
	return diags
}

type labeledBody struct {
	body  *ast.BlockStmt
	label string
}

func funcBody(node ast.Node) labeledBody {
	switch node := node.(type) {
	case *ast.FuncDecl:
		return labeledBody{body: node.Body, label: "function " + node.Name.Name}
	case *ast.FuncLit:
		return labeledBody{body: node.Body, label: "anonymous function"}
	}
	return labeledBody{body: nil, label: ""}
}

func countLines(fset *token.FileSet, body *ast.BlockStmt, allLines [][]byte) int {
	startLine := fset.Position(body.Lbrace).Line
	endLine := min(fset.Position(body.Rbrace).Line, len(allLines)+1)
	skip := literalTailLines(fset, body)

	count := 0
	for lineNum := startLine + 1; lineNum < endLine; lineNum++ {
		if !skip[lineNum] && isCodeLine(allLines[lineNum-1]) {
			count++
		}
	}
	return count
}

func literalTailLines(fset *token.FileSet, body *ast.BlockStmt) map[analysis.Line]bool {
	skip := make(map[analysis.Line]bool)
	codeStarts := make(map[analysis.Line]bool)
	var closingLines []int
	ast.Inspect(body, func(node ast.Node) bool {
		switch node.(type) {
		case nil, *ast.CommentGroup, *ast.Comment:
			return false
		}
		codeStarts[fset.Position(node.Pos()).Line] = true
		lit, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		first := fset.Position(lit.Pos()).Line
		last := fset.Position(lit.End()).Line
		for line := first + 1; line <= last; line++ {
			skip[line] = true
		}
		closingLines = append(closingLines, last)
		return false
	})
	for _, line := range closingLines {
		if codeStarts[line] {
			delete(skip, line)
		}
	}
	return skip
}

func isCodeLine(line []byte) bool {
	trimmed := strings.TrimSpace(string(line))
	return trimmed != "" && !strings.HasPrefix(trimmed, "//")
}
