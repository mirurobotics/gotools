package linter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateExclusions_Empty(t *testing.T) {
	err := ValidateExclusions(nil)
	if err != nil {
		t.Errorf("expected nil error for empty exclusions, got %v", err)
	}
}

func TestValidateExclusions_ValidRules(t *testing.T) {
	err := ValidateExclusions(map[Rule]bool{RuleLineLen: true, RulePkgName: true})
	if err != nil {
		t.Errorf("expected nil error for valid rules, got %v", err)
	}
}

func TestValidateExclusions_InvalidRule(t *testing.T) {
	err := ValidateExclusions(map[Rule]bool{RuleLineLen: true, Rule("typo"): true})
	if err == nil {
		t.Fatal("expected error for invalid rule")
	}
	if !strings.Contains(err.Error(), "typo") {
		t.Errorf("error should mention the bad rule name, got: %v", err)
	}
}

func TestRun_ExcludeFilter_SkipPkgNameAndImports(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/bad.go", `package my_pkg

import (
	"strings"
	"os"
)

func f() { _ = strings.ToUpper(os.Getenv("X")) }
`)
	cfg := cfgExcluding(RulePkgName, RuleImports)
	got, err := Run(dir, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.Diags != 0 {
		const msg = "expected 0 diagnostics with pkgname+imports excluded, got %d"
		t.Errorf(msg, got.Diags)
	}
}

func TestRun_ExcludeFilter_SkipImports(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/bad.go", `package my_pkg

import (
	"strings"
	"os"
)

func f() { _ = strings.ToUpper(os.Getenv("X")) }
`)
	cfg := cfgExcluding(RuleImports)
	got, err := Run(dir, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.Diags != 1 {
		t.Errorf("expected 1 diagnostic (pkgname only), got %d", got.Diags)
	}
}

func TestRun_ExcludeFilter_FixExcludePkgName(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/bad.go", `package my_pkg

import (
	"strings"
	"os"
)

func f() { _ = strings.ToUpper(os.Getenv("X")) }
`)
	cfg := cfgExcluding(RulePkgName)
	got, err := Run(dir, true, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.Diags != 0 {
		t.Errorf("expected 0 diagnostics (pkgname excluded), got %d", got.Diags)
	}
	if got.FilesFixed != 1 {
		t.Errorf("expected 1 fixed (imports), got %d", got.FilesFixed)
	}

	//nolint:gosec // test helper reading test fixtures
	content, _ := os.ReadFile(dir + "/bad.go")
	if !strings.Contains(string(content), "package my_pkg") {
		t.Error("package name should not have changed")
	}
}

func TestRun_ExcludeFilter_SkipFileLen(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "big.go"),
		"package foo\n\nconst a = 1\nconst b = 2\nconst c = 3\n")

	cfg := defaultCfg()
	cfg.MaxFileLen = 3
	cfg.Exclude = map[Rule]bool{RuleFileLen: true}
	if err := ValidateExclusions(cfg.Exclude); err != nil {
		t.Fatal(err)
	}
	got, err := Run(dir, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.Diags != 0 {
		t.Fatalf("expected 0 diagnostics with filelen excluded, got %d", got.Diags)
	}
}

func TestRun_ExcludeFilter_PerRule(t *testing.T) {
	panicSrc := "package foo\n\nfunc f() { panic(\"boom\") }\n"
	mapSrc := "package foo\n\ntype index map[string]int\n"
	tests := []struct {
		name      string
		src       string
		cfg       Config
		wantDiags int
	}{
		{"genericname included", "package utils\n", defaultCfg(), 1},
		{"genericname excluded", "package utils\n", cfgExcluding(RuleGenericName), 0},
		{"nopanic included", panicSrc, defaultCfg(), 1},
		{"nopanic excluded", panicSrc, cfgExcluding(RuleNoPanic), 0},
		{"mapkey included", mapSrc, defaultCfg(), 1},
		{"mapkey excluded", mapSrc, cfgExcluding(RuleMapKey), 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "hash.go"), tc.src)
			if err := ValidateExclusions(tc.cfg.Exclude); err != nil {
				t.Fatal(err)
			}
			got, err := Run(dir, false, tc.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if got.Diags != tc.wantDiags {
				t.Errorf("Diags = %d, want %d", got.Diags, tc.wantDiags)
			}
		})
	}
}
