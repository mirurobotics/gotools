package commands

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestNewCovgateCommand_Metadata(t *testing.T) {
	cmd := NewCovgateCommand()

	if cmd.Use != "covgate" {
		t.Errorf("Use = %q, want %q", cmd.Use, "covgate")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
	if cmd.RunE == nil {
		t.Error("RunE is nil")
	}
}

func TestNewCovgateCommand_Flags(t *testing.T) {
	assertFlagTypes(t, NewCovgateCommand().Flags(), map[string]string{
		"packages":   "string",
		"src-prefix": "string",
		"test-dir":   "string",
	})
}

func TestNewCovgateCommand_FlagDefaults(t *testing.T) {
	flags := NewCovgateCommand().Flags()
	assertStringDefaults(t, flags, map[string]string{
		"packages": "./...", "src-prefix": "pkg", "test-dir": "",
	})
	assertFloatDefaults(t, flags, map[string]float64{"tightness-tolerance": 0.5})
}

func TestNewCovgateCommand_AppliesMinCoverage(t *testing.T) {
	testutil.WriteTestModule(t, "package mypkg\n\nfunc F() int { return 1 }\n",
		"package mypkg\n\nimport \"testing\"\n\nfunc TestNothing(*testing.T) {}\n")
	cmd := NewCovgateCommand()
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "coverage gate failed") {
		t.Errorf("uncovered package: err = %v, want a failed gate", err)
	}
	config := []byte("coverage_exempt:\n  mypkg: generated\n")
	if err := os.WriteFile("gotools.yaml", config, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Errorf("exempt package: %v", err)
	}
	tooLow := []byte("min_coverage: 50\n")
	if err := os.WriteFile("gotools.yaml", tooLow, 0o600); err != nil {
		t.Fatal(err)
	}
	err = cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "min_coverage") {
		t.Errorf("min_coverage under 80: err = %v, want it named", err)
	}
}

func TestNewCovgateCommand_Help(t *testing.T) {
	cmd := NewCovgateCommand()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)

	err := cmd.Help()
	if err != nil {
		t.Fatalf("Help() returned error: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("help output is empty")
	}
}

func TestNewCovgateCommand_ReadsCoverageBase(t *testing.T) {
	testutil.MakePkgDirs(t, "listed")
	config := []byte("coverage_below_min: [listed]\n")
	if err := os.WriteFile("gotools.yaml", config, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("COVERAGE_BASE", "no-such-ref")
	cmd := NewCovgateCommand()
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "git ls-tree no-such-ref") {
		t.Errorf("err = %v, want it to name the missing ref", err)
	}
}
