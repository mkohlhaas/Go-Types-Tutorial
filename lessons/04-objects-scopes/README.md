# Lesson 04 — Objects and scopes

**Source:** [`main.go`](main.go) · **Run:** `make run-04-objects-scopes`

## What you'll learn

- The concrete kinds of `types.Object`: `*types.Var`, `*types.Const`,
  `*types.Func`, `*types.TypeName`, `*types.PkgName`.
- How constants carry their value (`constant.Value`).
- Lexical scopes: package, file, function and block scopes, walked through
  `types.Info.Scopes`.

## Key APIs

[`types.Object`](https://pkg.go.dev/go/types#Object), [`types.Scope.Names`](https://pkg.go.dev/go/types#Scope.Names), [`Scope.Lookup`](https://pkg.go.dev/go/types#Scope.Lookup), [`Scope.Parent`](https://pkg.go.dev/go/types#Scope.Parent),
[`Info.Scopes`](https://pkg.go.dev/go/types#Info.Scopes), [`*types.Const.Val`](https://pkg.go.dev/go/types#Const.Val), [`constant.Value.ExactString`](https://pkg.go.dev/go/constant#Value.ExactString),
[`*types.Signature`](https://pkg.go.dev/go/types#Signature).

## What the output shows

```text
== package scope, detailed ==
Circle        type    Circle
Coordinate    type    Coordinate
Counter       type    Counter
DefaultStack  var     type=Stack[int]
DescribeShape func    func(s Shape) string
Draw          func    func(w io.Writer, shapes ...Shape) error
Join          var     type=func(elems []string, sep string) string
MaxShapes     const   value=16 type=untyped int
Pi            const   value=314159/100000 type=untyped float
Stack         type    Stack[T any]
Sum           func    func[T Number](xs ...T) T
...

== inner scopes (excluding the package scope) ==
line  10 col  1 (file scope):
    fmt      package fmt
    io       package io
    strings  package strings
line 31 col  1 (block/function scope):
    p        var   Point
...
line 115 col  6 (block/function scope):
    T        type  T
    s        var   *Stack[T]
    v        var   T
```

The scope tree starts at the universe scope (predeclared identifiers),
contains the package scope, then one file scope per file (which is where
imported package names live), then function scopes, then nested block scopes.
Function scopes also contain the type parameters of generic functions.

`Pi` is an untyped constant whose exact value is the rational
`314159/100000` — go/types keeps arbitrary-precision constant values until
they are converted or used.

## Things to try

- Use `scope.LookupParent("Pi", pos)` from inside a function to find which
  enclosing scope owns a name.
- Print `obj.Pos()` and `obj.Pkg()` for each definition.
- Add a shadowed variable in a nested block and watch it appear in the inner
  scope.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `varsInScope` — sorted names of variables declared in a scope.
- `constsInScope` — sorted names of constants declared in a scope.
- `constExactValue` — exact value of a named constant.

```sh
make exercise-04-objects-scopes
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.

<details>
<summary>Hints</summary>

- `scope.Names()` is already sorted; type-switch on `scope.Lookup(name)` to
  keep only `*types.Var` or only `*types.Const`.
- `constExactValue` returns `c.Val().ExactString()` and `true` for a
  `*types.Const`, and `"", false` for anything else.

</details>
