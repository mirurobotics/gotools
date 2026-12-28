package commands

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/repoconfig"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestNewCovratchetCommand_Metadata(t *testing.T) {
	cmd := NewCovratchetCommand()

	if cmd.Use != "covratchet" {
		t.Errorf("Use = %q, want %q", cmd.Use, "covratchet")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
	if cmd.RunE == nil {
		t.Error("RunE is nil")
	}
}

func TestNewCovratchetCommand_Flags(t *testing.T) {
	assertFlagTypes(t, NewCovratchetCommand().Flags(), flagTypes{
		"packages":   "string",
		"src-prefix": "string",
		"test-dir":   "string",
	})
}

func TestNewCovratchetCommand_FlagDefaults(t *testing.T) {
	flags := NewCovratchetCommand().Flags()
	assertStringDefaults(t, flags, repoconfig.FlagValues{
		"packages": "./...", "src-prefix": "pkg", "test-dir": "",
	})
}

func TestNewCovratchetCommand_NoDefaultThreshold(t *testing.T) {
	cmd := NewCovratchetCommand()
	flag := cmd.Flags().Lookup("default-threshold")
	if flag != nil {
		t.Error("covratchet should not have a default-threshold flag")
	}
}

func TestNewCovratchetCommand_AppliesMinCoverage(t *testing.T) {
	testutil.WriteTestModule(t, "package mypkg\n\nfunc F() int { return 1 }\n",
		"package mypkg\n\nimport \"testing\"\n\nfunc TestNothing(*testing.T) {}\n")
	cmd := NewCovratchetCommand()
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("mypkg/.covgate"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("package under the minimum: stat .covgate = %v, want no file", err)
	}
	tooLow := []byte("min_coverage: 50\n")
	if err := os.WriteFile("gotools.yaml", tooLow, 0o600); err != nil {
		t.Fatal(err)
	}
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "min_coverage") {
		t.Errorf("min_coverage under 80: err = %v, want it named", err)
	}
}

func TestNewCovratchetCommand_Help(t *testing.T) {
	cmd := NewCovratchetCommand()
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
