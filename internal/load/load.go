// Package load wraps golang.org/x/tools/go/packages so the lessons stay
// short. It also knows how to find the repository root, so lessons can
// be run from any working directory.
package load

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"go/types"

	"golang.org/x/tools/go/packages"
)

// Rel returns a types.Qualifier that omits the package name for objects
// in pkg and shortens every other package to its declared name. It keeps
// printed types short and deterministic.
func Rel(pkg *types.Package) types.Qualifier {
	return func(other *types.Package) string {
		if other == nil || other == pkg {
			return ""
		}
		return other.Name()
	}
}

// Kind returns a short human-readable kind for obj.
func Kind(obj types.Object) string {
	switch o := obj.(type) {
	case *types.Var:
		if o.IsField() {
			return "field"
		}
		return "var"
	case *types.Const:
		return "const"
	case *types.TypeName:
		return "type"
	case *types.Func:
		return "func"
	case *types.Builtin:
		return "builtin"
	case *types.Nil:
		return "nil"
	case *types.PkgName:
		return "package"
	case *types.Label:
		return "label"
	default:
		return "object"
	}
}

// mode asks go/packages for everything go/types needs: syntax trees,
// type information, imports and type sizes.
const mode = packages.NeedName |
	packages.NeedFiles |
	packages.NeedCompiledGoFiles |
	packages.NeedImports |
	packages.NeedTypes |
	packages.NeedSyntax |
	packages.NeedTypesInfo |
	packages.NeedTypesSizes

// Root returns the repository root directory (the one containing go.mod),
// located by walking up from this source file, so lessons work regardless
// of the directory they are started from.
//
// The source path comes from runtime.Caller, so Root does not work when
// the binary is built with -trimpath or moved outside the module tree;
// in that case it falls back to ".".
func Root() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

// SampleDir returns the absolute directory of the sample package.
func SampleDir() string {
	return filepath.Join(Root(), "sample")
}

// Sample loads the sample package. Each lesson calls this (or Package
// with its own pattern) and then inspects the returned package with
// go/types.
func Sample() (*packages.Package, error) {
	return Package("./sample")
}

// Package loads and type-checks the package(s) matched by pattern,
// relative to the repository root. It fails loudly if loading or type
// checking produced errors.
func Package(pattern string) (*packages.Package, error) {
	cfg := &packages.Config{
		Mode: mode,
		Dir:  Root(),
	}
	pkgs, err := packages.Load(cfg, pattern)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", pattern, err)
	}
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages matched %q", pattern)
	}
	if n := packages.PrintErrors(pkgs); n > 0 {
		return nil, fmt.Errorf("%d error(s) while loading %s", n, pattern)
	}
	return pkgs[0], nil
}
