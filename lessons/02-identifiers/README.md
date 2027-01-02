# Lesson 02 — Identifiers: definitions and uses

**Source:** [`main.go`](main.go) · **Run:** `make run-02-identifiers`

## What you'll learn

- That `types.Info` bridges syntax (`go/ast`) and meaning (`go/types`): it
  maps identifiers to objects and expressions to types.
- The difference between a definition (`Defs`) and a use (`Uses`).
- How to walk a loaded package's syntax trees with `ast.Inspect`.
- The other `types.Info` tables: `Implicits`, `Instances` and `InitOrder`.

## Key APIs

[`types.Info`](https://pkg.go.dev/go/types#Info), [`Info.Defs`](https://pkg.go.dev/go/types#Info.Defs), [`Info.Uses`](https://pkg.go.dev/go/types#Info.Uses), [`Info.Types`](https://pkg.go.dev/go/types#Info.Types), [`Info.Implicits`](https://pkg.go.dev/go/types#Info.Implicits),
[`Info.Instances`](https://pkg.go.dev/go/types#Info.Instances), [`Info.InitOrder`](https://pkg.go.dev/go/types#Info.InitOrder), [`ast.Inspect`](https://pkg.go.dev/go/ast#Inspect), [`ast.IsGenerated`](https://pkg.go.dev/go/ast#IsGenerated),
[`token.FileSet.Position`](https://pkg.go.dev/go/token#FileSet.Position), [`types.TypeString`](https://pkg.go.dev/go/types#TypeString).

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
  ...

== implicit objects (Info.Implicits) ==
sample/sample.go:
  import   fmt      -> fmt
  import   io       -> io
  import   strings  -> strings
  case var v        type=Point
  case var v        type=Circle
  case var v        type=Shape

== generic instantiations (Info.Instances) ==
  120:10 Stack    args=[T] type=Stack[T]
  148:20 Stack    args=[int] type=Stack[int]
  152:13 Sum      args=[int] type=func(xs ...int) int

== package initialization order (Info.InitOrder) ==
  Origin         = Point{}
  DefaultStack   = Stack[int]{}
  Total          = Sum(1, 2, 3)
  Join           = strings.Join
```

Every identifier that declares something is in `Defs`: the package clause,
type names, function and method names, fields, parameters, and type
parameters. Every identifier that refers to something is in `Uses`,
including selector fields like `X` in `p.X` and imported package names.
Definitions use `obj.Type()` for their type; for uses, `obj.Type()` and the
expression's type usually agree.

Imported package names (`fmt`, `io`, ...) are skipped in the first section to
keep the output focused — they live in the file scope and are covered in
lesson 04, and they reappear below as `Info.Implicits` entries.

- **`Info.Implicits`** holds objects the checker declares without an explicit
  identifier in the source: import names (`*types.PkgName`) and the
  per-clause variable of a type switch (`DescribeShape` in `sample`).
- **`Info.Instances`** records every generic type or function instantiation,
  whether explicit (`Stack[int]{}`) or inferred at a call site (`Sum(1, 2, 3)`
  infers `T = int`). Notice the generic method receivers also appear, with
  `T` itself as the type argument.
- **`Info.InitOrder`** lists package-level variable initializers in the order
  the compiler evaluates them.

The generated `zz_generated_string.go` is skipped with `ast.IsGenerated` so the
output tracks the hand-written `sample.go`.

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

<details>
<summary>Hints</summary>

- Walk the file with `ast.Inspect`, type-assert nodes to `*ast.Ident`, and
  look them up in `info.Defs` / `info.Uses`.
- For `defNames`, skip objects that are `*types.PkgName` and append the rest
  in visit order.
- `ast.Inspect` visits nodes in source order, which both functions can rely on.

</details>
