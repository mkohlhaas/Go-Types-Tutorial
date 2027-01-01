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

## Key APIs

`parser.ParseFile`, `types.Config`, `types.Config.Check`, `types.Importer`,
`importer.ForCompiler`, `types.Info`, `types.RelativeTo`,
`types.ExprString`, `types.Package.Complete`.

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
```

Points to notice:

- `Config.Importer` is asked only for the two direct imports of the source.
  The `"source"` importer type-checks those from source (including the
  standard library), so this lesson needs no prebuilt export data.
- `Info` maps are opt-in: allocate only the maps you need, pass `nil` for the
  rest. `Check` fills the maps you provide.
- On a type error, `Check` returns the first error (with position). You can
  also set `Config.Error` to a callback to collect every error and continue.
  The `*types.Package` and `Info` remain partially populated.

## Things to try

- Compare the `"source"` importer with `importer.Default()` (the gc
  export-data importer): it is much faster when export data is available, but
  it requires that data to be installed.
- Pass `Config.Error` to collect all errors from a file with several mistakes.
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
