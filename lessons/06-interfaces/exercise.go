//go:build exercise

package main

import "go/types"

// interfaceMethodNames returns the method names of iface in the order
// reported by iface.NumMethods.
func interfaceMethodNames(iface *types.Interface) []string {
	// TODO: loop iface.NumMethods()/Method(i) and collect Name().
	return nil
}

// allSatisfy reports whether every type in ts satisfies constraint.
func allSatisfy(ts []types.Type, constraint *types.Interface) bool {
	// TODO: return false as soon as types.Satisfies(t, constraint) is false.
	return false
}
