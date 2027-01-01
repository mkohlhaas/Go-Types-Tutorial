//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"testing"
)

func checkSnippet(t *testing.T, src string) ([]*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "snippet.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	if _, err := (&types.Config{}).Check("main", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	return []*ast.File{file}, info
}

func TestExercise07(t *testing.T) {
	files, info := checkSnippet(t, src)
	file := files[0]

	wantCounts := map[types.SelectionKind]int{
		types.FieldVal:   1,
		types.MethodVal:  5,
		types.MethodExpr: 2,
	}
	if got := countSelectionKinds(info, file); !reflect.DeepEqual(got, wantCounts) {
		t.Errorf("countSelectionKinds(src) = %v, want %v", got, wantCounts)
	}
	if !hasPromoted(info, file) {
		t.Error("hasPromoted(src) = false, want true (o.X, o.M, Outer.M are promoted)")
	}

	const plain = `package main

type T struct{}

func (T) M() {}

func f(t T) { t.M() }
`
	files, info = checkSnippet(t, plain)
	if hasPromoted(info, files[0]) {
		t.Error("hasPromoted(plain) = true, want false")
	}
}
