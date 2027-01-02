# Lesson 09 — Running the type checker yourself

**Source:** [`main.go`](main.go) · **Run:** `make run-09-own-checker`

## What you'll learn

- What `packages.Load` does under the hood: parse Go source into `go/ast`
  files, then run `types.Config.Check` over them.
- How to supply a `types.Importer` and record which packages the type checker
  requests.
- Populating `types.Info` by hand and reading it after `Check`.
- That `Check` returns an error for ill-typed code but still fills in partial
  type information.
- Using `Config.Error` to collect every type error instead of only the first.

## Key APIs

[`parser.ParseFile`](https://pkg.go.dev/go/parser#ParseFile), [`types.Config`](https://pkg.go.dev/go/types#Config), [`types.Config.Check`](https://pkg.go.dev/go/types#Config.Check), [`types.Config.Error`](https://pkg.go.dev/go/types#Config.Error),
[`types.Importer`](https://pkg.go.dev/go/types#Importer), [`importer.Default`](https://pkg.go.dev/go/importer#Default), [`types.Info`](https://pkg.go.dev/go/types#Info), [`types.RelativeTo`](https://pkg.go.dev/go/types#RelativeTo),
[`types.ExprString`](https://pkg.go.dev/go/types#ExprString), [`types.Package.Complete`](https://pkg.go.dev/go/types#Package.Complete).

## What the output shows

```text
== 1. parse the good file ==
parsed package demo with 4 declaration(s)
== 2. type-check it ==
checked example.com/demo, complete=true
importer was asked for: [fmt strings]
== 3. definitions collected in info.Defs ==
   8:6  type   Pair     Pair[A, B any]
   8:11 type   A        A
   8:14 type   B        B
   9:2  var    First    A
  10:2  var    Second   B
  13:6  func   Describe func(p Pair[string, int]) string
  13:15 var    p        Pair[string, int]
  17:6  func   Make     func() Pair[string, int]
== 4. expression types in info.Types ==
  18:9  Pair[string, int]{…} : Pair[string, int]
== 5. a file with a type error ==
  check error: bad.go:3:17: cannot use "not a number" (untyped string constant) as int value in variable declaration
  partial info: Count defined as var
== 6. collecting every error with Config.Error ==
  error: multi.go:3:13: cannot use "one" (untyped string constant) as int value in variable declaration
  error: multi.go:4:16: cannot use 2 (untyped int constant) as string value in variable declaration
```

Points to notice:

- `Config.Importer` is asked only for the two direct imports of the source.
  The default importer reads the compiler's export data, which is fast;
  `importer.ForCompiler(fset, "source", nil)` would instead re-type-check
  dependencies from source when no export data is installed.
- `Info` maps are opt-in: allocate only the maps you need, pass `nil` for the
  rest. `Check` fills the maps you provide.
- On a type error, `Check` returns the first error (with position). Setting
  `Config.Error` to a callback collects *every* error and lets the checker
  continue; the `*types.Package` and `Info` remain partially populated.

## Things to try

- Swap `importer.Default()` for `importer.ForCompiler(fset, "source", nil)`
  and compare speed and behavior.
- Add a third mistake to `multiErrSrc` and confirm `Config.Error` reports all
  three.
- Type-check two files in the same package at once and check that they share
  a package scope.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `checkSource` — parse and type-check a source string, returning the package
  and populated `types.Info` (including partial info on errors).
- `requestedImports` — sorted import paths requested from the importer.

```sh
make exercise-09-own-checker
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.

<details>
<summary>Hints</summary>

- `checkSource` needs a fresh `token.NewFileSet`, `parser.ParseFile`,
  a `types.Info` with allocated `Defs` and `Uses` maps, and
  `types.Config{}.Check`. Return the package and info even when `Check`
  returns an error.
- `requestedImports` reuses the lesson's `recordingImporter` around
  `importer.Default()`, passes it as `Config.Importer`, and sorts `rec.paths`
  with `slices.Sort`.

</details>
