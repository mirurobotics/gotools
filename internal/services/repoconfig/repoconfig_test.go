package repoconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoad(t *testing.T) {
	noSections := map[string]map[string]string{}
	policy80 := CoveragePolicy{Min: 80, Exempt: nil, BelowMin: map[string]float64{}}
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
			want:  Config{Sections: noSections, Coverage: policy80},
		},
		{
			name: "sections keyed by command path",
			setup: writeConfig(
				"lint:\n  fix: false\n  max-line-width: 100\n" +
					"deps update:\n  paths: ./cmd\n",
			),
			want: Config{Coverage: policy80, Sections: map[string]map[string]string{
				"lint":        {"fix": "false", "max-line-width": "100"},
				"deps update": {"paths": "./cmd"},
			}},
		},
		{
			name: "coverage policy",
			setup: writeConfig("min_coverage: 100\ncoverage_exempt: {pkg/a: mocks}\n" +
				"coverage_below_min: {pkg/b: 99.9}\n"),
			want: Config{Sections: noSections, Coverage: CoveragePolicy{
				Min:      100,
				Exempt:   map[string]string{"pkg/a": "mocks"},
				BelowMin: map[string]float64{"pkg/b": 99.9},
			}},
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

func TestLoad_InvalidCoveragePolicy(t *testing.T) {
	for _, config := range []string{
		"min_coverage: 79.9",
		"min_coverage: 100.1",
		"coverage_exempt: {pkg/a: ' '}",
		"coverage_exempt: {pkg/a: mocks}\ncoverage_below_min: {pkg/a: 70}",
		"coverage_below_min: {pkg/a: 80}",
		"coverage_below_min: {pkg/a: -1}",
		"coverage_below_min: {pkg/a: }",
	} {
		dir := t.TempDir()
		writeConfig(config)(t, dir)
		if got, err := Load(dir); err == nil {
			t.Errorf("Load() with %q = %v, want error", config, got)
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
