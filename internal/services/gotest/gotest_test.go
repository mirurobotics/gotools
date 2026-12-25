package gotest

import (
	"bytes"
	"io"
	"reflect"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestRun(t *testing.T) {
	testutil.FakeTool(t, "go", "echo \"$*\"\n")
	var out bytes.Buffer
	err := Run(Opts{ExtraArgs: []string{"--", "-v"}, Out: &out, Err: io.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "test ./... -v\n" {
		t.Errorf("ran %q, want %q", got, "test ./... -v\n")
	}
}

func TestRun_TestsFail(t *testing.T) {
	testutil.FakeTool(t, "go", "exit 1\n")
	//nolint:exhaustruct // nil writers fall back to the standard streams
	if err := Run(Opts{}); err == nil {
		t.Error("expected error")
	}
}

func TestBuildArgs(t *testing.T) {
	tests := []struct {
		name  string
		extra []string
		want  []string
	}{
		{
			"strips leading --",
			[]string{"--", "-v", "-count=1"},
			[]string{"test", "./...", "-v", "-count=1"},
		},
		{
			"passes through without --",
			[]string{"-v", "-run=TestFoo"},
			[]string{"test", "./...", "-v", "-run=TestFoo"},
		},
		{"empty extra args", nil, []string{"test", "./..."}},
		{"-- only", []string{"--"}, []string{"test", "./..."}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildArgs(tc.extra)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("buildArgs(%v) = %v, want %v", tc.extra, got, tc.want)
			}
		})
	}
}
