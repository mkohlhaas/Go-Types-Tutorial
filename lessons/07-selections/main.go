// What you'll learn:
//
//   - types.Info.Selections: the meaning of every selector expression
//     x.f (not including qualified identifiers like fmt.Println).
//   - The three selection kinds: field values, method values and
//     method expressions.
//   - The index path used for promoted fields/methods through embedded
//     structs, indirect receiver adaptation, and the type of a selection.
//
// This lesson type-checks a small in-memory program with types.Config
// directly, without go/packages. Lesson 09 explains that setup in detail.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
)

const src = `package main

type Inner struct{ X int }

func (Inner) M() {}

type Outer struct {
	Inner
	Y string
}

func (o *Outer) P() {}

type Stringer interface{ String() string }

type MyString string

func (s MyString) String() string { return string(s) }

func use(o Outer, ptr *Outer, s Stringer) {
	_ = o.X          // field promoted through embedded Inner
	_ = o.M          // method value, promoted through embedding
	_ = ptr.P        // method value, pointer receiver
	_ = o.P          // method value, implicit &o
	Outer.M(o)       // method expression (promoted method takes Outer)
	f := (*Outer).P  // method expression on pointer receiver
	f(ptr)
	g := o.M         // method value captures receiver o
	g()
	_ = s.String()   // method value on an interface value
}
`

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "07-selections:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "snippet.go", src, parser.SkipObjectResolution)
	if err != nil {
		return err
	}

	// Only Selections is needed: each *types.Selection carries the
	// receiver, object, kind, index path and resulting type.
	info := &types.Info{
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	// No imports are used in src, so no Importer is needed.
	conf := types.Config{}
	pkg, err := conf.Check("main", fset, []*ast.File{file}, info)
	if err != nil {
		return err
	}
	qu := types.RelativeTo(pkg)

	// ast.Inspect visits selector expressions in source order.
	ast.Inspect(file, func(n ast.Node) bool {
		selExpr, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		sel := info.Selections[selExpr]
		if sel == nil {
			// Qualified identifiers (pkg.Name) have no Selection.
			return true
		}
		pos := fset.Position(selExpr.Pos())
		fmt.Fprintf(w, "%2d:%-2d %-28s kind=%-10s recv=%-14s obj=%-22s type=%s\n",
			pos.Line, pos.Column,
			types.ExprString(selExpr),
			kindName(sel.Kind()),
			types.TypeString(sel.Recv(), qu),
			objDesc(sel.Obj(), qu),
			types.TypeString(sel.Type(), qu),
		)
		fmt.Fprintf(w, "      index=%v indirect=%v\n", sel.Index(), sel.Indirect())
		return true
	})
	return nil
}

func kindName(k types.SelectionKind) string {
	switch k {
	case types.FieldVal:
		return "FieldVal"
	case types.MethodVal:
		return "MethodVal"
	case types.MethodExpr:
		return "MethodExpr"
	default:
		return "unknown"
	}
}

func objDesc(obj types.Object, qu types.Qualifier) string {
	switch o := obj.(type) {
	case *types.Func:
		return o.Name() + " " + types.TypeString(o.Type(), qu)
	case *types.Var:
		return o.Name() + " " + types.TypeString(o.Type(), qu)
	default:
		return obj.Name()
	}
}
