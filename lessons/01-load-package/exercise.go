//go:build exercise

package main

import "golang.org/x/tools/go/packages"

// importPaths returns the sorted import paths of pkg.Imports.
func importPaths(pkg *packages.Package) []string {
	// TODO: collect the keys of pkg.Imports and sort them.
	return nil
}

// scopeNames returns the names declared at package scope.
// Scope.Names already reports them in sorted order.
func scopeNames(pkg *packages.Package) []string {
	// TODO: use pkg.Types.Scope().Names().
	return nil
}
