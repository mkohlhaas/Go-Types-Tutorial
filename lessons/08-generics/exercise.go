//go:build exercise

package main

import "go/types"

// typeParamNames returns the names of named's type parameters.
func typeParamNames(named *types.Named) []string {
	// TODO: iterate named.TypeParams() and collect tp.Obj().Name().
	return nil
}

// instantiateNamed instantiates named with args, validating the type
// arguments. It returns an error for a generic type or the wrong arity.
func instantiateNamed(named *types.Named, args ...types.Type) (*types.Named, error) {
	// TODO: call types.Instantiate(nil, named, args, true) and type-assert
	// the result to *types.Named.
	return nil, nil
}

// constraintTerms returns the terms of all unions embedded in iface, using a
// "~" prefix for approximate terms (for example "~int"). Terms appear in the
// order reported by go/types.
func constraintTerms(iface *types.Interface) []string {
	// TODO: loop iface.NumEmbeddeds()/EmbeddedType(i); for each *types.Union
	// loop its terms and prepend "~" when term.Tilde().
	return nil
}
