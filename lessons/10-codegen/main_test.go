package main

import (
	"bytes"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestGenerateMatchesCommittedFile(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatalf("load.Sample: %v", err)
	}
	src, n, err := generate(pkg)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if n != 2 {
		t.Errorf("generated %d types, want 2", n)
	}

	for _, want := range []string{
		"func (x Project) String() string",
		"func (x Sprint) String() string",
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("generated code missing %q", want)
		}
	}

	committed, err := os.ReadFile(filepath.Join(load.SampleDir(), "zz_generated_string.go"))
	if err != nil {
		t.Fatalf("reading committed file: %v", err)
	}
	if !bytes.Equal(src, committed) {
		t.Error("sample/zz_generated_string.go is stale; run make generate")
	}
}

func TestFieldFormat(t *testing.T) {
	myString := types.NewNamed(
		types.NewTypeName(token.NoPos, types.NewPackage("example.com/x", "x"), "MyString", nil),
		types.Typ[types.String], nil)

	cases := []struct {
		name string
		typ  types.Type
		want string // arg
		verb string
	}{
		{"string", types.Typ[types.String], "x.F", "%q"},
		{"named string", myString, "x.F", "%q"},
		{"int", types.Typ[types.Int], "x.F", "%v"},
		{"slice", types.NewSlice(types.Typ[types.String]), "formatSlice(x.F)", "%s"},
		{"pointer", types.NewPointer(types.Typ[types.Int]), "formatPtr(x.F)", "%s"},
		{"interface", types.NewInterfaceType(nil, nil), "x.F", "%v"},
		{"struct", types.NewStruct(nil, nil), "x.F", "%v"},
	}
	for _, tc := range cases {
		arg, verb := fieldFormat("x.F", tc.typ)
		if arg != tc.want || verb != tc.verb {
			t.Errorf("%s: fieldFormat = (%q, %q), want (%q, %q)",
				tc.name, arg, verb, tc.want, tc.verb)
		}
	}
}

func TestHasMarker(t *testing.T) {
	doc := func(lines ...string) *ast.CommentGroup {
		g := &ast.CommentGroup{}
		for _, l := range lines {
			g.List = append(g.List, &ast.Comment{Text: l})
		}
		return g
	}
	cases := []struct {
		name string
		doc  *ast.CommentGroup
		want bool
	}{
		{"nil", nil, false},
		{"directive", doc("//gotypes:generate"), true},
		{"spaced", doc("// gotypes:generate"), true},
		{"prose", doc("// Project is a project."), false},
		{"extra text", doc("//gotypes:generate all fields"), false},
		{"block comment", doc("/* gotypes:generate */"), false},
	}
	for _, tc := range cases {
		if got := hasMarker(tc.doc); got != tc.want {
			t.Errorf("%s: hasMarker = %v, want %v", tc.name, got, tc.want)
		}
	}
}
