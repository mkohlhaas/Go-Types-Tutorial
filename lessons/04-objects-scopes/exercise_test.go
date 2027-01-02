//go:build exercise

package main

import (
	"reflect"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestExercise04(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatal(err)
	}
	scope := pkg.Types.Scope()

	if got, want := varsInScope(scope), []string{"DefaultStack", "Join", "Origin", "Total"}; !reflect.DeepEqual(got, want) {
		t.Errorf("varsInScope() = %v, want %v", got, want)
	}
	if got, want := constsInScope(scope), []string{"MaxShapes", "Pi"}; !reflect.DeepEqual(got, want) {
		t.Errorf("constsInScope() = %v, want %v", got, want)
	}

	if got, ok := constExactValue(scope, "Pi"); !ok || got != "314159/100000" {
		t.Errorf("constExactValue(Pi) = (%q, %v), want (%q, true)", got, ok, "314159/100000")
	}
	if got, ok := constExactValue(scope, "MaxShapes"); !ok || got != "16" {
		t.Errorf("constExactValue(MaxShapes) = (%q, %v), want (%q, true)", got, ok, "16")
	}
	if _, ok := constExactValue(scope, "Point"); ok {
		t.Error("constExactValue(Point) reported ok, want false")
	}
}
