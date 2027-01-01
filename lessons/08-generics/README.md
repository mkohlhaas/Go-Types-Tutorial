# Lesson 08 — Generics

**Source:** [`main.go`](main.go) · **Run:** `make run-08-generics`

## What you'll learn

- Generic named types: `types.Named.TypeParams` and `TypeArgs`.
- Instantiating a generic type with `types.Instantiate`, and what the
  instantiated type looks like (substituted field and method types).
- Generic functions: `Signature.TypeParams` and a type parameter's
  constraint.
- Constraint interfaces: type terms (`~T`), `*types.Union`, and
  `types.Satisfies`.

## Key APIs

`*types.Named.TypeParams`, `Named.TypeArgs`, `*types.TypeParam`,
`TypeParam.Constraint`, `types.Instantiate`, `*types.Signature.TypeParams`,
`*types.Interface`, `Interface.IsMethodSet`, `Interface.NumEmbeddeds`,
`Interface.EmbeddedType`, `*types.Union`, `Union.Term`, `UnionTerm.Tilde`,
`types.Satisfies`.

## What the output shows

```text
== generic type Stack ==
  type param T constraint=any

Stack[int]: args=1 arg0=int
  field items has type []int
  method set of *Stack[int]:
    Len   func() int
    Pop   func() (int, bool)
    Push  func(v int)

instantiate with 2 args: cannot instantiate gotypes-tutorial/sample.Stack[T any]: got 2 type arguments but have 1 type parameters

== generic function Sum ==
  func type param T constraint=Number
  signature: func[T Number](xs ...T) T
  Sum[int]:   func(xs ...int) int

== constraint Number ==
  is method set only: false
  union with 3 terms: ~int ~int64 ~float64
  int      satisfies Number: true
  int64    satisfies Number: true
  float64  satisfies Number: true
  Counter  satisfies Number: true
  string   satisfies Number: false
```

`types.Instantiate` takes a generic type (or signature) and type arguments
and returns a new type with all references to the type parameters replaced.
The instantiated `Named` remembers its arguments in `TypeArgs()`, while its
`Underlying()` and method set already show the substituted types (`[]int`,
`func(v int)`).

`Number.IsMethodSet()` is `false` because the interface contains a type
union; constraints with type terms cannot be used as ordinary value types.

## Things to try

- Instantiate `Stack` with a `Point` and print the method set again.
- Instantiate `Stack` with `Counter` and check `stack.TypeArgs().At(0)`.
- Try `types.Instantiate` with `validate = false` and see whether invalid
  arguments are accepted.
- Inspect `Sum`'s instantiated signature with `types.Instantiate` and variable
  length parameters.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `typeParamNames` — names of a generic named type's type parameters.
- `instantiateNamed` — instantiate a generic named type, returning an error
  for invalid type arguments.
- `constraintTerms` — union terms of a constraint, with `~` for approximate
  terms.

```sh
make exercise-08-generics
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
