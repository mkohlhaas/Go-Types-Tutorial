// What you'll learn:
//
//   - How to load and type-check a real package with
//     golang.org/x/tools/go/packages.
//   - What packages.Package gives you: the go/types.Package, the parsed
//     syntax trees, imports and type sizes.
//   - How to list everything declared at package scope.
package main

import (
	"fmt"
	"go/types"
	"io"
	"os"
	"slices"

	"gotypes-tutorial/internal/load"
)

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "01-load-package:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	// load.Sample is a thin wrapper around packages.Load that asks for
	// syntax trees and type information (see internal/load/load.go).
	// The returned Package is the result of running the Go type checker
	// over ./sample.
	pkg, err := load.Sample()
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "name:        %s\n", pkg.Name)
	fmt.Fprintf(w, "import path: %s\n", pkg.PkgPath)
	fmt.Fprintf(w, "files:       %d\n", len(pkg.Syntax))

	// Type sizes come from the target platform the type checker assumed.
	fmt.Fprintf(w, "sizes:       int=%d bytes, pointer=%d bytes\n",
		pkg.TypesSizes.Sizeof(types.Typ[types.Int]),
		pkg.TypesSizes.Sizeof(types.Typ[types.UnsafePointer]))

	// pkg.Imports is keyed by import path. Map order is random, so sort.
	fmt.Fprintln(w, "imports:")
	paths := make([]string, 0, len(pkg.Imports))
	for path := range pkg.Imports {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		fmt.Fprintf(w, "  %-12s path=%s\n", pkg.Imports[path].Name, path)
	}

	// pkg.Types is the go/types.Package. Its Scope holds every
	// package-level declaration: types, funcs, vars and consts.
	// Scope.Names returns them sorted.
	fmt.Fprintln(w, "package scope:")
	scope := pkg.Types.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		fmt.Fprintf(w, "  %-13s %s\n", name, load.Kind(obj))
	}
	return nil
}
