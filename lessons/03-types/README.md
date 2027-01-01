# Lesson 03 — Types and underlying types

**Source:** [`main.go`](main.go) · **Run:** `make run-03-types`

## What you'll learn

- The difference between a type and its **underlying** type.
- Named types, basic types and composite types, and how to inspect them with
  type switches/assertions on `types.Type`.
- `types.TypeString`, `types.RelativeTo`, and the identity, assignability and
  convertibility predicates `Identical`, `AssignableTo`, `ConvertibleTo`.

## Key APIs

`*types.Named`, `Type.Underlying`, `*types.Struct`, `Struct.Field`,
`Struct.Tag`, `*types.Basic`, `types.Identical`, `types.AssignableTo`,
`types.ConvertibleTo`, `types.TypeString`, `types.RelativeTo`.

## What the output shows

```text
== named types declared in sample ==
Point    underlying=struct{X float64; Y float64}
Rect     underlying=struct{Point; Width float64 "json:\"width\"";...
Counter  underlying=int
Shape    underlying=interface{Area() float64; fmt.Stringer}
Number   underlying=interface{~int | ~int64 | ~float64}
Stack    underlying=struct{items []T}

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

```sh
make exercise-03-types
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
