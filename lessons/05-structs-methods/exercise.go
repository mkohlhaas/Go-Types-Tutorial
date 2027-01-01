//go:build exercise

package main

import "go/types"

// methodNames returns the method names in the method set of t, in the order
// reported by types.NewMethodSet.
func methodNames(t types.Type) []string {
	// TODO: iterate types.NewMethodSet(t) and collect sel.Obj().Name().
	return nil
}

// fieldTags maps each field name of t's underlying struct to its tag.
// Fields without a tag map to "". It returns nil if t has no struct underlie.
func fieldTags(t types.Type) map[string]string {
	// TODO: type-assert t.Underlying() to *types.Struct and read Tag(i).
	return nil
}
