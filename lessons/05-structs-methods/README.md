# Lesson 05 — Structs, method sets and lookup

**Source:** [`main.go`](main.go) · **Run:** `make run-05-structs-methods`

## What you'll learn

- Reading struct fields, tags and embedding with `*types.Struct`.
- The difference between the method set of a type `T` and of `*T`.
- `types.NewMethodSet` for listing methods, including promoted ones.
- `types.LookupFieldOrMethod` for resolving a selector by name, including
  promotion through embedded fields and addressability.

## Key APIs

[`*types.Struct`](https://pkg.go.dev/go/types#Struct), [`Struct.NumFields`](https://pkg.go.dev/go/types#Struct.NumFields), [`Struct.Field`](https://pkg.go.dev/go/types#Struct.Field), [`Struct.Tag`](https://pkg.go.dev/go/types#Struct.Tag),
[`Var.Embedded`](https://pkg.go.dev/go/types#Var.Embedded), [`types.NewMethodSet`](https://pkg.go.dev/go/types#NewMethodSet), [`MethodSet.Len`](https://pkg.go.dev/go/types#MethodSet.Len), [`MethodSet.At`](https://pkg.go.dev/go/types#MethodSet.At),
[`types.LookupFieldOrMethod`](https://pkg.go.dev/go/types#LookupFieldOrMethod), [`Signature.Recv`](https://pkg.go.dev/go/types#Signature.Recv).

## What the output shows

```text
== Rect fields ==
  Point   type=Point    embedded=true  tag=""
  Width   type=float64  embedded=false tag="json:\"width\""
  Height  type=float64  embedded=false tag="json:\"height\""
  label   type=string   embedded=false tag=""

== method sets ==
  Rect has 1 method(s):
    String   func() string   (receiver Point)
  *Rect has 2 method(s):
    Area     func() float64   (receiver *Rect)
    String   func() string   (receiver Point)
  Circle has 2 method(s):
    Area     func() float64   (receiver Circle)
    String   func() string   (receiver Circle)

== LookupFieldOrMethod on Rect ==
  Rect.Width    -> field Width (float64)        index=[1] indirect=false
  Rect.X        -> field X (float64)            index=[0 0] indirect=false
  Rect.label    -> field label (string)         index=[3] indirect=false
  Rect.String   -> func String (func() string)  index=[0 0] indirect=false
  Rect.Area     -> <not found>
  Rect.Missing  -> <not found>
  (addressable Rect allows pointer-receiver methods:)
  addr Rect.Area -> func Area (func() float64)   index=[0] indirect=false
```

Key points:

- `Rect.Area` has a pointer receiver, so it belongs to `*Rect`'s method set,
  not `Rect`'s. `String` comes from the embedded `Point` (value receiver) and
  is promoted into both.
- The `index` is the path through embedded fields: `[0 0]` means "field 0
  (`Point`), then field 0 (`X`)".
- `LookupFieldOrMethod(Rect, false, ...)` cannot find pointer-receiver `Area`;
  with `addressable = true` (as for a local variable `r`, where `r.Area()`
  means `(&r).Area()`), it succeeds.
- `indirect` reports whether a pointer was traversed to reach the object.

## Things to try

- Look up `"X"` on `*Rect` and compare `index`/`indirect` with `Rect`.
- List the method set of `Circle` and of `*Circle` — they match because both
  methods have value receivers.
- Pass `nil` instead of `pkg.Types` as the package argument and see unexported
  `label` disappear.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `methodNames` — method names in a type's method set.
- `fieldTags` — map of struct field names to their tags.

```sh
make exercise-05-structs-methods
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.

<details>
<summary>Hints</summary>

- `types.NewMethodSet(t)` has `Len()` and `At(i)`; each selection's
  `Obj().Name()` is the method name.
- For `fieldTags`, type-assert `t.Underlying()` to `*types.Struct`, loop
  `NumFields()`, and pair `Field(i).Name()` with `Tag(i)`.

</details>
