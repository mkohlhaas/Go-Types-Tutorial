//go:build exercise

package main

import "go/types"

// checkSource parses and type-checks src as package example.com/exercise,
// returning the package and a types.Info populated with Defs and Uses.
// On a type error it returns the non-nil error together with the partially
// populated package and info.
func checkSource(src string) (*types.Package, *types.Info, error) {
	// TODO: parser.ParseFile on a fresh token.FileSet, allocate Info with
	// Defs and Uses, then run types.Config{}.Check.
	return nil, nil, nil
}

// requestedImports parses and type-checks src and returns the sorted import
// paths the type checker asked an importer for.
func requestedImports(src string) ([]string, error) {
	// TODO: reuse recordingImporter around an importer (importer.Default()
	// works for standard-library imports) and return rec.paths sorted.
	return nil, nil
}
