//go:build exercise

package main

import "go/types"

// varsInScope returns the sorted names of variables in scope.
func varsInScope(scope *types.Scope) []string {
	// TODO: loop scope.Names() and keep objects of type *types.Var.
	return nil
}

// constsInScope returns the sorted names of constants in scope.
func constsInScope(scope *types.Scope) []string {
	// TODO: loop scope.Names() and keep objects of type *types.Const.
	return nil
}

// constExactValue returns the exact value of the named constant in scope,
// or ok == false if name is not declared as a constant.
func constExactValue(scope *types.Scope, name string) (value string, ok bool) {
	// TODO: look up name, type-assert *types.Const, and use Val().ExactString().
	return "", false
}
