package commands

import (
	"os"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"

	"github.com/spf13/cobra"
)

func TestExtraTestsCount(t *testing.T) {
	const covering = "package shared\n\n" +
		"import (\n\t\"testing\"\n\n\t\"testmod/mypkg\"\n)\n\n" +
		"func TestF(*testing.T) { mypkg.F() }\n"
	commands := map[cmdName]func() *cobra.Command{
		"covgate": NewCovgateCommand, "covratchet": NewCovratchetCommand,
	}
	for name, newCommand := range commands {
		t.Run(name, func(t *testing.T) {
			testutil.WriteTestModule(
				t, "package mypkg\n\nfunc F() int { return 1 }\n", "package mypkg\n",
			)
			if err := os.MkdirAll("tests/shared", 0o750); err != nil {
				t.Fatal(err)
			}
			writeFile(t, "tests/shared/shared_test.go", covering)
			writeFile(t, "gotools.yaml", "extra_tests:\n  mypkg: ./tests/...\n")
			cmd := newCommand()
			if err := cmd.Flags().Set("packages", "./mypkg"); err != nil {
				t.Fatal(err)
			}
			if err := cmd.RunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if name == "covratchet" {
				score, err := os.ReadFile("mypkg/.covgate")
				if err != nil || string(score) != "100.0\n" {
					t.Errorf("mypkg/.covgate = %q, %v; want 100.0", score, err)
				}
			}
		})
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
