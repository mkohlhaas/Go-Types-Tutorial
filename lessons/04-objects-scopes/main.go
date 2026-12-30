// What you'll learn:
//
//   - The concrete kinds of types.Object: *types.Var, *types.Const,
//     *types.Func, *types.TypeName, *types.PkgName.
//   - How constants carry their value (constant.Value).
//   - Scopes: the package scope, file scopes and function-local scopes,
//     and how to walk them via types.Info.Scopes.
package main

import (
	"fmt"
	"go/token"
	"go/types"
	"sort"

	"gotypes-tutorial/internal/load"
)

func main() {
	pkg, err := load.Sample()
	if err != nil {
		fmt.Println("load failed:", err)
		return
	}
	qu := load.Rel(pkg.Types)

	scope := pkg.Types.Scope()
	fmt.Println("== package scope, detailed ==")

	// Type-switch over the concrete object types.
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		switch o := obj.(type) {
		case *types.Const:
			fmt.Printf("%-10s const   value=%s type=%s\n",
				o.Name(), o.Val().ExactString(), types.TypeString(o.Type(), qu))
		case *types.Func:
			sig := o.Type().(*types.Signature)
			fmt.Printf("%-10s func    %s\n", o.Name(), types.TypeString(sig, qu))
		case *types.Var:
			fmt.Printf("%-10s var     type=%s\n", o.Name(), types.TypeString(o.Type(), qu))
		case *types.TypeName:
			fmt.Printf("%-10s type    %s\n", o.Name(), types.TypeString(o.Type(), qu))
		default:
			fmt.Printf("%-10s %-7s %s\n", o.Name(), load.Kind(o), types.TypeString(o.Type(), qu))
		}
	}

	// Info.Scopes maps syntax nodes (files, functions, blocks) to the
	// lexical scope they introduce. Map order is random, so collect and
	// sort by source position.
	fmt.Println("\n== inner scopes (excluding the package scope) ==")
	type entry struct {
		pos   token.Pos
		scope *types.Scope
	}
	var scopes []entry
	for node, sc := range pkg.TypesInfo.Scopes {
		if sc == scope {
			continue
		}
		scopes = append(scopes, entry{pos: node.Pos(), scope: sc})
	}
	sort.Slice(scopes, func(i, j int) bool { return scopes[i].pos < scopes[j].pos })

	for _, e := range scopes {
		pos := pkg.Fset.Position(e.pos)
		names := e.scope.Names() // already sorted
		if len(names) == 0 {
			continue
		}
		fmt.Printf("line %3d col %2d (%s):\n", pos.Line, pos.Column, describe(e.scope, scope))
		for _, n := range names {
			o := e.scope.Lookup(n)
			if pn, ok := o.(*types.PkgName); ok {
				// An imported package name has no type; report where it
				// comes from instead.
				fmt.Printf("    %-8s %-5s %s\n", n, "package", pn.Imported().Path())
				continue
			}
			fmt.Printf("    %-8s %-5s %s\n", n, load.Kind(o),
				types.TypeString(o.Type(), qu))
		}
	}
}

// describe labels a scope by where it sits in the scope tree: file
// scopes hang directly off the package scope (whose own parent is the
// universe scope), while function and block scopes hang off a file scope
// or another function/block scope.
func describe(sc, pkgScope *types.Scope) string {
	if sc.Parent() == pkgScope {
		return "file scope"
	}
	return "block/function scope"
}
