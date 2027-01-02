// What you'll learn:
//
//   - What packages.Load actually does under the hood: parse Go source
//     into go/ast files, then run types.Config.Check over them.
//   - How to supply a types.Importer and record which packages the type
//     checker asks for.
//   - Populating types.Info by hand, and reading it after Check.
//   - That Check returns an error for ill-typed code but still fills in
//     partial type information.
package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
)

// goodSrc is a well-typed self-contained package that imports two
// standard library packages.
const goodSrc = `package demo

import (
	"fmt"
	"strings"
)

type Pair[A, B any] struct {
	First  A
	Second B
}

func Describe(p Pair[string, int]) string {
	return strings.TrimSpace(fmt.Sprintf("%s=%d", p.First, p.Second))
}

func Make() Pair[string, int] {
	return Pair[string, int]{First: "a", Second: 1}
}
`

// badSrc has a deliberate type error.
const badSrc = `package demo

var Count int = "not a number"
`

// multiErrSrc has two deliberate type errors.
const multiErrSrc = `package demo

var A int = "one"
var B string = 2
`

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "09-own-checker:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	fset := token.NewFileSet()

	fmt.Fprintln(w, "== 1. parse the good file ==")
	good, err := parser.ParseFile(fset, "good.go", goodSrc, parser.AllErrors)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "parsed package %s with %d declaration(s)\n", good.Name.Name, len(good.Decls))

	// A custom Importer that records every path the type checker asks
	// for. The default importer reads the compiler's export data, which
	// is fast; importer.ForCompiler(fset, "source", nil) would instead
	// re-type-check dependencies from source and needs no export data.
	rec := &recordingImporter{inner: importer.Default()}

	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Scopes:     make(map[ast.Node]*types.Scope),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}

	conf := types.Config{
		Importer: rec,
	}
	fmt.Fprintln(w, "== 2. type-check it ==")
	pkg, err := conf.Check("example.com/demo", fset, []*ast.File{good}, info)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "checked %s, complete=%v\n", pkg.Path(), pkg.Complete())
	fmt.Fprintf(w, "importer was asked for: %v\n", rec.paths)

	fmt.Fprintln(w, "== 3. definitions collected in info.Defs ==")
	qu := types.RelativeTo(pkg)
	ast.Inspect(good, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		obj := info.Defs[id]
		if obj == nil {
			return true
		}
		pos := fset.Position(id.Pos())
		fmt.Fprintf(w, "  %2d:%-2d %-6s %-8s %s\n", pos.Line, pos.Column,
			kindOf(obj), obj.Name(), types.TypeString(obj.Type(), qu))
		return true
	})

	// Composite literal types are recorded in info.Types even when they
	// are not tied to a definition.
	fmt.Fprintln(w, "== 4. expression types in info.Types ==")
	ast.Inspect(good, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		tv := info.Types[lit]
		pos := fset.Position(lit.Pos())
		fmt.Fprintf(w, "  %2d:%-2d %-20s : %s\n", pos.Line, pos.Column,
			types.ExprString(lit), types.TypeString(tv.Type, qu))
		return true
	})

	fmt.Fprintln(w, "== 5. a file with a type error ==")
	bad, err := parser.ParseFile(fset, "bad.go", badSrc, parser.AllErrors)
	if err != nil {
		return err
	}
	badInfo := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
	badConf := types.Config{}
	_, err = badConf.Check("example.com/demo", fset, []*ast.File{bad}, badInfo)
	// Check returns the first error; the message includes position.
	fmt.Fprintf(w, "  check error: %v\n", err)
	// Partial information is still available in badInfo.
	for id, obj := range badInfo.Defs {
		if obj != nil {
			fmt.Fprintf(w, "  partial info: %s defined as %s\n", id.Name, kindOf(obj))
		}
	}

	// Config.Error is called for every type error, not just the first;
	// Check still returns the first error at the end.
	fmt.Fprintln(w, "== 6. collecting every error with Config.Error ==")
	multi, err := parser.ParseFile(fset, "multi.go", multiErrSrc, parser.AllErrors)
	if err != nil {
		return err
	}
	var collected []error
	collectConf := types.Config{
		Error: func(err error) { collected = append(collected, err) },
	}
	_, _ = collectConf.Check("example.com/demo", fset, []*ast.File{multi}, &types.Info{})
	for _, err := range collected {
		fmt.Fprintf(w, "  error: %v\n", err)
	}
	return nil
}

// recordingImporter wraps a real importer and remembers every import
// path the type checker requested.
type recordingImporter struct {
	inner types.Importer
	paths []string
}

func (r *recordingImporter) Import(path string) (*types.Package, error) {
	r.paths = append(r.paths, path)
	return r.inner.Import(path)
}

func kindOf(obj types.Object) string {
	switch obj.(type) {
	case *types.TypeName:
		return "type"
	case *types.Func:
		return "func"
	case *types.Var:
		return "var"
	case *types.Const:
		return "const"
	default:
		return "object"
	}
}
