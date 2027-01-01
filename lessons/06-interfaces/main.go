// What you'll learn:
//
//   - How to get a *types.Interface and list its methods.
//   - types.Implements and types.AssignableTo for checking whether a
//     type satisfies an interface.
//   - The empty interface and interface satisfaction for named types.
//   - (Generics preview) types.Satisfies against a type constraint;
//     lesson 08 goes deeper.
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
		fmt.Fprintln(os.Stderr, "06-interfaces:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	pkg, err := load.Sample()
	if err != nil {
		return err
	}
	scope := pkg.Types.Scope()
	qu := load.Rel(pkg.Types)

	// Interfaces produced by the type checker are already complete, so
	// there is no need to call Complete before reading their methods.
	shape := scope.Lookup("Shape").Type().Underlying().(*types.Interface)

	fmt.Fprintln(w, "== Shape methods ==")
	for i := 0; i < shape.NumMethods(); i++ {
		m := shape.Method(i)
		fmt.Fprintf(w, "  %-8s %s\n", m.Name(), types.TypeString(m.Type(), qu))
	}

	// fmt.Stringer comes from the fmt package that sample imports. Its
	// go/types.Package is pkg.Imports["fmt"].Types.
	stringerIface := pkg.Imports["fmt"].Types.Scope().
		Lookup("Stringer").Type().Underlying().(*types.Interface)

	// "any" lives in the universe scope (predeclared), not in a package.
	anyIface := types.Universe.Lookup("any").Type().Underlying().(*types.Interface)

	// Implements(V, T): V implements interface T. Both arguments must be
	// the interface type itself, not a named type whose underlying type
	// is an interface.
	point := scope.Lookup("Point").Type()
	circle := scope.Lookup("Circle").Type()
	rect := scope.Lookup("Rect").Type()
	rectPtr := types.NewPointer(rect)
	counter := scope.Lookup("Counter").Type()
	stack := scope.Lookup("Stack").Type()

	fmt.Fprintln(w, "\n== does the type implement Shape / fmt.Stringer / any? ==")
	fmt.Fprintf(w, "%-12s %-6s %-9s %-5s\n", "type", "Shape", "Stringer", "any")
	for _, row := range []struct {
		name string
		t    types.Type
	}{
		{"Point", point},
		{"Circle", circle},
		{"Rect", rect},
		{"*Rect", rectPtr},
		{"Counter", counter},
		{"int", types.Typ[types.Int]},
		{"Stack[int]", instantiate(stack, types.Typ[types.Int])},
	} {
		fmt.Fprintf(w, "%-12s %-6v %-9v %-5v\n", row.name,
			types.Implements(row.t, shape),
			types.Implements(row.t, stringerIface),
			types.Implements(row.t, anyIface),
		)
	}

	// AssignableTo is slightly broader than Implements: a value of type
	// Rect is assignable to Shape only if Rect implements Shape, while
	// the pointer *Rect is too. Note that Rect does *not* implement
	// Shape because Area has a pointer receiver; *Rect does.
	fmt.Fprintf(w, "\nRect assignable to Shape:  %v\n", types.AssignableTo(rect, shape))
	fmt.Fprintf(w, "*Rect assignable to Shape: %v\n", types.AssignableTo(rectPtr, shape))

	// A type constraint (Go generics) is also an interface, but with
	// type terms. types.Satisfies reports whether a type is in its type
	// set; for ordinary method-only interfaces it matches Implements.
	number := scope.Lookup("Number").Type().Underlying().(*types.Interface)
	fmt.Fprintln(w, "\n== Number constraint (unions of type terms) ==")
	for _, row := range []struct {
		name string
		t    types.Type
	}{
		{"int", types.Typ[types.Int]},
		{"int64", types.Typ[types.Int64]},
		{"float64", types.Typ[types.Float64]},
		{"Counter", counter},
		{"string", types.Typ[types.String]},
	} {
		fmt.Fprintf(w, "%-8s satisfies Number: %v\n", row.name, types.Satisfies(row.t, number))
	}
	return nil
}

// instantiate turns a generic named type such as Stack into Stack[int].
// A nil *types.Context means "no type parameters in scope"; the final
// argument validates the type arguments against the constraints.
func instantiate(generic types.Type, args ...types.Type) types.Type {
	t, err := types.Instantiate(nil, generic, args, true)
	if err != nil {
		return generic
	}
	return t
}
