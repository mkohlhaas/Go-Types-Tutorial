//go:build exercise

package main

import (
	"go/types"

	"golang.org/x/tools/go/packages"
)

// markedTypeNames returns the names of the struct types in pkg whose doc
// comment carries the gotypes:generate marker, in source order.
func markedTypeNames(pkg *packages.Package) []string {
	// TODO: walk pkg.Syntax declarations and type specs, reuse hasMarker,
	// and require the type's underlying type to be a struct.
	return nil
}

// verbForType returns the fmt verb used for a field of type t:
// "%q" for strings and named strings, "%s" for slices and pointers,
// and "%v" for everything else.
func verbForType(t types.Type) string {
	// TODO: decide from t.Underlying(), checking interfaces, pointers,
	// slices and basic strings.
	return ""
}
