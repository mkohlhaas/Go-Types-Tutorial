//go:build exercise

package main

import "go/types"

// sameUnderlying reports whether a and b have identical underlying types.
func sameUnderlying(a, b types.Type) bool {
	// TODO: compare a.Underlying() and b.Underlying() with types.Identical.
	return false
}

// fieldNames returns the field names of t's underlying struct, in declaration
// order, or nil if the underlying type is not a struct.
func fieldNames(t types.Type) []string {
	// TODO: type-assert t.Underlying() to *types.Struct and loop NumFields.
	return nil
}

// convertibleBothWays reports whether values of type a can be converted to b
// and values of type b can be converted to a.
func convertibleBothWays(a, b types.Type) bool {
	// TODO: use types.ConvertibleTo in both directions.
	return false
}
