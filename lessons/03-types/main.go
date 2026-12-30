// What you'll learn:
//
//   - The difference between a type and its underlying type.
//   - Named types, basic types and composite types, and how to inspect
//     them with type switches on types.Type.
//   - types.TypeString, types.RelativeTo and type identity/assignability
//     (Identical, AssignableTo, ConvertibleTo).
package main

import (
	"fmt"
	"go/types"

	"gotypes-tutorial/internal/load"
)

func main() {
	pkg, err := load.Sample()
	if err != nil {
		fmt.Println("load failed:", err)
		return
	}
	scope := pkg.Types.Scope()
	quals := load.Rel(pkg.Types)

	fmt.Println("== named types declared in sample ==")
	for _, name := range []string{"Point", "Rect", "Counter", "Shape", "Number", "Stack"} {
		obj := scope.Lookup(name).(*types.TypeName)
		named := obj.Type().(*types.Named)
		under := named.Underlying()
		fmt.Printf("%-8s underlying=%s\n", name,
			abbreviate(types.TypeString(under, quals)))
	}

	fmt.Println("\n== walking composite types ==")
	// Rect's underlying type is a *types.Struct: list its fields.
	rect := scope.Lookup("Rect").Type().(*types.Named).Underlying().(*types.Struct)
	for i := 0; i < rect.NumFields(); i++ {
		f := rect.Field(i)
		fmt.Printf("Rect field %d: %-7s type=%-8s embedded=%v tag=%q\n",
			i, f.Name(), types.TypeString(f.Type(), quals), f.Embedded(), rect.Tag(i))
	}

	// Stack's underlying type is also a struct, but its field mentions
	// the type parameter T.
	stack := scope.Lookup("Stack").Type().(*types.Named).Underlying().(*types.Struct)
	fmt.Printf("Stack field 0: %s type=%s\n", stack.Field(0).Name(),
		types.TypeString(stack.Field(0).Type(), quals))

	fmt.Println("\n== basic types and identity ==")
	counter := scope.Lookup("Counter").Type()
	intT := types.Typ[types.Int]
	point := scope.Lookup("Point").Type()

	fmt.Printf("Counter and int are identical: %v\n", types.Identical(counter, intT))
	fmt.Printf("Counter assignable to int:     %v (needs a conversion)\n", types.AssignableTo(counter, intT))
	fmt.Printf("Counter convertible to int:    %v\n", types.ConvertibleTo(counter, intT))
	fmt.Printf("Point assignable to Point:     %v\n", types.AssignableTo(point, point))

	// types.TypeString with types.RelativeTo drops package paths.
	fmt.Printf("absolute Point: %s\n", types.TypeString(point, nil))
	fmt.Printf("relative Point: %s\n", types.TypeString(point, types.RelativeTo(pkg.Types)))
}

// abbreviate trims long struct types after the first line so the table
// above stays readable.
func abbreviate(s string) string {
	if len(s) > 48 {
		return s[:45] + "..."
	}
	return s
}
