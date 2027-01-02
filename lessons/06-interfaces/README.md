# Lesson 06 — Interfaces and satisfaction

**Source:** [`main.go`](main.go) · **Run:** `make run-06-interfaces`

## What you'll learn

- How to get a `*types.Interface` and list its methods.
- `types.Implements` and `types.AssignableTo` for checking whether a type
  satisfies an interface.
- The empty interface (`any`) and interface satisfaction for named types.
- A first look at type constraints with `types.Satisfies` (lesson 08 goes
  deeper).

## Key APIs

[`*types.Interface`](https://pkg.go.dev/go/types#Interface), [`Interface.NumMethods`](https://pkg.go.dev/go/types#Interface.NumMethods), [`Interface.Method`](https://pkg.go.dev/go/types#Interface.Method),
[`types.Implements`](https://pkg.go.dev/go/types#Implements), [`types.AssignableTo`](https://pkg.go.dev/go/types#AssignableTo),
[`types.Universe.Lookup`](https://pkg.go.dev/go/types#Scope.Lookup), [`types.Satisfies`](https://pkg.go.dev/go/types#Satisfies),
[`types.Instantiate`](https://pkg.go.dev/go/types#Instantiate).

## What the output shows

```text
== Shape methods ==
  Area     func() float64
  String   func() string

== does the type implement Shape / fmt.Stringer / any? ==
type         Shape  Stringer  any  
Point        true   true      true 
Circle       true   true      true 
Rect         false  true      true 
*Rect        true   true      true 
Counter      false  false     true 
int          false  false     true 
Stack[int]   false  false     true 

Rect assignable to Shape:  false
*Rect assignable to Shape: true

== Number constraint (unions of type terms) ==
int      satisfies Number: true
int64    satisfies Number: true
float64  satisfies Number: true
Counter  satisfies Number: true
string   satisfies Number: false
```

Why `Rect` is not a `Shape` but `*Rect` is: `Shape` requires both `String()`
and `Area()`. `Rect` gets `String` from the embedded `Point` (value receiver),
but declares `Area` on `*Rect`, so only `*Rect` has both methods. Every type
implements the empty interface `any`.

`Number` is a constraint, not an ordinary interface: its type set is the
union `~int | ~int64 | ~float64`. `Counter` qualifies because its underlying
type is `int` and the union uses the `~` approximation term.

## Things to try

- Add a `Square` type to `sample` with value receivers and check it against
  `Shape`.
- Compare `types.Implements` with `types.AssignableTo` for interface targets.
- Inspect `Number.NumEmbeddeds()` and `Interface.EmbeddedType(0)` as
  `*types.Union`.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them:

- `interfaceMethodNames` — method names of an interface, in go/types order.
- `allSatisfy` — whether every type in a slice satisfies a constraint.

```sh
make exercise-06-interfaces
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.

<details>
<summary>Hints</summary>

- Loop `iface.NumMethods()` and call `iface.Method(i).Name()`.
- `allSatisfy` returns `false` as soon as `types.Satisfies(t, constraint)`
  is false; return `true` if the loop finishes.

</details>
