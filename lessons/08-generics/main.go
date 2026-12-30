// What you'll learn:
//
//   - Generic named types: types.Named.TypeParams and TypeArgs.
//   - Instantiating a generic type with types.Instantiate, and what the
//     instantiated type looks like (substituted field and method types).
//   - Generic functions: Signature.TypeParams, and the constraint of a
//     type parameter.
//   - Constraint interfaces: type terms (~T), types.Union, and
//     types.Satisfies.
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
	qu := load.Rel(pkg.Types)

	// ---- generic named type: Stack[T any] ----------------------------
	stack := scope.Lookup("Stack").Type().(*types.Named)
	fmt.Println("== generic type Stack ==")
	tparams := stack.TypeParams()
	for i := 0; i < tparams.Len(); i++ {
		tp := tparams.At(i)
		fmt.Printf("  type param %s constraint=%s\n",
			tp.Obj().Name(), types.TypeString(tp.Constraint(), qu))
	}

	// Instantiate Stack with int. The result is a *types.Named whose
	// TypeArgs are recorded and whose fields/methods have T replaced.
	intT := types.Typ[types.Int]
	stackInt, err := types.Instantiate(nil, stack, []types.Type{intT}, true)
	if err != nil {
		fmt.Println("instantiate failed:", err)
		return
	}
	named := stackInt.(*types.Named)
	fmt.Printf("\nStack[int]: args=%d arg0=%s\n",
		named.TypeArgs().Len(), types.TypeString(named.TypeArgs().At(0), qu))

	// The underlying struct of the instance has items []int, not []T.
	st := named.Underlying().(*types.Struct)
	fmt.Printf("  field %s has type %s\n",
		st.Field(0).Name(), types.TypeString(st.Field(0).Type(), qu))

	// The method set of *Stack[int] is the generic method set with T
	// substituted by int.
	fmt.Println("  method set of *Stack[int]:")
	ms := types.NewMethodSet(types.NewPointer(named))
	for i := 0; i < ms.Len(); i++ {
		sel := ms.At(i)
		fn := sel.Obj().(*types.Func)
		fmt.Printf("    %-5s %s\n", fn.Name(), types.TypeString(sel.Type(), qu))
	}

	// Wrong number of type arguments is reported by Instantiate.
	_, err = types.Instantiate(nil, stack,
		[]types.Type{types.Typ[types.Int], types.Typ[types.String]}, true)
	fmt.Printf("\ninstantiate with 2 args: %v\n", err)

	// ---- generic function: Sum[T Number](xs ...T) T ------------------
	fmt.Println("\n== generic function Sum ==")
	sum := scope.Lookup("Sum").(*types.Func)
	sig := sum.Type().(*types.Signature)
	stparams := sig.TypeParams()
	for i := 0; i < stparams.Len(); i++ {
		tp := stparams.At(i)
		fmt.Printf("  func type param %s constraint=%s\n",
			tp.Obj().Name(), types.TypeString(tp.Constraint(), qu))
	}
	fmt.Printf("  signature: %s\n", types.TypeString(sig, qu))

	// You can instantiate signatures too.
	sumInt, err := types.Instantiate(nil, sig, []types.Type{intT}, true)
	if err == nil {
		fmt.Printf("  Sum[int]:   %s\n", types.TypeString(sumInt, qu))
	}

	// ---- constraint interface: Number ---------------------------------
	fmt.Println("\n== constraint Number ==")
	number := scope.Lookup("Number").Type().Underlying().(*types.Interface)
	fmt.Printf("  is method set only: %v\n", number.IsMethodSet())
	for i := 0; i < number.NumEmbeddeds(); i++ {
		if union, ok := number.EmbeddedType(i).(*types.Union); ok {
			fmt.Printf("  union with %d terms:", union.Len())
			for j := 0; j < union.Len(); j++ {
				term := union.Term(j)
				tilde := ""
				if term.Tilde() {
					tilde = "~"
				}
				fmt.Printf(" %s%s", tilde, types.TypeString(term.Type(), qu))
			}
			fmt.Println()
		}
	}

	// types.Satisfies asks whether a type belongs to the type set of a
	// constraint. Counter is allowed because of the ~int term.
	counter := scope.Lookup("Counter").Type()
	for _, t := range []types.Type{intT, types.Typ[types.Int64], types.Typ[types.Float64], counter, types.Typ[types.String]} {
		fmt.Printf("  %-8s satisfies Number: %v\n", types.TypeString(t, qu), types.Satisfies(t, number))
	}
}
