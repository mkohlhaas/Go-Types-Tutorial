// What you'll learn:
//
//   - Reading struct fields, tags and embedding with *types.Struct.
//   - The difference between the method set of a type and of its pointer.
//   - types.NewMethodSet for listing methods (including promoted ones).
//   - types.LookupFieldOrMethod for resolving a selector by name,
//     including promotion through embedded fields and addressability.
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
		fmt.Fprintln(os.Stderr, "05-structs-methods:", err)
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

	rectNamed := scope.Lookup("Rect").Type().(*types.Named)
	rect := rectNamed.Underlying().(*types.Struct)

	fmt.Fprintln(w, "== Rect fields ==")
	for i := 0; i < rect.NumFields(); i++ {
		f := rect.Field(i)
		fmt.Fprintf(w, "  %-7s type=%-8s embedded=%-5v tag=%q\n",
			f.Name(), types.TypeString(f.Type(), qu), f.Embedded(), rect.Tag(i))
	}

	// Method sets:
	//   M(T)  = methods with receiver T
	//   M(*T) = methods with receiver T or *T
	// A pointer to Rect therefore has Area, while a Rect value does not.
	rectT := types.Type(rectNamed)
	rectPtrT := types.NewPointer(rectNamed)
	fmt.Fprintln(w, "\n== method sets ==")
	printMethodSet(w, "Rect", rectT, qu)
	printMethodSet(w, "*Rect", rectPtrT, qu)

	circleT := scope.Lookup("Circle").Type()
	printMethodSet(w, "Circle", circleT, qu)

	// LookupFieldOrMethod resolves an expression like x.Name against T.
	// The addressable flag says whether x is an addressable variable
	// (like a local variable or pointer dereference), which is what
	// allows calling pointer-receiver methods on a value.
	fmt.Fprintln(w, "\n== LookupFieldOrMethod on Rect ==")
	names := []string{"Width", "X", "label", "String", "Area", "Missing"}
	for _, name := range names {
		obj, index, indirect := types.LookupFieldOrMethod(rectT, false, pkg.Types, name)
		if obj == nil {
			fmt.Fprintf(w, "  Rect.%-8s -> <not found>\n", name)
			continue
		}
		fmt.Fprintf(w, "  Rect.%-8s -> %-28s index=%v indirect=%v\n",
			name, formatObj(obj, qu), index, indirect)
	}
	fmt.Fprintln(w, "  (addressable Rect allows pointer-receiver methods:)")
	obj, index, indirect := types.LookupFieldOrMethod(rectT, true, pkg.Types, "Area")
	fmt.Fprintf(w, "  addr Rect.Area -> %-28s index=%v indirect=%v\n",
		formatObj(obj, qu), index, indirect)
	return nil
}

func printMethodSet(w io.Writer, label string, t types.Type, qu types.Qualifier) {
	ms := types.NewMethodSet(t)
	fmt.Fprintf(w, "  %s has %d method(s):\n", label, ms.Len())
	for i := 0; i < ms.Len(); i++ {
		sel := ms.At(i)
		fn := sel.Obj().(*types.Func)
		sig := fn.Type().(*types.Signature)
		fmt.Fprintf(w, "    %-8s %s   (receiver %s)\n",
			fn.Name(),
			types.TypeString(sig, qu),
			types.TypeString(sig.Recv().Type(), qu))
	}
}

func formatObj(obj types.Object, qu types.Qualifier) string {
	if obj == nil {
		return "<not found>"
	}
	return fmt.Sprintf("%s %s (%s)", load.Kind(obj), obj.Name(), types.TypeString(obj.Type(), qu))
}
