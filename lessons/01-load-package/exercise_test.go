//go:build exercise

package main

import (
	"reflect"
	"slices"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestExercise01(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatal(err)
	}

	wantImports := []string{"fmt", "io", "strings"}
	if got := importPaths(pkg); !reflect.DeepEqual(got, wantImports) {
		t.Errorf("importPaths() = %v, want %v", got, wantImports)
	}

	names := scopeNames(pkg)
	if !slices.IsSorted(names) {
		t.Errorf("scopeNames() not sorted: %v", names)
	}
	for _, want := range []string{"Pi", "Point", "Rect", "Shape", "Stack", "Project"} {
		if !slices.Contains(names, want) {
			t.Errorf("scopeNames() missing %q", want)
		}
	}
}
