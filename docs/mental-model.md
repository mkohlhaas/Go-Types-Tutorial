# Mental model: from syntax to meaning

A one-page reference to keep beside the lessons. Everything here is
demonstrated somewhere in `lessons/`; the lesson numbers point to where.

## The pipeline

```text
source bytes
   │  go/parser  (parser.SkipObjectResolution for tools)
   ▼
[]*ast.File ──────────────── syntax: nodes, identifiers, positions
   │                          positions resolved through *token.FileSet
   │  types.Config.Check(fset, files, importer, info)
   ▼
*types.Package + *types.Info ── meaning: objects, types, scopes, selections
```

`golang.org/x/tools/go/packages` wraps the whole pipeline (lesson 01);
lesson 09 runs the pieces by hand.

## The layers

| Layer | Owns | Answers |
| --- | --- | --- |
| `go/token` | `Pos` offsets, `FileSet` | where in the source? |
| `go/ast` | nodes, identifiers, literals | what does the text look like? |
| `types.Info` | maps from syntax nodes to semantic data | what does this node mean? |
| `types.Object` | declarations (vars, consts, funcs, types, packages) | what was declared? |
| `types.Type` | the type world | what type is this, and what is allowed? |
| `types.Scope` | lexical nesting | which declaration does a name refer to? |

## `types.Info` at a glance

| Map | Key → Value | Lesson |
| --- | --- | --- |
| `Types` | `ast.Expr` → `TypeAndValue` (type + constant value) | 02, 09 |
| `Defs` | `*ast.Ident` → `Object` it declares (nil for blank/package clause) | 02 |
| `Uses` | `*ast.Ident` → `Object` it refers to | 02 |
| `Implicits` | `*ast.ImportSpec` → `*PkgName`; `*ast.CaseClause` → type-switch `*Var`; anonymous `*ast.Field` → `*Var` | 02 |
| `Instances` | `*ast.Ident` → `Instance{TypeArgs, Type}` for generic types/functions | 02, 08 |
| `Selections` | `*ast.SelectorExpr` → `*Selection` (not for qualified identifiers `pkg.Name`) | 07 |
| `Scopes` | `ast.Node` → `*types.Scope` | 04 |
| `InitOrder` | ordered `[]*Initializer` for package-level vars | 02 |

When you call `types.Config.Check` yourself, a nil map simply means "do not
record that information" (lesson 09); `packages.Load` fills all of them.

## Objects, types, scopes

- **Objects**: `*types.Var` (locals, params, fields when `IsField()`),
  `*types.Const` (carries a `constant.Value`), `*types.Func` (has a
  `*types.Signature`), `*types.TypeName` (has a `types.Type`), `*types.PkgName`
  (has an imported `*types.Package`), `*types.Builtin`, `*types.Nil`,
  `*types.Label`.
- **Scopes**: universe → package → file (imports) → function → block.
  `Scope.Names()` is sorted; `Lookup` looks in one scope, `LookupParent` walks
  outwards.
- **Types**: defined types are `*types.Named` (`Obj()`, `Underlying()`,
  `TypeParams()`, `TypeArgs()` for instances); aliases are `*types.Alias`
  (`Rhs()`, `Origin()`, resolve with `types.Unalias`). Composite types are
  `*types.Struct`, `*types.Interface`, `*types.Pointer`, `*types.Slice`,
  `*types.Signature`, `*types.Union`, ...
- **Predicates** (all in terms of type identity, not spelling):
  `types.Identical`, `types.AssignableTo`, `types.ConvertibleTo`,
  `types.Implements(V, T)` (T must be the `*types.Interface` itself, not a
  named interface — call `Underlying()` first), `types.Satisfies(V, T)` for
  constraint type sets.

## Selectors and method sets

- `x.f` is a `*types.Selection`: `Kind()` is `FieldVal`, `MethodVal` or
  `MethodExpr`; `Index()` is the path through embedded fields; `Indirect()`
  says a pointer was traversed; `Recv()` is the receiver type; `Type()` is the
  selector's type (method expressions include the receiver as first parameter).
- Method set of `T` contains methods with receiver `T`; method set of `*T`
  contains receivers `T` and `*T`. `LookupFieldOrMethod(..., addressable,
  pkg, name)` uses addressability to decide whether `x.M()` may implicitly
  take `&x`.
- For generic types, instantiate first (`types.Instantiate`), then call
  `types.NewMethodSet` on the instantiated type (lesson 08).

## Common pitfalls

1. `token.Pos` is just an offset; always resolve through the `FileSet` that
   produced it.
2. `Underlying()` peels one level of naming; an alias is *identical* to its
   right-hand side, a defined type is not.
3. `Info.Selections` has no entry for qualified identifiers (`fmt.Println`) or
   for plain identifiers; check `nil`.
4. Interfaces returned by the type checker are already complete; call
   `Complete()` only on interfaces you build yourself with `NewInterfaceType`.
5. `types.TypeString(t, nil)` prints full package paths; pass
   `types.RelativeTo(pkg)` or a custom qualifier (as `internal/load.Rel` does)
   for short, stable output.
6. Generics: `Named` is the generic declaration, `Named.TypeArgs()` is only
   populated on instantiated types. `Info.Instances` also records `T` as a
   type argument inside generic method receivers.
7. Generated files can be skipped with `ast.IsGenerated(file)`; when parsing
   source for tools, use `parser.SkipObjectResolution` (the deprecated
   `ast.Object`/`ast.Scope` resolution is syntax-blind).
