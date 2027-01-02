// What you'll learn:
//
//   - That types.Info is the bridge between syntax (go/ast) and meaning
//     (go/types): it maps identifiers to objects and to types.
//   - The difference between a definition (Defs) and a use (Uses).
//   - How to walk the syntax trees of a loaded package with ast.Inspect.
package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gotypes-tutorial/internal/load"
)

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "02-identifiers:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	pkg, err := load.Sample()
	if err != nil {
		return err
	}

	info := pkg.TypesInfo // *types.Info, filled in by the type checker
	quals := load.Rel(pkg.Types)

	// pkg.Syntax is the slice of *ast.File that were type-checked.
	// ast.Inspect visits nodes in source order, so output is stable.
	for _, file := range pkg.Syntax {
		if ast.IsGenerated(file) {
			continue // keep the output focused on the hand-written sample
		}
		// A token.Pos is just an offset into pkg.Fset and means nothing on
		// its own; Position turns it into a file, line and column.
		name := pkg.Fset.Position(file.Pos()).Filename
		name = shortName(name)
		fmt.Fprintf(w, "== %s ==\n", name)

		ast.Inspect(file, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}

			// Defs: identifiers that *declare* an object (package
			// clause, type names, func names, parameters, short
			// variable declarations...).
			if obj := info.Defs[id]; obj != nil {
				// Imported package names are defined in the file
				// scope; skip them to keep the listing focused.
				if _, isPkg := obj.(*types.PkgName); isPkg {
					return true
				}
				pos := pkg.Fset.Position(id.Pos())
				typ := types.TypeString(obj.Type(), quals)
				fmt.Fprintf(w, "%4d:%-3d def %-5s %-10s %s\n",
					pos.Line, pos.Column, load.Kind(obj), obj.Name(), typ)
				return true
			}

			// Uses: identifiers that *refer* to an object.
			if obj := info.Uses[id]; obj != nil {
				if _, isPkg := obj.(*types.PkgName); isPkg {
					return true
				}
				pos := pkg.Fset.Position(id.Pos())
				typ := types.TypeString(obj.Type(), quals)
				fmt.Fprintf(w, "%4d:%-3d use %-5s %-10s %s\n",
					pos.Line, pos.Column, load.Kind(obj), obj.Name(), typ)
			}
			return true
		})
	}

	// Implicits holds objects the type checker declares without an
	// explicit identifier in the source: import names and the per-clause
	// variables of type switches.
	fmt.Fprintln(w, "\n== implicit objects (Info.Implicits) ==")
	for _, file := range pkg.Syntax {
		if ast.IsGenerated(file) {
			continue
		}
		name := shortName(pkg.Fset.Position(file.Pos()).Filename)
		fmt.Fprintf(w, "%s:\n", name)
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ImportSpec:
				if obj, ok := info.Implicits[n].(*types.PkgName); ok {
					fmt.Fprintf(w, "  import   %-8s -> %s\n", obj.Name(), obj.Imported().Path())
				}
			case *ast.CaseClause:
				if obj := info.Implicits[n]; obj != nil {
					fmt.Fprintf(w, "  case var %-8s type=%s\n",
						obj.Name(), types.TypeString(obj.Type(), quals))
				}
			}
			return true
		})
	}

	// Instances records every generic type or function instantiation,
	// explicit or inferred from a call site.
	fmt.Fprintln(w, "\n== generic instantiations (Info.Instances) ==")
	for _, file := range pkg.Syntax {
		if ast.IsGenerated(file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			inst, ok := info.Instances[id]
			if !ok {
				return true
			}
			args := make([]string, inst.TypeArgs.Len())
			for i := range args {
				args[i] = types.TypeString(inst.TypeArgs.At(i), quals)
			}
			fmt.Fprintf(w, "  %-2d:%-2d %-8s args=[%s] type=%s\n",
				pkg.Fset.Position(id.Pos()).Line, pkg.Fset.Position(id.Pos()).Column,
				id.Name, strings.Join(args, " "), types.TypeString(inst.Type, quals))
			return true
		})
	}

	// InitOrder lists package-level variable initializers in the order
	// the compiler evaluates them (dependencies first).
	fmt.Fprintln(w, "\n== package initialization order (Info.InitOrder) ==")
	for _, init := range info.InitOrder {
		names := make([]string, len(init.Lhs))
		for i, v := range init.Lhs {
			names[i] = v.Name()
		}
		fmt.Fprintf(w, "  %-14s = %s\n", strings.Join(names, ", "), types.ExprString(init.Rhs))
	}
	return nil
}

// shortName trims the absolute path down to its last two elements
// (for example "sample/sample.go") so the output is machine-independent.
func shortName(path string) string {
	return filepath.Base(filepath.Dir(path)) + "/" + filepath.Base(path)
}
