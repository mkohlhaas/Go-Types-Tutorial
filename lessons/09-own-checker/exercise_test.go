//go:build exercise

package main

import (
	"go/types"
	"reflect"
	"testing"
)

func TestExercise09(t *testing.T) {
	const good = `package demo

var Trimmed = 1
`
	pkg, info, err := checkSource(good)
	if err != nil {
		t.Fatalf("checkSource(good): %v", err)
	}
	if pkg == nil || info == nil {
		t.Fatal("checkSource(good) returned nil package or info")
	}
	if !pkg.Complete() {
		t.Error("pkg.Complete() = false, want true")
	}
	found := false
	for _, obj := range info.Defs {
		if c, ok := obj.(*types.Var); ok && c.Name() == "Trimmed" {
			found = true
		}
	}
	if !found {
		t.Error("info.Defs missing var Trimmed")
	}

	const withImports = `package demo

import (
	"fmt"
	"strings"
)

var Trimmed = strings.TrimSpace(fmt.Sprint("x"))
`
	paths, err := requestedImports(withImports)
	if err != nil {
		t.Fatalf("requestedImports(withImports): %v", err)
	}
	if want := []string{"fmt", "strings"}; !reflect.DeepEqual(paths, want) {
		t.Errorf("requestedImports(withImports) = %v, want %v", paths, want)
	}

	const bad = `package demo

var Count int = "not a number"
`
	pkg, info, err = checkSource(bad)
	if err == nil {
		t.Error("checkSource(bad) returned nil error, want type error")
	}
	if pkg == nil || info == nil {
		t.Fatal("checkSource(bad) returned nil package or info")
	}
	found = false
	for _, obj := range info.Defs {
		if v, ok := obj.(*types.Var); ok && v.Name() == "Count" {
			found = true
		}
	}
	if !found {
		t.Error("partial info.Defs missing var Count")
	}
}
