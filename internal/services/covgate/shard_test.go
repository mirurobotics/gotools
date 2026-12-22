package covgate

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/mirurobotics/gotools/internal/testutil"
)

func TestShard_Pick(t *testing.T) {
	tests := []struct {
		name  string
		shard string
		want  []string
	}{
		{"empty runs everything", "", []string{"a", "b", "c", "d", "e"}},
		{"single shard runs everything", "1/1", []string{"a", "b", "c", "d", "e"}},
		{"first of two", "1/2", []string{"a", "c", "e"}},
		{"second of two", "2/2", []string{"b", "d"}},
		{"more shards than packages", "6/6", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			share, err := parseShard(tc.shard)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			items := buildWorkItems([]string{"a", "b", "c"}, []string{"d", "e"})
			var got []string
			for _, item := range share.pick(items) {
				got = append(got, item.pkg)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("packages = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseShard_Invalid(t *testing.T) {
	for _, text := range []string{"1", "a/2", "1/b", "0/2", "3/2", "1/0", "1/2/3"} {
		t.Run(text, func(t *testing.T) {
			_, err := parseShard(text)
			if err == nil || !strings.Contains(err.Error(), "invalid shard") {
				t.Errorf("error = %v, want invalid shard", err)
			}
		})
	}
}

func TestRun_Shard(t *testing.T) {
	testutil.MakePkgDirs(t, "pkg/a", "pkg/b")
	//nolint:exhaustruct // test uses partial initialization
	job := runner{
		goModule: func() (string, error) { return modName, nil },
		goListPackages: func(string) ([]string, error) {
			return []string{modName + "/pkg/a", modName + "/pkg/b"}, nil
		},
		measure: fakeMeasure(90.0),
		table:   table(),
	}

	t.Run("runs only its packages", func(t *testing.T) {
		var buf bytes.Buffer
		//nolint:exhaustruct // test uses partial initialization
		err := job.run(Opts{Out: &buf, DefaultThreshold: 80.0, Shard: "2/2"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		testutil.AssertRowsOnce(t, buf.String(), "pkg/b")
		if strings.Contains(buf.String(), "pkg/a") {
			t.Errorf("shard 2/2 ran pkg/a:\n%s", buf.String())
		}
	})

	t.Run("rejects a bad shard", func(t *testing.T) {
		//nolint:exhaustruct // test uses partial initialization
		err := job.run(Opts{Out: &bytes.Buffer{}, DefaultThreshold: 80.0, Shard: "3/2"})
		if err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestRun_Shard_OrphanTests(t *testing.T) {
	testutil.MakePkgDir(t, "internal/foo")
	job := orphanRunner(func([]string) ([]byte, error) { return nil, nil })

	var buf bytes.Buffer
	for _, text := range []string{"1/2", "2/2"} {
		//nolint:exhaustruct // test uses partial initialization
		err := job.run(Opts{
			Out:              &buf,
			DefaultThreshold: 80.0,
			SrcPrefix:        "internal",
			TestDir:          "./tests",
			Shard:            text,
		})
		if err != nil {
			t.Fatalf("shard %s: unexpected error: %v", text, err)
		}
	}

	testutil.AssertRowsOnce(t, buf.String(), "internal/foo", "tests/bar")
	if strings.Contains(buf.String(), "tests/foo") {
		t.Errorf("claimed test package ran as an orphan:\n%s", buf.String())
	}
}
