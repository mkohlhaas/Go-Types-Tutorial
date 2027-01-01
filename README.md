# Go Types Tutorial

A hands-on tour of Go's `go/types` package: the standard library type checker
that powers the compiler, `go vet`, `gopls`, and tools like `stringer` and
`mockgen`.

The repository is organised as ten lessons. Each lesson is a small, runnable
program that loads a real Go package, inspects it with `go/types`, and prints
what it finds. Every lesson directory has its own `README.md` explaining the
goal, the key APIs, the output, and things to try. Run a lesson and read its
output alongside its comments; `make test` checks the key claims of each
lesson and that the generated file is up to date.

Every lesson also has an optional `exercise.go` / `exercise_test.go` pair
carrying the `exercise` build tag: implement the stubs in `exercise.go`, then
run `make exercise-01-load-package` (or `make exercises` for all of them).
The exercise files are excluded from `make test` until you opt in with the tag.

Or use the Makefile:

```sh
make                                   # list targets and lessons
make run-01-load-package               # run one lesson
make lessons                           # run every lesson in order
make exercise-01-load-package          # run one lesson's exercise tests
make exercises                         # run every lesson's exercise tests
make check                             # gofmt check + build + vet + test
make test                              # run the test suite
make generate                          # regenerate sample/zz_generated_string.go
make fmt                               # gofmt all sources in place
make vet                               # go vet all packages
```

## Why `go/types`?

Go gives you three ways to look at program structure, and they answer
different questions:

| Tool | Works on | Sees | Cannot do |
| --- | --- | --- | --- |
| `reflect` | runtime values | dynamic type, fields, tags, methods | anything about code you did not run; unexported compile-time types |
| `go/ast` | source text | syntax: names, literals, layout | tell `x` in two scopes apart, resolve a selector, know a type |
| **`go/types`** | syntax + declarations | static types, scopes, objects, method sets, interfaces, generics | inspect runtime values |

`go/types` connects syntax to meaning. Given parsed files and an importer it
resolves every identifier to an object, computes every expression's type,
applies assignability and interface satisfaction rules, instantiates generics,
and records all of it in a `types.Info` you can query.

## Prerequisites

- Go 1.26 or newer (developed with Go 1.27).
- Module dependencies only: `golang.org/x/tools/go/packages` (see `go.mod`).
  Run `go mod download` once if your module cache is empty.

## Layout

```text
.
├── go.mod
├── Makefile                    # make run-<lesson>/exercise-<lesson>/lessons/check/test/generate
├── sample/                     # the package every lesson analyzes
│   ├── sample.go
│   └── zz_generated_string.go  # produced by lessons/10-codegen
├── internal/load/              # tiny packages.Load wrapper + printing helpers
└── lessons/
    ├── 01-load-package/
    ├── 02-identifiers/
    ├── 03-types/
    ├── 04-objects-scopes/
    ├── 05-structs-methods/
    ├── 06-interfaces/
    ├── 07-selections/
    ├── 08-generics/
    ├── 09-own-checker/
    └── 10-codegen/
```

`internal/load` finds the repository root from its own source location and
loads `./sample` with syntax trees and full type information, so lessons can
be started from any working directory:

```go
pkg, err := load.Sample() // *packages.Package
pkg.Types                 // *types.Package: the type-checked package
pkg.TypesInfo             // *types.Info: maps, scopes, selections, ...
pkg.Syntax                // []*ast.File that were type-checked
pkg.Fset                  // *token.FileSet for positions
```

## The lessons

