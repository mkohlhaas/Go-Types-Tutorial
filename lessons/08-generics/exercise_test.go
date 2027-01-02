//go:build exercise

package main

import (
	"go/types"
	"reflect"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestExercise08(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatal(err)
	}
	scope := pkg.Types.Scope()
	stack := scope.Lookup("Stack").Type().(*types.Named)
	number := scope.Lookup("Number").Type().Underlying().(*types.Interface)

	if got, want := typeParamNames(stack), []string{"T"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typeParamNames(Stack) = %v, want %v", got, want)
	}

	inst, err := instantiateNamed(stack, types.Typ[types.Int])
	if err != nil {
		t.Fatalf("instantiateNamed(Stack, int): %v", err)
	}
	if inst == nil {
		t.Fatal("instantiateNamed(Stack, int) returned nil type")
	}
	st := inst.Underlying().(*types.Struct)
	if got, want := types.TypeString(st.Field(0).Type(), nil), "[]int"; got != want {
		t.Errorf("Stack[int] field type = %q, want %q", got, want)
	}
	if _, err := instantiateNamed(stack, types.Typ[types.Int], types.Typ[types.String]); err == nil {
		t.Error("instantiateNamed(Stack, int, string) succeeded, want arity error")
	}

	wantTerms := []string{"~int", "~int64", "~float64"}
	if got := constraintTerms(number); !reflect.DeepEqual(got, wantTerms) {
		t.Errorf("constraintTerms(Number) = %v, want %v", got, wantTerms)
	}
}
