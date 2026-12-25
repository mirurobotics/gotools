package deps

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestRunUpdate_RunsGo(t *testing.T) {
	testutil.FakeTool(t, "go", "echo \"go $*\"\n")
	var out bytes.Buffer
	if err := RunUpdate(&out, io.Discard); err != nil {
		t.Fatal(err)
	}
	testutil.AssertInOrder(
		t, out.String(), "go get -u ./...", "go mod tidy", "go mod verify",
	)
}

func TestRunUpdate_Success(t *testing.T) {
	var out, errW bytes.Buffer
	run := runner{exec: fakeExec(nil)}

	err := run.runUpdate(&out, &errW)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	labels := []string{
		"Updating dependencies...",
		"Tidying up dependencies...",
		"Verifying dependencies...",
	}
	for _, label := range labels {
		if !strings.Contains(out.String(), label) {
			t.Errorf("output missing label %q: %s", label, out.String())
		}
	}
}

func TestRunUpdate_FirstStepFails(t *testing.T) {
	var out, errW bytes.Buffer
	run := runner{exec: fakeExecFailAt(1)}

	err := run.runUpdate(&out, &errW)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Updating dependencies...") {
		t.Errorf("error should contain first step label: %v", err)
	}
	if !strings.Contains(err.Error(), "step 1 failed") {
		t.Errorf("error should wrap cause: %v", err)
	}
}

func TestRunUpdate_MiddleStepFails(t *testing.T) {
	var out, errW bytes.Buffer
	run := runner{exec: fakeExecFailAt(2)}

	err := run.runUpdate(&out, &errW)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(out.String(), "Updating dependencies...") {
		t.Errorf("first step label missing from output: %s", out.String())
	}

	if !strings.Contains(err.Error(), "Tidying up dependencies...") {
		t.Errorf("error should contain second step label: %v", err)
	}
	if !strings.Contains(err.Error(), "step 2 failed") {
		t.Errorf("error should wrap cause: %v", err)
	}

	if strings.Contains(out.String(), "Verifying dependencies...") {
		t.Error("third step should not have run")
	}
}

func fakeExecFailAt(failAt int) func(io.Writer, io.Writer, ...string) error {
	call := 0
	return func(io.Writer, io.Writer, ...string) error {
		call++
		if call == failAt {
			return fmt.Errorf("step %d failed", failAt)
		}
		return nil
	}
}

func TestRunUpdate_NilWriters(t *testing.T) {
	run := runner{exec: fakeExec(nil)}

	err := run.runUpdate(nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func fakeExec(err error) func(io.Writer, io.Writer, ...string) error {
	return func(io.Writer, io.Writer, ...string) error { return err }
}
