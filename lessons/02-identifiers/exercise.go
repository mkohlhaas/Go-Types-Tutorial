//go:build exercise

package main

import (
	"go/ast"
	"go/types"
)

// defNames returns the names of all objects defined in file, in source order,
// skipping imported package names (*types.PkgName).
func defNames(info *types.Info, file *ast.File) []string {
	// TODO: walk file with ast.Inspect and collect info.Defs[id].Name().
	return nil
}

// useCount returns the number of identifiers in file whose use resolves to an
// object named name.
func useCount(info *types.Info, file *ast.File, name string) int {
	// TODO: walk file with ast.Inspect and count matching info.Uses[id].
	return 0
}
