package commands

import (
	"bytes"
	"testing"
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
		"packages":          "string",
		"src-prefix":        "string",
		"test-dir":          "string",
		"shard":             "string",
		"default-threshold": "float64",
	})
}

func TestNewCovgateCommand_FlagDefaults(t *testing.T) {
	flags := NewCovgateCommand().Flags()
	assertStringDefaults(t, flags, map[string]string{
		"packages": "./...", "src-prefix": "pkg", "test-dir": "", "shard": "",
	})
	assertFloatDefaults(t, flags, map[string]float64{"default-threshold": 100.0})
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
