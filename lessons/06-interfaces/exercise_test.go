//go:build exercise

package main

import (
	"go/types"
	"reflect"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestExercise06(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatal(err)
	}
	scope := pkg.Types.Scope()
	shape := scope.Lookup("Shape").Type().Underlying().(*types.Interface)
	number := scope.Lookup("Number").Type().Underlying().(*types.Interface)
	point := scope.Lookup("Point").Type()
	circle := scope.Lookup("Circle").Type()
	rect := scope.Lookup("Rect").Type()
	counter := scope.Lookup("Counter").Type()

	if got, want := interfaceMethodNames(shape), []string{"Area", "String"}; !reflect.DeepEqual(got, want) {
		t.Errorf("interfaceMethodNames(Shape) = %v, want %v", got, want)
	}

	if !allSatisfy([]types.Type{point, circle}, shape) {
		t.Error("allSatisfy(Point, Circle; Shape) = false, want true")
	}
	if allSatisfy([]types.Type{point, rect}, shape) {
		t.Error("allSatisfy(Point, Rect; Shape) = true, want false (Rect has pointer-receiver Area)")
	}
	if !allSatisfy([]types.Type{types.Typ[types.Int], types.Typ[types.Int64], counter}, number) {
		t.Error("allSatisfy(int, int64, Counter; Number) = false, want true")
	}
	if allSatisfy([]types.Type{types.Typ[types.Int], types.Typ[types.String]}, number) {
		t.Error("allSatisfy(int, string; Number) = true, want false")
	}
}
