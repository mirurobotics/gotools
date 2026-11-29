package gocover

import (
	"bytes"
	"fmt"
	"io"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestProgress_WriteHeader(t *testing.T) {
	var buf bytes.Buffer
	Progress{Table: testTable()}.WriteHeader(&buf, 12)
	want := fmt.Sprintf(
		"Running 12 packages with parallelism=%d; progress:\n"+
			"COUNT    STATUS  PACKAGE\n"+
			"-------  ------  -------\n",
		runtime.GOMAXPROCS(0),
	)
	if buf.String() != want {
		t.Errorf("got:\n%q\nwant:\n%q", buf.String(), want)
	}
}

func TestProgress_Rest(t *testing.T) {
	if got := (Progress{Table: testTable()}).Rest("a\nb\n"); got != "b\n" {
		t.Errorf("Rest = %q", got)
	}
}

func testTable() Table {
	return Table{
		Format: "%-6s  %s\n",
		Names:  []string{"STATUS", "PACKAGE"},
		Dashes: []string{"------", "-------"},
	}
}

func TestRunEach(t *testing.T) {
	var buf bytes.Buffer
	row := func(val int) string { return fmt.Sprintf("PASS  pkg%d\nmore\n", val/10) }
	got := RunEach(&buf, 12, func(i int) int { return i * 10 }, row)
	if len(got) != 12 {
		t.Fatalf("got %d results, want 12", len(got))
	}
	for i, val := range got {
		if val != i*10 {
			t.Fatalf("results = %v", got)
		}
	}
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	sort.Strings(lines)
	want := make([]string, 0, 12)
	for i := range 12 {
		want = append(want, fmt.Sprintf("[%2d/12]  PASS  pkg%d", i+1, i))
	}
	sort.Strings(want)
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("progress lines = %q, want %q", lines, want)
	}
}

func TestRunEach_LimitsConcurrency(t *testing.T) {
	var peak atomic.Int32
	row := func(int) string { return "\n" }
	runEach(io.Discard, 12, 2, trackedRun(&peak), row)
	if maxSeen := peak.Load(); maxSeen != 2 {
		t.Errorf("%d calls ran at once, want 2", maxSeen)
	}
}

func trackedRun(peak *atomic.Int32) func(int) int {
	var inFlight atomic.Int32
	return func(i int) int {
		cur := inFlight.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		deadline := time.Now().Add(time.Second)
		for i < 2 && peak.Load() < 2 && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		inFlight.Add(-1)
		return i * 10
	}
}
