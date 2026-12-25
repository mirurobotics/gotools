package gocover

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mirurobotics/gotools/internal/services/cmdutil"
)

// RelPkg computes a module-relative package path.
func RelPkg(pkg, module string) string {
	rel := strings.TrimPrefix(pkg, module+"/")
	if rel == pkg {
		return "."
	}
	return rel
}

// GoModule returns the current module name.
func GoModule() (string, error) {
	out, err := ExecOutput(nil, "go", "list", "-m")
	if err != nil {
		return "", fmt.Errorf("go list -m: %w", err)
	}
	return strings.TrimSpace(out), nil
}

// GoListPackages lists packages matching a pattern.
func GoListPackages(pattern string) ([]string, error) {
	out, err := ExecOutput(nil, "go", "list", pattern)
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", pattern, err)
	}
	return NonEmptyLines(out), nil
}

// GoListTestPackages lists packages matching pattern that contain tests.
func GoListTestPackages(pattern string) ([]string, error) {
	out, err := ExecOutput(
		nil, "go", "list", "-f",
		"{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}",
		pattern,
	)
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", pattern, err)
	}
	return NonEmptyLines(out), nil
}

// NonEmptyLines splits a string into non-empty, trimmed lines.
func NonEmptyLines(text string) []string {
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

type Threshold struct {
	Percent  float64
	Explicit bool
}

// GetThreshold reads the .covgate threshold, or the default when the file is missing.
func GetThreshold(pkgDir string, defaultThreshold float64) (Threshold, error) {
	percent, err := LookupThreshold(pkgDir)
	if errors.Is(err, fs.ErrNotExist) {
		return Threshold{Percent: defaultThreshold, Explicit: false}, nil
	}
	if err != nil {
		return Threshold{}, err
	}
	return Threshold{Percent: percent, Explicit: true}, nil
}

// LookupThreshold reads the coverage threshold from a .covgate file.
func LookupThreshold(pkgDir string) (float64, error) {
	covFile := filepath.Join(pkgDir, ".covgate")
	//nolint:gosec // G304: trusted file path
	data, err := os.ReadFile(covFile)
	if err != nil {
		return 0, err
	}
	line := strings.TrimSpace(strings.Split(string(data), "\n")[0])
	val, err := strconv.ParseFloat(line, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", covFile, err)
	}
	isInRange := val >= 0 && val <= 100
	if !isInRange {
		return 0, fmt.Errorf("parse %s: %v is not between 0 and 100", covFile, val)
	}
	return val, nil
}

// BuildTestPaths returns the test package paths for a source package.
func BuildTestPaths(pkg, relPkg, srcPrefix, testDir string) []string {
	paths := []string{pkg}
	if testDir == "" || srcPrefix == "" {
		return paths
	}
	testSub := strings.TrimPrefix(relPkg, srcPrefix+"/")
	if testSub == relPkg {
		return paths
	}
	extPath := filepath.Join(testDir, testSub)
	info, err := os.Stat(extPath)
	if err == nil && info.IsDir() {
		paths = append(paths, "./"+extPath)
	}
	return paths
}

type Measurement struct {
	Coverage      float64
	HasStatements bool
	Output        []byte
}

// Measure runs tests for pkg with coverage and returns the percentage and output.
func Measure(pkg string, testPaths []string) (Measurement, error) {
	return MeasureWithEnv(pkg, testPaths, nil)
}

// MeasureWithEnv is Measure with extraEnv appended to the test environment.
func MeasureWithEnv(
	pkg string, testPaths []string, extraEnv []string,
) (Measurement, error) {
	tmpFile, err := os.CreateTemp("", "miru-coverage-*.out")
	if err != nil {
		return Measurement{}, fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	_ = tmpFile.Close()
	defer func() { _ = os.Remove(tmpPath) }()

	args := make([]string, 0, 3+len(testPaths))
	args = append(args, "test", "-coverprofile="+tmpPath, "-coverpkg="+pkg)
	args = append(args, testPaths...)

	testCmd := cmdutil.GoCommand(args...)
	if len(extraEnv) > 0 {
		testCmd.Env = append(testCmd.Env, extraEnv...)
	}
	output, testErr := testCmd.CombinedOutput()
	measured := Measurement{Coverage: 0, HasStatements: false, Output: output}
	if testErr != nil {
		return measured, testErr
	}

	measured.HasStatements, err = dropGenerated(tmpPath, pkg)
	if err != nil {
		return measured, fmt.Errorf("drop generated files: %w", err)
	}
	coverage, coverErr := ExtractCoverage(tmpPath)
	if coverErr != nil {
		return measured, fmt.Errorf("extract coverage: %w", coverErr)
	}
	measured.Coverage = coverage
	return measured, nil
}

// ExtractCoverage parses the total coverage percentage from a Go coverage profile.
func ExtractCoverage(coverFile string) (float64, error) {
	if _, err := os.Stat(coverFile); err != nil {
		return 0, fmt.Errorf("coverage file: %w", err)
	}
	out, err := ExecOutput(nil, "go", "tool", "cover", "-func="+coverFile)
	if err != nil {
		return 0, fmt.Errorf("go tool cover: %w", err)
	}
	val, err := ParseCoverageOutput(out)
	if err != nil {
		return 0, fmt.Errorf("parse coverage output: %w", err)
	}
	return val, nil
}

// ExecOutput runs a command with GOWORK=off and returns its stdout.
func ExecOutput(errW io.Writer, name string, args ...string) (string, error) {
	if errW == nil {
		errW = os.Stderr
	}
	//nolint:gosec,noctx // G204: trusted subprocess
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = errW
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// ParseCoverageOutput extracts total coverage from "go tool cover -func" output.
func ParseCoverageOutput(text string) (float64, error) {
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "total:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		pct := strings.TrimSuffix(fields[len(fields)-1], "%")
		val, err := strconv.ParseFloat(pct, 64)
		if err == nil {
			return val, nil
		}
	}
	return 0, fmt.Errorf("no total coverage line found in output")
}

// RunTests runs go test on the given paths without coverage instrumentation.
func RunTests(paths []string) ([]byte, error) {
	args := make([]string, 0, 1+len(paths))
	args = append(args, "test")
	args = append(args, paths...)
	return cmdutil.GoCommand(args...).CombinedOutput()
}
