//go:build exercise

package main

import (
	"go/types"
	"reflect"
	"testing"

	"gotypes-tutorial/internal/load"
)

func TestExercise05(t *testing.T) {
	pkg, err := load.Sample()
	if err != nil {
		t.Fatal(err)
	}
	scope := pkg.Types.Scope()
	rect := scope.Lookup("Rect").Type()
	circle := scope.Lookup("Circle").Type()

	cases := []struct {
		name string
		typ  types.Type
		want []string
	}{
		{"Rect", rect, []string{"String"}},
		{"*Rect", types.NewPointer(rect), []string{"Area", "String"}},
		{"Circle", circle, []string{"Area", "String"}},
	}
	for _, tc := range cases {
		if got := methodNames(tc.typ); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("methodNames(%s) = %v, want %v", tc.name, got, tc.want)
		}
	}

	wantTags := map[string]string{
		"Point":  "",
		"Width":  `json:"width"`,
		"Height": `json:"height"`,
		"label":  "",
	}
	if got := fieldTags(rect); !reflect.DeepEqual(got, wantTags) {
		t.Errorf("fieldTags(Rect) = %v, want %v", got, wantTags)
	}
	if got := fieldTags(scope.Lookup("Counter").Type()); len(got) != 0 {
		t.Errorf("fieldTags(Counter) = %v, want none", got)
	}
}