| # | Run | What it teaches | Key APIs | README |
| --- | --- | --- | --- | --- |
| 01 | `make run-01-load-package` | Load and type-check a package; list its imports and package scope | `packages.Load`, `Package.Types`, `Scope.Names`, `TypesSizes` | [01](lessons/01-load-package/README.md) |
| 02 | `make run-02-identifiers` | Map every identifier to its object and type by walking syntax | `Info.Defs`, `Uses`, `Types`, `ast.Inspect` | [02](lessons/02-identifiers/README.md) |
| 03 | `make run-03-types` | Named vs underlying types; composite types; identity and convertibility | `Named.Underlying`, `Struct.Field`, `Identical`, `AssignableTo`, `ConvertibleTo` | [03](lessons/03-types/README.md) |
| 04 | `make run-04-objects-scopes` | Concrete object kinds, constant values, lexical scopes | `*types.Var`, `*types.Const`, `*types.Func`, `Info.Scopes` | [04](lessons/04-objects-scopes/README.md) |
| 05 | `make run-05-structs-methods` | Struct fields and tags; value vs pointer method sets; promoted selectors; addressability | `Struct.Tag`, `NewMethodSet`, `LookupFieldOrMethod` | [05](lessons/05-structs-methods/README.md) |
| 06 | `make run-06-interfaces` | Interface method lists, `Implements`, assignability, empty interface, constraint satisfaction | `*types.Interface`, `Implements`, `AssignableTo`, `Satisfies` | [06](lessons/06-interfaces/README.md) |
| 07 | `make run-07-selections` | The meaning of `x.f`: field, method value, method expression; promotion index paths | `Info.Selections`, `Selection.Kind`, `Index`, `Indirect`, `Recv` | [07](lessons/07-selections/README.md) |
| 08 | `make run-08-generics` | Type parameters, instantiation, substituted method sets, constraints and unions | `Named.TypeParams`, `TypeArgs`, `Instantiate`, `*types.Union` | [08](lessons/08-generics/README.md) |
| 09 | `make run-09-own-checker` | What `go/packages` does for you: parse, import, check, collect info, recover from errors | `parser.ParseFile`, `types.Config.Check`, `types.Importer` | [09](lessons/09-own-checker/README.md) |
| 10 | `make run-10-codegen` | Capstone: generate `String()` methods for marked structs from type information | `Info.Defs`, `Struct.Field`, `format.Source`, `go/ast` doc comments | [10](lessons/10-codegen/README.md) |

### The sample package

`sample/` is ordinary compiled Go, kept small but varied on purpose:

- `Point`, `Rect` (embeds `Point`, has struct tags and an unexported field),
  `Circle` — value and pointer receivers, promoted methods.
- `Shape` (an interface embedding `fmt.Stringer`), `Counter` (named `int`),
  constants `Pi` and `MaxShapes`, variables `Origin` and `Join`, functions
  `Draw` and `Sum`.
- `Stack[T any]` and the constraint `Number` (`~int | ~int64 | ~float64`).
- `Project` and `Sprint` carry the `//gotypes:generate` marker for the
  code generator.

## Capstone: code generation from types

`lessons/10-codegen` scans `sample` for struct types whose doc comment
contains the marker `//gotypes:generate`, then writes a `String()` method for
each to `sample/zz_generated_string.go`. Formatting decisions come from the
field types reported by `go/types`, not from reflection:

| Field type | Generated format |
| --- | --- |
| `string`, named strings | `%q` |
| slice | `formatSlice(x.Field)` |
| pointer | `formatPtr(x.Field)` (nil-safe) |
| interface | `%v` |
| everything else | `%v` (uses `String()` if the type has one) |

```sh
make run-10-codegen
```

The generated, gofmt-clean source goes to stdout (the status line goes to
stderr), and the file is written in place. It is committed, so this works
straight away:

```go
p := sample.Project{Name: "gotypes", Stars: 42, Tags: []string{"go", "types"}}
fmt.Println(p)
// Project{Name="gotypes", Stars=42, Tags=[go, types], Lead=<nil>, Optional=<nil>, Owner=(0.0, 0.0), Primary=<nil>}
```

See [`lessons/10-codegen/README.md`](lessons/10-codegen/README.md) for the
walkthrough.

## Where to go next

- `go doc go/types` — the package is unusually well documented; `Config`,
  `Info`, `Type`, and `Selection` are the pages to read first.
- `go doc golang.org/x/tools/go/packages` — how real tools load code,
  including test variants and build tags.
- `golang.org/x/tools/go/analysis` — the framework behind `go vet`; a
  `go/types`-based linter is just an analyzer's `Run` function.
- `golang.org/x/tools/go/ssa` — lift typed ASTs into an SSA IR for deeper
  flow-sensitive analysis.
- Read the source of `golang.org/x/tools/cmd/stringer` for a production
  code generator driven by `go/types` and `go/ast`.
