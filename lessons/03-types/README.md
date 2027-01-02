# Lesson 03 — Types and underlying types

**Source:** [`main.go`](main.go) · **Run:** `make run-03-types`

## What you'll learn

- The difference between a type and its **underlying** type.
- Named types, basic types and composite types, and how to inspect them with
  type switches/assertions on `types.Type`.
- `types.TypeString`, `types.RelativeTo`, and the identity, assignability and
  convertibility predicates `Identical`, `AssignableTo`, `ConvertibleTo`.
- Type aliases (`*types.Alias`): how they differ from defined types and how
  `types.Unalias` resolves them.

## Key APIs

[`*types.Named`](https://pkg.go.dev/go/types#Named), [`Type.Underlying`](https://pkg.go.dev/go/types#Type.Underlying), [`*types.Struct`](https://pkg.go.dev/go/types#Struct), [`Struct.Field`](https://pkg.go.dev/go/types#Struct.Field),
[`Struct.Tag`](https://pkg.go.dev/go/types#Struct.Tag), [`*types.Basic`](https://pkg.go.dev/go/types#Basic), [`*types.Alias`](https://pkg.go.dev/go/types#Alias), [`Alias.Rhs`](https://pkg.go.dev/go/types#Alias.Rhs), [`types.Unalias`](https://pkg.go.dev/go/types#Unalias),
[`types.Identical`](https://pkg.go.dev/go/types#Identical), [`types.AssignableTo`](https://pkg.go.dev/go/types#AssignableTo), [`types.ConvertibleTo`](https://pkg.go.dev/go/types#ConvertibleTo),
[`types.TypeString`](https://pkg.go.dev/go/types#TypeString), [`types.RelativeTo`](https://pkg.go.dev/go/types#RelativeTo).

## What the output shows

```text
== named types declared in sample ==
Point    underlying=struct{X float64; Y float64}
Rect     underlying=struct{Point; Width float64 "json:\"width\"";...
Counter  underlying=int
Shape    underlying=interface{Area() float64; fmt.Stringer}
Number   underlying=interface{~int | ~int64 | ~float64}
Stack    underlying=struct{items []T}

== aliases ==
Coordinate (*types.Alias) -> Point   identical to RHS: true
Label      (*types.Alias) -> string  identical to RHS: true
Point      not an alias (*types.Named)

== walking composite types ==
Rect field 0: Point   type=Point    embedded=true tag=""
Rect field 1: Width   type=float64  embedded=false tag="json:\"width\""
...

== basic types and identity ==
Counter and int are identical: false
Counter assignable to int:     false (needs a conversion)
Counter convertible to int:    true
Point assignable to Point:     true
absolute Point: gotypes-tutorial/sample.Point
relative Point: Point
```

A named type is defined by its declaration; `Underlying()` peels off the name
to reveal the structure the compiler works with for representation and
operations. `Counter` is not `int` for identity or assignment, even though
its underlying type is `int` — hence a conversion is required.

An alias (`type Coordinate = Point`) is not a new type: it is `*types.Alias`,
which carries the right-hand side in `Rhs()`. `types.Identical` reports an
alias and the type it names as identical, and `types.Unalias` follows a chain
of aliases to the first non-alias type. Only defined types (`*types.Named`)
introduce a distinct type.

## Things to try

- Write a function `describe(t types.Type) string` that switches on
  `t.Underlying().(type)` and handles `*types.Basic`, `*types.Struct`,
  `*types.Slice`, `*types.Interface`, `*types.Signature`, ...
- Compare `types.ConvertibleTo(rect, shape)` and the reverse.
- Look at what `types.TypeString` does with `nil` vs `types.RelativeTo(pkg)`.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `sameUnderlying` — whether two types have identical underlying types.
- `fieldNames` — field names of a type's underlying struct.
- `convertibleBothWays` — whether two types are mutually convertible.
- `aliasTarget` — the resolved type an alias refers to, or `nil` for
  non-aliases.

```sh
make exercise-03-types
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.

<details>
<summary>Hints</summary>

- `sameUnderlying` compares `a.Underlying()` and `b.Underlying()` with
  `types.Identical`.
- For `fieldNames`, type-assert `t.Underlying()` to `*types.Struct`; return
  `nil` if the assertion fails.
- `convertibleBothWays` calls `types.ConvertibleTo` in both directions.
- For `aliasTarget`, type-assert `t` to `*types.Alias`; if it succeeds return
  `types.Unalias(t)`, otherwise return `nil`.

</details>
