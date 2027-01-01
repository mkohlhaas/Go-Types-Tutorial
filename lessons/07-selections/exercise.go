//go:build exercise

package main

import (
	"go/ast"
	"go/types"
)

// countSelectionKinds walks file and counts selector expressions recorded in
// info.Selections by their Selection.Kind.
func countSelectionKinds(info *types.Info, file *ast.File) map[types.SelectionKind]int {
	// TODO: ast.Inspect for *ast.SelectorExpr, look up info.Selections,
	// and increment the count for sel.Kind() when sel != nil.
	return nil
}

// hasPromoted reports whether any selector in file resolves through an
// embedded field, i.e. its Selection.Index path has more than one element.
func hasPromoted(info *types.Info, file *ast.File) bool {
	// TODO: same walk, returning true when len(sel.Index()) > 1.
	return false
}
