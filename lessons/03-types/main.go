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
	"io"
	"os"

	"gotypes-tutorial/internal/load"
)

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "03-types:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	pkg, err := load.Sample()
	if err != nil {
		return err
	}
	scope := pkg.Types.Scope()
	quals := load.Rel(pkg.Types)

	fmt.Fprintln(w, "== named types declared in sample ==")
	for _, name := range []string{"Point", "Rect", "Counter", "Shape", "Number", "Stack"} {
		obj := scope.Lookup(name).(*types.TypeName)
		named := obj.Type().(*types.Named)
		under := named.Underlying()
		fmt.Fprintf(w, "%-8s underlying=%s\n", name,
			abbreviate(types.TypeString(under, quals)))
	}

	// Type aliases are not new types: types.Alias carries the right-hand
	// side, and types.Unalias follows a chain of aliases to the first
	// non-alias type. An alias is identical to the type it names.
	fmt.Fprintln(w, "\n== aliases ==")
	for _, name := range []string{"Coordinate", "Label", "Point"} {
		obj := scope.Lookup(name).(*types.TypeName)
		if alias, ok := obj.Type().(*types.Alias); ok {
			fmt.Fprintf(w, "%-10s (*types.Alias) -> %-7s identical to RHS: %v\n",
				name, types.TypeString(alias.Rhs(), quals),
				types.Identical(alias, types.Unalias(alias)))
		} else {
			fmt.Fprintf(w, "%-10s not an alias (%T)\n", name, obj.Type())
		}
	}

	fmt.Fprintln(w, "\n== walking composite types ==")
	// Rect's underlying type is a *types.Struct: list its fields.
	rect := scope.Lookup("Rect").Type().(*types.Named).Underlying().(*types.Struct)
	for i := 0; i < rect.NumFields(); i++ {
		f := rect.Field(i)
		fmt.Fprintf(w, "Rect field %d: %-7s type=%-8s embedded=%v tag=%q\n",
			i, f.Name(), types.TypeString(f.Type(), quals), f.Embedded(), rect.Tag(i))
	}

	// Stack's underlying type is also a struct, but its field mentions
	// the type parameter T.
	stack := scope.Lookup("Stack").Type().(*types.Named).Underlying().(*types.Struct)
	fmt.Fprintf(w, "Stack field 0: %s type=%s\n", stack.Field(0).Name(),
		types.TypeString(stack.Field(0).Type(), quals))

	fmt.Fprintln(w, "\n== basic types and identity ==")
	counter := scope.Lookup("Counter").Type()
	intT := types.Typ[types.Int]
	point := scope.Lookup("Point").Type()

	fmt.Fprintf(w, "Counter and int are identical: %v\n", types.Identical(counter, intT))
	fmt.Fprintf(w, "Counter assignable to int:     %v (needs a conversion)\n", types.AssignableTo(counter, intT))
	fmt.Fprintf(w, "Counter convertible to int:    %v\n", types.ConvertibleTo(counter, intT))
	fmt.Fprintf(w, "Point assignable to Point:     %v\n", types.AssignableTo(point, point))

	// types.TypeString with types.RelativeTo drops package paths.
	fmt.Fprintf(w, "absolute Point: %s\n", types.TypeString(point, nil))
	fmt.Fprintf(w, "relative Point: %s\n", types.TypeString(point, types.RelativeTo(pkg.Types)))
	return nil
}

// abbreviate trims long struct types after the first line so the table
// above stays readable.
func abbreviate(s string) string {
	const limit = 48
	r := []rune(s)
	if len(r) > limit {
		return string(r[:limit-3]) + "..."
	}
	return s
}
