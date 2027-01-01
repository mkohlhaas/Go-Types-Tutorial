package load_test

import (
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestKind(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatalf("load.Sample: %v", err)
	}
	scope := pkg.Types.Scope()
	rect := scope.Lookup("Rect").Type().Underlying().(*types.Struct)

	cases := []struct {
		obj  types.Object
		want string
	}{
		{scope.Lookup("Pi"), "const"},
		{scope.Lookup("Draw"), "func"},
		{scope.Lookup("Origin"), "var"},
		{scope.Lookup("Point"), "type"},
		{rect.Field(0), "field"},
		{types.NewPkgName(token.NoPos, pkg.Types, "fmt", pkg.Imports["fmt"].Types), "package"},
		{types.Universe.Lookup("len"), "builtin"},
		{types.Universe.Lookup("nil"), "nil"},
		{types.NewLabel(token.NoPos, pkg.Types, "loop"), "label"},
	}
	for _, tc := range cases {
		if got := load.Kind(tc.obj); got != tc.want {
			t.Errorf("Kind(%s) = %q, want %q", tc.obj.Name(), got, tc.want)
		}
	}
}

func TestRel(t *testing.T) {
	home := types.NewPackage("example.com/home", "home")
	other := types.NewPackage("example.com/other", "other")
	q := load.Rel(home)

	if got := q(home); got != "" {
		t.Errorf("qualifier(home) = %q, want empty", got)
	}
	if got := q(other); got != "other" {
		t.Errorf("qualifier(other) = %q, want %q", got, "other")
	}
	if got := q(nil); got != "" {
		t.Errorf("qualifier(nil) = %q, want empty", got)
	}
}

func TestRootAndSampleDir(t *testing.T) {
	root := load.Root()
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("Root() = %q, expected a directory containing go.mod: %v", root, err)
	}
	if want := filepath.Join(root, "sample"); load.SampleDir() != want {
		t.Errorf("SampleDir() = %q, want %q", load.SampleDir(), want)
	}
	if _, err := os.Stat(load.SampleDir()); err != nil {
		t.Errorf("SampleDir() does not exist: %v", err)
	}
}

func TestSample(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatalf("load.Sample: %v", err)
	}
	if pkg.PkgPath != "gotypes-tutorial/sample" {
		t.Errorf("PkgPath = %q, want %q", pkg.PkgPath, "gotypes-tutorial/sample")
	}
	if pkg.Types == nil || pkg.TypesInfo == nil {
		t.Error("expected type information to be populated")
	}
	if len(pkg.Syntax) == 0 {
		t.Error("expected parsed syntax files")
	}
}
