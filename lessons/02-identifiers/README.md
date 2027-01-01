# Lesson 02 — Identifiers: definitions and uses

**Source:** [`main.go`](main.go) · **Run:** `make run-02-identifiers`

## What you'll learn

- That `types.Info` bridges syntax (`go/ast`) and meaning (`go/types`): it
  maps identifiers to objects and expressions to types.
- The difference between a definition (`Defs`) and a use (`Uses`).
- How to walk a loaded package's syntax trees with `ast.Inspect`.

## Key APIs

`types.Info`, `Info.Defs`, `Info.Uses`, `Info.Types`, `ast.Inspect`,
`token.FileSet.Position`, `types.TypeString`.

## What the output shows

```text
== sample/sample.go ==
  20:6   def type  Shape      Shape
  21:6   use type  Stringer   fmt.Stringer
  22:2   def func  Area       func() float64
  22:9   use type  float64    float64
  26:6   def type  Point      Point
  27:2   def field X          float64
  ...
  31:7   def var   p          Point
  31:9   use type  Point      Point
  31:16  def func  String     func() string
  31:45  use func  Sprintf    func(format string, a ...any) string
```

Every identifier that declares something is in `Defs`: the package clause,
type names, function and method names, fields, parameters, and type
parameters. Every identifier that refers to something is in `Uses`,
including selector fields like `X` in `p.X` and imported package names.
Definitions use `obj.Type()` for their type; for uses, `obj.Type()` and the
expression's type usually agree.

Imported package names (`fmt`, `io`, ...) are skipped here to keep the output
focused — they live in the file scope and are covered in lesson 04.

## Things to try

- Print only `Defs` (or only `Uses`).
- Filter out type identifiers to see just values, variables and functions.
- Build a `map[types.Object]int` counting how often each object is used.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `defNames` — names of all objects defined in a file, in source order,
  skipping imported package names.
- `useCount` — number of uses of an object with a given name.

```sh
make exercise-02-identifiers
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
