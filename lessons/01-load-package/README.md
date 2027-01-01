# Lesson 01 — Loading a package

**Source:** [`main.go`](main.go) · **Run:** `make run-01-load-package`

## What you'll learn

- How to load and type-check a real package with
  `golang.org/x/tools/go/packages`.
- What `packages.Package` gives you: the `go/types.Package`, the parsed syntax
  trees, imports and type sizes.
- How to list everything declared at package scope.

## Key APIs

`packages.Load`, `packages.Config.Mode`, `packages.Package.Types`,
`.Syntax`, `.Fset`, `.Imports`, `.TypesSizes`, `types.Package.Scope`,
`types.Scope.Names`, `types.Scope.Lookup`.

## What the output shows

```text
name:        sample
import path: gotypes-tutorial/sample
files:       1
sizes:       int=8 bytes, pointer=8 bytes
imports:
  fmt          path=fmt
  io           path=io
  strings      path=strings
package scope:
  Circle     type
  Counter    type
  Draw       func
  ...
```

`packages.Load` does the work `go/build` and `go list` used to require:
locating files, applying build tags, parsing, importing, and type-checking.
The `Mode` flags in `internal/load/load.go` request syntax trees and type
information; without them `pkg.TypesInfo` and `pkg.Syntax` would be empty.

## Things to try

- Pass a different pattern to `load.Package`, e.g. `gotypes-tutorial/sample`
  or `fmt`.
- Print `types.ObjectString(obj, load.Rel(pkg.Types))` for every scope entry.
- Remove `NeedTypesInfo` from the mode and see `pkg.TypesInfo` become `nil`.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `importPaths` — sorted import paths of a `*packages.Package`.
- `scopeNames` — names declared at package scope.

```sh
make exercise-01-load-package
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
