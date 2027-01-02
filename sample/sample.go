// Package sample is the subject package that every lesson in this
// repository analyzes. It deliberately contains a bit of everything
// go/types has to reason about: structs, embedding, tags, interfaces,
// methods (value and pointer receivers), constants, variables, functions
// and generics.
//
// The lessons under ../lessons load this package with go/packages and
// inspect it with go/types. It is ordinary, compiled Go so the lessons
// run quickly and offline.
package sample

import (
	"fmt"
	"io"
	"strings"
)

// Shape is implemented by every drawable shape in this package.
// It embeds fmt.Stringer and adds Area.
type Shape interface {
	fmt.Stringer
	Area() float64
}

// Point is a simple comparable value type.
type Point struct {
	X, Y float64
}

// String implements fmt.Stringer with a value receiver.
func (p Point) String() string { return fmt.Sprintf("(%.1f, %.1f)", p.X, p.Y) }

// Area satisfies Shape; a point has no area.
func (p Point) Area() float64 { return 0 }

// Coordinate is an alias for Point, not a new type: Coordinate and Point
// are identical. go/types represents it as a *types.Alias.
type Coordinate = Point

// Label is an alias for the predeclared string type.
type Label = string

// Origin is a package-level variable.
var Origin = Point{}

// Pi and MaxShapes are package-level constants.
const (
	Pi        = 3.14159
	MaxShapes = 16
)

// Counter is a named integer type with a pointer-receiver method.
type Counter int

// Inc increments the counter in place.
func (c *Counter) Inc() { *c++ }

// Rect embeds Point, so Point's String and Area methods are promoted to
// Rect. Rect declares its own Area (pointer receiver, shadowing the
// promoted one) and one unexported field.
type Rect struct {
	Point
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	label  string
}

// Area overrides the promoted Point.Area for rectangles.
func (r *Rect) Area() float64 { return r.Width * r.Height }

// Circle holds a Point and implements Shape with value receivers.
type Circle struct {
	Center Point
	Radius float64
}

// Area implements Shape.
func (c Circle) Area() float64 { return Pi * c.Radius * c.Radius }

// String implements fmt.Stringer.
func (c Circle) String() string {
	return fmt.Sprintf("circle %s r=%.1f", c.Center, c.Radius)
}

// Project exercises the code generator's field handling: a string, an
// int, a slice, pointers to named and basic types, and a struct field.
//
//gotypes:generate
type Project struct {
	Name     string
	Stars    int
	Tags     []string
	Lead     *Counter
	Optional *string
	Owner    Rect
	Primary  Shape
}

// Sprint is a second marked struct, showing that the code generator
// handles more than one type per run.
//
//gotypes:generate
type Sprint struct {
	Name string
	Done bool
}

// Number is a constraint: the underlying type must be int, int64 or
// float64 (the tilde admits named types such as Counter).
type Number interface {
	~int | ~int64 | ~float64
}

// Stack is a generic LIFO stack.
type Stack[T any] struct {
	items []T
}

// Push adds v to the top of the stack.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop removes and returns the top of the stack. The zero value of T is
// returned when the stack is empty.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Len reports the number of elements on the stack.
func (s *Stack[T]) Len() int { return len(s.items) }

// Sum adds any Number of arguments.
func Sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// DefaultStack is a concrete Stack[int], so the type checker records an
// implicit instantiation of Stack in types.Info.Instances.
var DefaultStack = Stack[int]{}

// Total calls Sum with inferred type arguments; the call is recorded in
// types.Info.Instances and its initializer in types.Info.InitOrder.
var Total = Sum(1, 2, 3)

// Draw writes a one-line description of each shape to w and stops at
// the first write error.
func Draw(w io.Writer, shapes ...Shape) error {
	for _, s := range shapes {
		if _, err := fmt.Fprintf(w, "%s area=%.2f\n", s, s.Area()); err != nil {
			return err
		}
	}
	return nil
}

// DescribeShape reports the concrete shape behind s using a type switch,
// so types.Info.Implicits records a per-case variable for each clause.
func DescribeShape(s Shape) string {
	switch v := s.(type) {
	case Point:
		return fmt.Sprintf("point at %s", v)
	case Circle:
		return fmt.Sprintf("circle at %s", v.Center)
	default:
		return fmt.Sprintf("shape %s", v)
	}
}

// Join is a package-level variable holding a function value.
var Join = strings.Join
