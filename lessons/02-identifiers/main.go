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
	return nil
}

// shortName trims the absolute path down to its last two elements
// (for example "sample/sample.go") so the output is machine-independent.
func shortName(path string) string {
	return filepath.Base(filepath.Dir(path)) + "/" + filepath.Base(path)
}
