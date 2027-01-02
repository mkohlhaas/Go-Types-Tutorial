# Lesson 07 — Selections: what `x.f` means

**Source:** [`main.go`](main.go) · **Run:** `make run-07-selections`

## What you'll learn

- `types.Info.Selections`: the meaning of every selector expression `x.f`
  (qualified identifiers like `fmt.Println` are *not* selections).
- The three selection kinds: field values, method values and method
  expressions.
- The index path for promoted fields/methods through embedded structs,
  indirect receiver adaptation, and the type of a selection.

This lesson type-checks a small in-memory program with `types.Config`
directly, without `go/packages`. [Lesson 09](../09-own-checker/README.md)
explains that setup in detail.

## Key APIs

[`Info.Selections`](https://pkg.go.dev/go/types#Info.Selections), [`*types.Selection`](https://pkg.go.dev/go/types#Selection), [`Selection.Kind`](https://pkg.go.dev/go/types#Selection.Kind) ([`types.FieldVal`](https://pkg.go.dev/go/types#FieldVal),
[`types.MethodVal`](https://pkg.go.dev/go/types#MethodVal), [`types.MethodExpr`](https://pkg.go.dev/go/types#MethodExpr)), [`Selection.Recv`](https://pkg.go.dev/go/types#Selection.Recv), [`Selection.Obj`](https://pkg.go.dev/go/types#Selection.Obj),
[`Selection.Index`](https://pkg.go.dev/go/types#Selection.Index), [`Selection.Indirect`](https://pkg.go.dev/go/types#Selection.Indirect), [`Selection.Type`](https://pkg.go.dev/go/types#Selection.Type),
[`types.ExprString`](https://pkg.go.dev/go/types#ExprString).

## What the output shows

```text
21:6  o.X                          kind=FieldVal   recv=Outer          obj=X int                  type=int
      index=[0 0] indirect=false
22:6  o.M                          kind=MethodVal  recv=Outer          obj=M func()               type=func()
      index=[0 0] indirect=false
23:6  ptr.P                        kind=MethodVal  recv=*Outer         obj=P func()               type=func()
      index=[0] indirect=true
24:6  o.P                          kind=MethodVal  recv=Outer          obj=P func()               type=func()
      index=[0] indirect=false
25:2  Outer.M                      kind=MethodExpr recv=Outer          obj=M func()               type=func(Outer)
      index=[0 0] indirect=false
26:7  (*Outer).P                   kind=MethodExpr recv=*Outer         obj=P func()               type=func(o *Outer)
      index=[0] indirect=true
28:7  o.M                          kind=MethodVal  recv=Outer          obj=M func()               type=func()
      index=[0 0] indirect=false
30:6  s.String                     kind=MethodVal  recv=Stringer       obj=String func() string   type=func() string
      index=[0] indirect=false
```

- **FieldVal**: `o.X` selects a field, possibly promoted (`index [0 0]` goes
  through embedded `Inner`).
- **MethodVal**: `o.M` selects a method bound to a receiver; the selection's
  type is the method's signature *without* the receiver (`func()`). Assigning
  it (`g := o.M`) captures the receiver.
- **MethodExpr**: `Outer.M` is an unbound method; its type includes the
  receiver as the first parameter (`func(Outer)`).

## Things to try

- Add a value-receiver method on `Outer` and a pointer-receiver method on
  `Inner`, then see how `Recv` and `Indirect` change.
- Print the type of the selector *expression* from `Info.Types[selExpr]`
  (which includes the receiver) next to `sel.Type()` (which excludes it).
- Replace the inline snippet with a file from `sample` and run the same walk.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `countSelectionKinds` — count selectors in a file by `Selection.Kind`.
- `hasPromoted` — whether any selector resolves through an embedded field.

```sh
make exercise-07-selections
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.

<details>
<summary>Hints</summary>

- Use `ast.Inspect` to find `*ast.SelectorExpr` nodes, then look up
  `info.Selections[selExpr]`. Always guard against `nil` (qualified
  identifiers such as `pkg.Name` have no `Selection`).
- Increment a `map[types.SelectionKind]int` keyed by `sel.Kind()`.
- A selection is promoted when `len(sel.Index()) > 1`: the index path steps
  through at least one embedded field.

</details>
