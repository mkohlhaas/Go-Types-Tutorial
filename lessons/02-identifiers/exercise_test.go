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

func TestExercise02(t *testing.T) {
	const src = `package p

var X = 1

func F() int { return X + X }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: make(map[*ast.Ident]types.Object),
		Uses: make(map[*ast.Ident]types.Object),
	}
	if _, err := (&types.Config{}).Check("example.com/p", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}

	wantDefs := []string{"X", "F"}
	if got := defNames(info, file); !reflect.DeepEqual(got, wantDefs) {
		t.Errorf("defNames() = %v, want %v", got, wantDefs)
	}
	if got := useCount(info, file, "X"); got != 2 {
		t.Errorf("useCount(X) = %d, want 2", got)
	}
	if got := useCount(info, file, "F"); got != 0 {
		t.Errorf("useCount(F) = %d, want 0", got)
	}
}
