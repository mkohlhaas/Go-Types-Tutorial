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

[`*types.Named.TypeParams`](https://pkg.go.dev/go/types#Named.TypeParams), [`Named.TypeArgs`](https://pkg.go.dev/go/types#Named.TypeArgs), [`*types.TypeParam`](https://pkg.go.dev/go/types#TypeParam),
[`TypeParam.Constraint`](https://pkg.go.dev/go/types#TypeParam.Constraint), [`types.Instantiate`](https://pkg.go.dev/go/types#Instantiate), [`*types.Signature.TypeParams`](https://pkg.go.dev/go/types#Signature.TypeParams),
[`*types.Interface`](https://pkg.go.dev/go/types#Interface), [`Interface.IsMethodSet`](https://pkg.go.dev/go/types#Interface.IsMethodSet), [`Interface.NumEmbeddeds`](https://pkg.go.dev/go/types#Interface.NumEmbeddeds),
[`Interface.EmbeddedType`](https://pkg.go.dev/go/types#Interface.EmbeddedType), [`*types.Union`](https://pkg.go.dev/go/types#Union), [`Union.Term`](https://pkg.go.dev/go/types#Union.Term), [`UnionTerm.Tilde`](https://pkg.go.dev/go/types#Term.Tilde),
[`types.Satisfies`](https://pkg.go.dev/go/types#Satisfies).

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

<details>
<summary>Hints</summary>

- `named.TypeParams()` has `Len()` and `At(i)`; use `tp.Obj().Name()`.
- `instantiateNamed` calls `types.Instantiate(nil, named, args, true)`,
  returns the error if any, and type-asserts the result to `*types.Named`.
- For `constraintTerms`, loop `NumEmbeddeds()`, type-assert `EmbeddedType(i)`
  to `*types.Union`, then loop `union.Len()`/`union.Term(j)`; prepend `"~"`
  when `term.Tilde()` is true and format the term with `types.TypeString`.

</details>
