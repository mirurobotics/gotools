package repoconfig

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

const FileName = "gotools.yaml"

type Config struct {
	Sections    map[string]map[string]string
	MinCoverage float64
	ExtraTests  map[string]string
}

func Load(dir string) (Config, error) {
	path := filepath.Join(dir, FileName)
	//nolint:gosec // G304: trusted file path
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	return parse(path, data)
}

func parse(path string, data []byte) (Config, error) {
	var raw struct {
		MinCoverage float64                       `yaml:"min_coverage"`
		ExtraTests  map[string]string             `yaml:"extra_tests"`
		Sections    map[string]map[string]*string `yaml:",inline"`
	}
	raw.MinCoverage = lowestMinCoverage
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := validateMinCoverage(raw.MinCoverage); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := validateExtraTests(raw.ExtraTests); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	sections := make(map[string]map[string]string, len(raw.Sections))
	for name, values := range raw.Sections {
		section, err := toSection(path, name, values)
		if err != nil {
			return Config{}, err
		}
		sections[name] = section
	}
	return Config{
		Sections:    sections,
		MinCoverage: raw.MinCoverage,
		ExtraTests:  raw.ExtraTests,
	}, nil
}

func toSection(
	path, section string, values map[string]*string,
) (map[string]string, error) {
	out := make(map[string]string, len(values))
	for name, value := range values {
		if value == nil {
			return nil, fmt.Errorf("%s: %s.%s: missing value", path, section, name)
		}
		out[name] = *value
	}
	return out, nil
}
