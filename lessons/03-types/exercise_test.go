//go:build exercise

package main

import (
	"go/types"
	"reflect"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestExercise03(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatal(err)
	}
	scope := pkg.Types.Scope()
	counter := scope.Lookup("Counter").Type()
	intT := types.Typ[types.Int]
	point := scope.Lookup("Point").Type()
	rect := scope.Lookup("Rect").Type()

	if !sameUnderlying(counter, intT) {
		t.Error("sameUnderlying(Counter, int) = false, want true")
	}
	if sameUnderlying(point, rect) {
		t.Error("sameUnderlying(Point, Rect) = true, want false")
	}
	if !convertibleBothWays(counter, intT) {
		t.Error("convertibleBothWays(Counter, int) = false, want true")
	}
	if convertibleBothWays(point, rect) {
		t.Error("convertibleBothWays(Point, Rect) = true, want false")
	}

	if got, want := fieldNames(point), []string{"X", "Y"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fieldNames(Point) = %v, want %v", got, want)
	}
	wantRect := []string{"Point", "Width", "Height", "label"}
	if got := fieldNames(rect); !reflect.DeepEqual(got, wantRect) {
		t.Errorf("fieldNames(Rect) = %v, want %v", got, wantRect)
	}
	if got := fieldNames(counter); len(got) != 0 {
		t.Errorf("fieldNames(Counter) = %v, want none", got)
	}

	coord := scope.Lookup("Coordinate").Type()
	if got := aliasTarget(coord); got == nil || !types.Identical(got, point) {
		t.Errorf("aliasTarget(Coordinate) = %v, want the same type as Point", got)
	}
	label := scope.Lookup("Label").Type()
	if got := aliasTarget(label); got == nil || !types.Identical(got, types.Typ[types.String]) {
		t.Errorf("aliasTarget(Label) = %v, want the same type as string", got)
	}
	if got := aliasTarget(point); got != nil {
		t.Errorf("aliasTarget(Point) = %v, want nil (not an alias)", got)
	}
}
