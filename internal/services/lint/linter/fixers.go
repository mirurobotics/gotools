package linter

import (
	"go/ast"
	"go/token"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
	"github.com/mirurobotics/gotools/internal/services/lint/linter/collapse"
	"github.com/mirurobotics/gotools/internal/services/lint/linter/funcinline"
	"github.com/mirurobotics/gotools/internal/services/lint/linter/funcorder"
	"github.com/mirurobotics/gotools/internal/services/lint/linter/funcsig"
)

func applyCandidateFixers(input checkInput, cfg Config) (checkInput, error) {
	fixers := []struct {
		rule Rule
		find func(*token.FileSet, *ast.File, []byte, int, int) []analysis.Candidate
	}{
		{RuleCollapse, collapse.FindCandidates},
		{RuleFuncSig, funcsig.FindCandidates},
		{RuleFuncInline, funcinline.FindCandidates},
	}
	for _, fixer := range fixers {
		if !cfg.runRule(fixer.rule) {
			continue
		}
		candidates := fixer.find(
			input.fset, input.f, input.src, cfg.MaxLineWidth, cfg.TabWidth,
		)
		if len(candidates) == 0 {
			continue
		}
		fixedSrc := analysis.Fix(input.fset, input.src, candidates)
		var err error
		input, err = reparse(input.path, fixedSrc)
		if err != nil {
			return checkInput{}, err
		}
	}
	return input, nil
}

func applyOrderFixer(input checkInput, cfg Config) (checkInput, error) {
	if !cfg.runRule(RuleFuncOrder) {
		return input, nil
	}
	return adoptOrderFix(input, funcorder.Fix(input.fset, input.f, input.src))
}

func adoptOrderFix(input checkInput, fixed []byte) (checkInput, error) {
	if fixed == nil {
		return input, nil
	}
	reparsed, err := reparse(input.path, fixed)
	if err != nil {
		return input, err
	}
	return reparsed, nil
}
