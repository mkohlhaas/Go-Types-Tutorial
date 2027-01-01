package sample_test

import (
	"fmt"
	"testing"

	"gotypes-tutorial/sample"
)

// Compile-time checks of the relationships the lessons inspect.
var (
	_ fmt.Stringer = sample.Point{}
	_ fmt.Stringer = sample.Circle{}
	_ fmt.Stringer = sample.Rect{} // promoted from embedded Point
	_ sample.Shape = sample.Point{}
	_ sample.Shape = sample.Circle{}
	_ sample.Shape = (*sample.Rect)(nil)
)

// TestProjectString pins the example output shown in the README.
func TestProjectString(t *testing.T) {
	p := sample.Project{Name: "gotypes", Stars: 42, Tags: []string{"go", "types"}}
	got := fmt.Sprint(p)
	want := `Project{Name="gotypes", Stars=42, Tags=[go, types], Lead=<nil>, Optional=<nil>, Owner=(0.0, 0.0), Primary=<nil>}`
	if got != want {
		t.Errorf("Project.String() =\n  %s\nwant:\n  %s", got, want)
	}
}

func TestSprintString(t *testing.T) {
	got := fmt.Sprint(sample.Sprint{Name: "sprint"})
	want := `Sprint{Name="sprint", Done=false}`
	if got != want {
		t.Errorf("Sprint.String() = %s, want %s", got, want)
	}
}

func TestStackAndSum(t *testing.T) {
	var s sample.Stack[int]
	s.Push(1)
	s.Push(2)
	if s.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", s.Len())
	}
	if v, ok := s.Pop(); !ok || v != 2 {
		t.Errorf("Pop() = (%d, %v), want (2, true)", v, ok)
	}
	if v, ok := s.Pop(); !ok || v != 1 {
		t.Errorf("Pop() = (%d, %v), want (1, true)", v, ok)
	}
	if _, ok := s.Pop(); ok {
		t.Error("Pop() on empty stack reported ok")
	}
	if got := sample.Sum(1, 2, 3); got != 6 {
		t.Errorf("Sum(1, 2, 3) = %d, want 6", got)
	}
}
