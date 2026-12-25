package linter

import (
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
	"github.com/mirurobotics/gotools/internal/services/lint/linter/imports"
)

type Summary struct {
	Diags      int
	FilesFixed int
}

// Run processes all Go files under path, counting diagnostics and files fixed.
func Run(path string, doFix bool, cfg Config) (Summary, error) {
	if cfg.Out == nil {
		cfg.Out = os.Stdout
	}
	if cfg.Err == nil {
		cfg.Err = os.Stderr
	}

	files, err := FindGoFiles(path)
	if err != nil {
		return Summary{}, err
	}

	var summary Summary
	for _, filePath := range files {
		result, err := ProcessFile(filePath, doFix, cfg)
		if err != nil {
			_, _ = fmt.Fprintf(cfg.Err, "warning: %s: %v\n", filePath, err)
			continue
		}
		summary.Diags += result.Diags
		if result.Fixed {
			summary.FilesFixed++
		}
	}

	return summary, nil
}

// FindGoFiles returns .go files under root, skipping hidden, vendor, testdata, codegen.
func FindGoFiles(root string) ([]string, error) {
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if path != root && skipDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".go" {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func skipDir(name string) bool {
	switch name {
	case "vendor", "testdata", "codegen":
		return true
	}
	return strings.HasPrefix(name, ".")
}

type FileResult struct {
	Diags int
	Fixed bool
}

// ProcessFile lints or fixes a single file.
func ProcessFile(path string, doFix bool, cfg Config) (FileResult, error) {
	info, err := os.Stat(path)
	if err != nil {
		return FileResult{}, err
	}
	// #nosec G304 -- this tool intentionally reads the caller-specified file path.
	src, err := os.ReadFile(path)
	if err != nil {
		return FileResult{}, err
	}

	if analysis.IsGeneratedFile(src) {
		return FileResult{Diags: 0, Fixed: false}, nil
	}

	input, err := reparse(path, src)
	if err != nil {
		return FileResult{}, err
	}

	blocks := imports.ExtractBlocks(input.f)

	if doFix {
		return processFixMode(input, blocks, info, cfg)
	}
	return processCheckMode(input, blocks, cfg), nil
}

func processFixMode(
	input checkInput, blocks []imports.ImportBlock, info os.FileInfo, cfg Config,
) (FileResult, error) {
	src := input.src
	fixed := src
	if cfg.runRule(RuleImports) {
		fixed = imports.Fix(input.fset, src, blocks)
	}
	var err error
	if string(fixed) != string(src) {
		input, err = reparse(input.path, fixed)
		if err != nil {
			return FileResult{}, err
		}
	}

	input, err = applyCandidateFixers(input, cfg)
	if err != nil {
		return FileResult{}, err
	}
	input, err = applyOrderFixer(input, cfg)
	skipped := warnFixSkipped(cfg.Err, input.path, err)

	didFix := string(input.src) != string(src)
	if didFix {
		//nolint:gosec // path is from FindGoFiles, not user input
		if err := os.WriteFile(input.path, input.src, info.Mode()); err != nil {
			return FileResult{}, err
		}
		_, _ = fmt.Fprintf(cfg.Out, "fixed: %s\n", input.path)
	}

	diags := runChecks(input, cfg, false)
	for _, diag := range diags {
		_, _ = fmt.Fprintln(cfg.Out, diag)
	}
	return FileResult{Diags: len(diags) + skipped, Fixed: didFix}, nil
}

func reparse(path string, src []byte) (checkInput, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	return checkInput{fset, path, file, src}, err
}

func warnFixSkipped(out io.Writer, path string, err error) int {
	if err == nil {
		return 0
	}
	const msg = "warning: %s: funcorder fix produced invalid Go: %v\n"
	_, _ = fmt.Fprintf(out, msg, path, err)
	return 1
}

func processCheckMode(
	input checkInput, blocks []imports.ImportBlock, cfg Config,
) FileResult {
	diags := runChecks(input, cfg, true)
	if cfg.runRule(RuleImports) {
		diags = append(
			diags, imports.Check(input.fset, input.path, input.src, blocks)...,
		)
	}
	for _, diag := range diags {
		_, _ = fmt.Fprintln(cfg.Out, diag)
	}
	return FileResult{Diags: len(diags), Fixed: false}
}
