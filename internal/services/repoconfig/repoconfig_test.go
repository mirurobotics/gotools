package repoconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mirurobotics/gotools/internal/services/gocover"
)

func TestLoad(t *testing.T) {
	noSections := map[CmdPath]FlagValues{}
	//nolint:exhaustruct // test uses partial initialization
	tests := []struct {
		name    string
		setup   func(t *testing.T, dir string)
		want    Config
		wantErr bool
	}{
		{
			name:  "missing file",
			setup: func(*testing.T, string) {},
			want:  Config{Sections: noSections, MinCoverage: 80},
		},
		{
			name: "sections keyed by command path",
			setup: writeConfig(
				"lint:\n  fix: false\n  max-line-width: 100\n" +
					"deps update:\n  paths: ./cmd\n",
			),
			want: Config{MinCoverage: 80, Sections: map[CmdPath]FlagValues{
				"lint":        {"fix": "false", "max-line-width": "100"},
				"deps update": {"paths": "./cmd"},
			}},
		},
		{
			name:  "minimum coverage",
			setup: writeConfig("min_coverage: 100\n"),
			want:  Config{Sections: noSections, MinCoverage: 100},
		},
		{
			name:  "extra tests",
			setup: writeConfig("extra_tests:\n  internal/foo: ./tests/bar/...\n"),
			want: Config{
				Sections: noSections, MinCoverage: 80,
				ExtraTests: gocover.ExtraTests{"internal/foo": "./tests/bar/..."},
			},
		},
		{name: "null value", setup: writeConfig("lint:\n  paths:\n"), wantErr: true},
		{name: "malformed yaml", setup: writeConfig("lint: [\n"), wantErr: true},
		{
			name:    "list value",
			setup:   writeConfig("lint:\n  paths: [a, b]\n"),
			wantErr: true,
		},
		{
			name:    "map value",
			setup:   writeConfig("lint:\n  paths:\n    a: b\n"),
			wantErr: true,
		},
		{
			name: "unreadable file",
			setup: func(t *testing.T, dir string) {
				t.Helper()
				//nolint:gosec // G301: test directory
				if err := os.Mkdir(filepath.Join(dir, FileName), 0o755); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.setup(t, dir)

			got, err := Load(dir)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Load() = %v, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() returned error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Load() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestLoad_InvalidMinCoverage(t *testing.T) {
	for _, config := range []string{"min_coverage: 79.9", "min_coverage: 100.1"} {
		dir := t.TempDir()
		writeConfig(config)(t, dir)
		if got, err := Load(dir); err == nil {
			t.Errorf("Load() with %q = %v, want error", config, got)
		}
	}
}

func TestLoad_InvalidExtraTests(t *testing.T) {
	for _, value := range []string{"", "-skip=TestBroken", "tests/bar"} {
		dir := t.TempDir()
		writeConfig("extra_tests:\n  internal/foo: "+value+"\n")(t, dir)
		if got, err := Load(dir); err == nil {
			t.Errorf("Load() with %q = %v, want error", value, got)
		}
	}
}

func writeConfig(content string) func(t *testing.T, dir string) {
	return func(t *testing.T, dir string) {
		t.Helper()
		path := filepath.Join(dir, FileName)
		//nolint:gosec // G306: test file
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
