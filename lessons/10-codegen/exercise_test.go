//go:build exercise

package main

import (
	"go/token"
	"go/types"
	"reflect"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestExercise10(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatal(err)
	}

	if got, want := markedTypeNames(pkg), []string{"Project", "Sprint"}; !reflect.DeepEqual(got, want) {
		t.Errorf("markedTypeNames(sample) = %v, want %v", got, want)
	}

	project := pkg.Types.Scope().Lookup("Project").Type().Underlying().(*types.Struct)
	wantVerbs := map[string]string{
		"Name":     "%q",
		"Stars":    "%v",
		"Tags":     "%s",
		"Lead":     "%s",
		"Optional": "%s",
		"Owner":    "%v",
		"Primary":  "%v",
	}
	for i := 0; i < project.NumFields(); i++ {
		f := project.Field(i)
		want := wantVerbs[f.Name()]
		if got := verbForType(f.Type()); got != want {
			t.Errorf("verbForType(%s %s) = %q, want %q", f.Name(), f.Type(), got, want)
		}
	}

	myString := types.NewNamed(
		types.NewTypeName(token.NoPos, types.NewPackage("example.com/x", "x"), "MyString", nil),
		types.Typ[types.String], nil)
	if got := verbForType(myString); got != "%q" {
		t.Errorf("verbForType(MyString) = %q, want %q", got, "%q")
	}
}
