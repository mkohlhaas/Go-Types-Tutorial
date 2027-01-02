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
Each lesson README has a collapsible **Hints** block if you get stuck, and
[`docs/mental-model.md`](docs/mental-model.md) is a one-page map of how
`go/ast`, `types.Info`, `types.Object`, `types.Type` and `types.Scope` fit
together.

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

## How to use this tutorial

Work through the lessons in order; each one follows the same loop:

1. **Run it.** `make run-NN-name`, then read the output next to `main.go` and
   the lesson `README.md`.
2. **Read the lesson README.** The *Key APIs* list names what to look up, and
   *What the output shows* explains each line of output.
3. **Do the exercise.** Open `exercise.go`, implement the stubs, and run
   `make exercise-NN-name` (or `make exercises` to run them all and see a
   pass/fail summary). Stuck? Open the **Hints** block in the lesson README.
4. **Experiment.** Try one or two items from *Things to try* before moving on.

Lessons 01–08 build up the core type system, lesson 09 runs the checker by
hand, and lesson 10 is the capstone code generator. After that, use the
[mental model](docs/mental-model.md) as a reference and follow the sibling
tutorials below for the rest of the Go tooling stack.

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
├── docs/
│   └── mental-model.md         # one-page map of syntax, Info, objects, types, scopes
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
| 02 | `make run-02-identifiers` | Map identifiers to objects and types; implicit objects, generic instances, init order | `Info.Defs`, `Uses`, `Types`, `Implicits`, `Instances`, `InitOrder` | [02](lessons/02-identifiers/README.md) |
| 03 | `make run-03-types` | Named vs underlying types; aliases; composite types; identity and convertibility | `Named.Underlying`, `Alias`, `Unalias`, `Struct.Field`, `Identical`, `AssignableTo`, `ConvertibleTo` | [03](lessons/03-types/README.md) |
| 04 | `make run-04-objects-scopes` | Concrete object kinds, constant values, lexical scopes | `*types.Var`, `*types.Const`, `*types.Func`, `Info.Scopes` | [04](lessons/04-objects-scopes/README.md) |
| 05 | `make run-05-structs-methods` | Struct fields and tags; value vs pointer method sets; promoted selectors; addressability | `Struct.Tag`, `NewMethodSet`, `LookupFieldOrMethod` | [05](lessons/05-structs-methods/README.md) |
| 06 | `make run-06-interfaces` | Interface method lists, `Implements`, assignability, empty interface, constraint satisfaction | `*types.Interface`, `Implements`, `AssignableTo`, `Satisfies` | [06](lessons/06-interfaces/README.md) |
| 07 | `make run-07-selections` | The meaning of `x.f`: field, method value, method expression; promotion index paths | `Info.Selections`, `Selection.Kind`, `Index`, `Indirect`, `Recv` | [07](lessons/07-selections/README.md) |
| 08 | `make run-08-generics` | Type parameters, instantiation, substituted method sets, constraints and unions | `Named.TypeParams`, `TypeArgs`, `Instantiate`, `*types.Union` | [08](lessons/08-generics/README.md) |
| 09 | `make run-09-own-checker` | What `go/packages` does for you: parse, import, check, collect info, collect all errors | `parser.ParseFile`, `types.Config.Check`, `types.Config.Error`, `types.Importer` | [09](lessons/09-own-checker/README.md) |
| 10 | `make run-10-codegen` | Capstone: generate `String()` methods for marked structs from type information | `Info.Defs`, `Struct.Field`, `format.Source`, `go/ast` doc comments | [10](lessons/10-codegen/README.md) |

### The sample package

`sample/` is ordinary compiled Go, kept small but varied on purpose:

- `Point`, `Rect` (embeds `Point`, has struct tags and an unexported field),
  `Circle` — value and pointer receivers, promoted methods.
- `Coordinate = Point` and `Label = string` — type aliases (`*types.Alias`).
- `Shape` (an interface embedding `fmt.Stringer`), `Counter` (named `int`),
  constants `Pi` and `MaxShapes`, variables `Origin`, `Join`, `DefaultStack`
  and `Total`, functions `Draw`, `Sum` and `DescribeShape` (a type switch
  that populates `Info.Implicits`, while `DefaultStack` and `Total` populate
  `Info.Instances` and `Info.InitOrder`).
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

## Sibling projects

| Project | Focus |
|---------|-------|
| **Go-Types-Tutorial** (this repo) | `go/types`: identifiers and `Info` maps, objects/scopes, type system, structs/methods, interfaces, selections, generics, aliases, running `types.Config.Check` with an importer, type-driven codegen |
| [Go-Ast-Tutorial](../Go-Ast-Tutorial) | Pure `go/ast` syntax mechanics, standard library only: parsing, walking, inspecting, printing, building, modifying, comments, and syntax-only codegen |
| [Go-Astutil-Tutorial](../Go-Astutil-Tutorial) | `golang.org/x/tools/go/ast/astutil`: import management and safe tree rewriting (`Apply`, `Cursor`, `PathEnclosingInterval`) |
| [Go-Packages-Tutorial](../Go-Packages-Tutorial) | `golang.org/x/tools/go/packages`: loading real packages/modules, build tags, load modes, import graphs, diagnostics, cross-package analysis |

### Go deeper from specific lessons

- Lessons 01, 02 and 09 — parsing, walking and loading packages:
  Go-Ast-Tutorial lessons 01–03 and 08; Go-Packages-Tutorial Phases 1–2.
- Lesson 03 — aliases and types vs syntax: Go-Ast-Tutorial lesson 08 shows
  what syntax alone cannot resolve.
- Lesson 07 — selections are where `go/types` picks up from syntax; compare
  with Go-Ast-Tutorial's identifier-role lesson (08).
- Lesson 10 — syntax-only counterpart: Go-Ast-Tutorial lesson 11 generates a
  `String()` method from the AST alone; compare its limitations with this
  lesson's type-driven approach.
- Rewriting code once types are known: Go-Astutil-Tutorial for import edits
  and `Apply`/`Cursor` rewrites.
- None of the four tutorials covers `go/analysis` or SSA yet.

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
