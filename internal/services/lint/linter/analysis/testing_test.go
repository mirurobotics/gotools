package analysis

import (
	"go/parser"
	"slices"
	"testing"
)

func TestIsTestingType(t *testing.T) {
	tests := []struct {
		expr string
		pkg  string
		want bool
	}{
		{"*testing.T", "testing", true},
		{"*testing.B", "testing", true},
		{"*testing.F", "testing", true},
		{"*testing.M", "testing", true},
		{"*testing.PB", "testing", false},
		{"testing.TB", "testing", true},
		{"*tst.T", "tst", true},
		{"testing.T", "testing", false},
		{"*testing.TB", "testing", false},
		{"*testing.Cover", "testing", false},
		{"*other.T", "testing", false},
		{"*testing.T", "", false},
		{"*[]int", "testing", false},
		{"f().T", "testing", false},
	}
	for _, tc := range tests {
		parsed, err := parser.ParseExpr(tc.expr)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.expr, err)
		}
		if got := IsTestingType(parsed, tc.pkg); got != tc.want {
			t.Errorf("IsTestingType(%q, %q) = %v, want %v",
				tc.expr, tc.pkg, got, tc.want)
		}
	}
}

func TestIsTestingHandle(t *testing.T) {
	tests := []struct {
		expr string
		want bool
	}{
		{"*testing.T", true},
		{"*testing.B", true},
		{"*testing.F", true},
		{"testing.TB", true},
		{"*testing.M", false},
		{"*testing.PB", false},
		{"testing.T", false},
	}
	for _, tc := range tests {
		parsed, err := parser.ParseExpr(tc.expr)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.expr, err)
		}
		if got := IsTestingHandle(parsed, "testing"); got != tc.want {
			t.Errorf("IsTestingHandle(%q) = %v, want %v", tc.expr, got, tc.want)
		}
	}
}

func TestIsTestingIface(t *testing.T) {
	tests := []struct {
		expr string
		want bool
	}{
		{"TestingI", true},
		{"assert.TestingI", true},
		{"*TestingI", false},
		{"TestingI[int]", false},
		{"pkg.TestingIface", false},
		{"OtherI", false},
		{"f().TestingI", false},
	}
	for _, tc := range tests {
		parsed, err := parser.ParseExpr(tc.expr)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.expr, err)
		}
		if got := IsTestingIface(parsed); got != tc.want {
			t.Errorf("IsTestingIface(%q) = %v, want %v", tc.expr, got, tc.want)
		}
	}
}

func TestTestingPkgName_Imported(t *testing.T) {
	file := parseTestFile(t, `package foo; import "testing"`)
	if got := TestingPkgName(file); got != "testing" {
		t.Errorf("got %q, want %q", got, "testing")
	}
}

func TestTestingPkgName_Aliased(t *testing.T) {
	file := parseTestFile(t, `package foo; import tst "testing"`)
	if got := TestingPkgName(file); got != "tst" {
		t.Errorf("got %q, want %q", got, "tst")
	}
}

func TestTestingPkgName_NotImported(t *testing.T) {
	file := parseTestFile(t, `package foo; import "fmt"`)
	if got := TestingPkgName(file); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestTestingHandleSelectors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "no testing import",
			src:  `package foo; func f(t *testing.T) { t.Skip() }`,
			want: nil,
		},
		{
			name: "no testing handle",
			src:  `package foo; import "testing"; func f(m *testing.M) { m.Skip() }`,
			want: nil,
		},
		{
			name: "methods on handles",
			src: `package foo; import "testing"
func f(t *testing.T, b *testing.B) { t.Skip(); b.SkipNow(); t.Log() }`,
			want: []string{"Skip", "SkipNow"},
		},
		{
			name: "aliased testing import",
			src:  `package foo; import tst "testing"; func f(t *tst.T) { t.Skip() }`,
			want: []string{"Skip"},
		},
		{
			name: "parenthesized handle",
			src: `package foo; import "testing"
func f(t *testing.T) { (t).Skip(); (*t).SkipNow() }`,
			want: []string{"Skip", "SkipNow"},
		},
		{
			name: "handle held on a struct field",
			src: `package foo; import "testing"
type s struct{ t *testing.T }
func (x s) f() { x.t.Skip() }`,
			want: []string{"Skip"},
		},
		{
			name: "handle name from another func",
			src: `package foo; import "testing"
func f(d *testing.T) {}
func g(d D) { d.Skip() }`,
			want: nil,
		},
		{
			name: "handle field name on a bare identifier",
			src: `package foo; import "testing"
type s struct{ d *testing.T }
func g(d D) { d.Skip() }`,
			want: nil,
		},
		{
			name: "param of a func-typed field",
			src: `package foo; import "testing"
type s struct{ check func(d *testing.T) }
func g(x X) { x.d.Skip() }`,
			want: nil,
		},
		{
			name: "dereferenced handle field",
			src: `package foo; import "testing"
type s struct{ t *testing.T }
func (x s) f() { (*x.t).Skip() }`,
			want: []string{"Skip"},
		},
		{
			name: "handle field of a struct in another file",
			src: `package foo; import "testing"
func TestF(t *testing.T) { fix.t.Skip() }`,
			want: []string{"Skip"},
		},
		{
			name: "package-level var from another file",
			src: `package foo; import "testing"
func TestF(d *testing.T) {}
func g() { d.Skip() }`,
			want: nil,
		},
		{
			name: "closure param that shadows a handle",
			src: `package foo; import "testing"
func f(t *testing.T) { func(t D) { t.Skip() }(nil) }`,
			want: nil,
		},
		{
			name: "handle used in a closure",
			src: `package foo; import "testing"
func f(t *testing.T) { func() { t.Skip() }() }`,
			want: []string{"Skip"},
		},
		{
			name: "handle param of a package-level func literal",
			src: `package foo; import "testing"
var f = func(t *testing.T) { t.Skip() }`,
			want: []string{"Skip"},
		},
		{
			name: "receivers that are not handles",
			src: `package foo; import "testing"
func f(t *testing.T, d D) { d.Skip(); g().Skip() }`,
			want: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			file := parseTestFile(t, tc.src)
			var got []string
			for _, sel := range TestingHandleSelectors(file, "Skip", "SkipNow") {
				got = append(got, sel.Sel.Name)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
