package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"

	"github.com/spf13/cobra"
)

func TestNewTagCommand_Metadata(t *testing.T) {
	cmd := NewTagCommand()

	if cmd.Use != "tag" {
		t.Errorf("Use = %q, want %q", cmd.Use, "tag")
	}
	if cmd.Short == "" {
		t.Error("Short description is empty")
	}
}

func TestNewTagCommand_Subcommands(t *testing.T) {
	cmd := NewTagCommand()

	want := map[cmdName]bool{"previous": false, "latest": false, "current": false}

	for _, sub := range cmd.Commands() {
		name := sub.Name()
		if _, ok := want[name]; ok {
			want[name] = true
		}
	}

	for name, found := range want {
		if !found {
			t.Errorf("subcommand %q not registered on tag", name)
		}
	}
}

func TestNewTagCommand_PreviousAcceptsMaxOneArg(t *testing.T) {
	cmd := NewTagCommand()
	var prev *cobra.Command
	for _, sub := range cmd.Commands() {
		if sub.Name() == "previous" {
			prev = sub
			break
		}
	}
	if prev == nil {
		t.Fatal("previous subcommand not found")
	}
	if prev.Args == nil {
		t.Error("previous Args validator is nil; expected MaximumNArgs(1)")
	}
}

func TestNewTagCommand_LatestAcceptsMaxOneArg(t *testing.T) {
	cmd := NewTagCommand()
	var latest *cobra.Command
	for _, sub := range cmd.Commands() {
		if sub.Name() == "latest" {
			latest = sub
			break
		}
	}
	if latest == nil {
		t.Fatal("latest subcommand not found")
	}
	if latest.Args == nil {
		t.Error("latest Args validator is nil; expected MaximumNArgs(1)")
	}
}

func TestNewTagCommand_Help(t *testing.T) {
	cmd := NewTagCommand()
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

func TestNewTagCommand_SeparatesErrorsFromTags(t *testing.T) {
	testutil.FakeTool(t, "git", "echo v1.0.0\necho boom >&2\n")
	for _, name := range []string{"previous", "latest", "current"} {
		var out, errOut bytes.Buffer
		cmd := NewTagCommand()
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		cmd.SetArgs([]string{name})
		if err := cmd.Execute(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		stdout, stderr := out.String(), errOut.String()
		if stdout != "v1.0.0\n" || !strings.Contains(stderr, "boom") {
			t.Errorf("%s: stdout = %q, stderr = %q", name, stdout, stderr)
		}
	}
}
