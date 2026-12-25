package linttest

import (
	"testing"

	"github.com/mirurobotics/gotools/internal/services/lint/linter/analysis"
	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestParse(t *testing.T) {
	parsed := Parse(t, "foo.go", "package foo\n")
	if got := parsed.File.Name.Name; got != "foo" {
		t.Errorf("package name = %q, want %q", got, "foo")
	}

	recorder := &testutil.RecordingTB{TB: t, Failures: 0}
	Parse(recorder, "foo.go", "not go")
	if recorder.Failures != 1 {
		t.Errorf("invalid source: failures = %d, want 1", recorder.Failures)
	}
}

func TestAssertCount(t *testing.T) {
	diags := []analysis.Diagnostic{{File: "foo.go", Line: 3, Message: "bad"}}
	tests := []struct {
		name         string
		diags        []analysis.Diagnostic
		wantN        int
		wantMsg      string
		wantFailures int
	}{
		{"match", diags, 1, "bad", 0},
		{"any message", diags, 1, "", 0},
		{"wrong count", diags, 0, "", 1},
		{"wrong message", diags, 1, "good", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &testutil.RecordingTB{TB: t, Failures: 0}
			AssertCount(recorder, tc.diags, tc.wantN, tc.wantMsg)
			if recorder.Failures != tc.wantFailures {
				t.Errorf("failures = %d, want %d", recorder.Failures, tc.wantFailures)
			}
		})
	}
}

func TestAssertLines(t *testing.T) {
	diags := []analysis.Diagnostic{{File: "foo.go", Line: 3, Message: "bad"}}
	tests := []struct {
		name         string
		diags        []analysis.Diagnostic
		wantLines    []int
		wantMsg      string
		wantFailures int
	}{
		{"match", diags, []int{3}, "bad", 0},
		{"any message", diags, []int{3}, "", 0},
		{"wrong count", nil, []int{3}, "", 1},
		{"wrong line and message", diags, []int{4}, "good", 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &testutil.RecordingTB{TB: t, Failures: 0}
			AssertLines(recorder, tc.diags, tc.wantLines, tc.wantMsg)
			if recorder.Failures != tc.wantFailures {
				t.Errorf("failures = %d, want %d", recorder.Failures, tc.wantFailures)
			}
		})
	}
}
