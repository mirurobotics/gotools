package commands

import (
	"bytes"
	"os"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/repoconfig"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestNewCheckCommand_Metadata(t *testing.T) {
	cmd := NewCheckCommand()

	if cmd.Use != "check" {
		t.Errorf("Use = %q, want %q", cmd.Use, "check")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
	if cmd.RunE == nil {
		t.Error("RunE is nil")
	}
}

func TestNewCheckCommand_Flags(t *testing.T) {
	want := flagTypes{"path": "string", "fix": "bool"}
	for name := range linterIntDefaults() {
		want[name] = "int"
	}
	want["exclude"], want["rule"] = "string", "string"
	assertFlagTypes(t, NewCheckCommand().Flags(), want)
}

func TestNewCheckCommand_Help(t *testing.T) {
	cmd := NewCheckCommand()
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

func TestNewCheckCommand_FlagDefaults(t *testing.T) {
	flags := NewCheckCommand().Flags()
	assertStringDefaults(t, flags,
		repoconfig.FlagValues{"path": ".", "exclude": "", "rule": ""})
	assertBoolDefaults(t, flags, flagBools{"fix": false})
	assertIntDefaults(t, flags, linterIntDefaults())
}

func TestNewCheckCommand_FailsOnViolations(t *testing.T) {
	testutil.MakePkgDirs(t, "foo")
	source := []byte("package foo\n\nfunc f() {\n\tg(\n\t\t1,\n\t)\n}\n")
	if err := os.WriteFile("foo/foo.go", source, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := execute(t, "check --path foo --rule collapse")
	if err == nil {
		t.Error("expected error for a violation")
	}
	testutil.AssertRowsOnce(t, out, "1 violation(s) found.")
	out, err = execute(t, "check --path foo --rule collapse --fix")
	if err != nil {
		t.Errorf("fixed violation: %v", err)
	}
	testutil.AssertRowsOnce(t, out, "1 file(s) fixed.")
	if _, err := execute(t, "check --path foo --rule nonexistent"); err == nil {
		t.Error("expected error for an unknown rule")
	}
}
