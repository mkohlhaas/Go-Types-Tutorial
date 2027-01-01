package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	var buf bytes.Buffer
	if err := run(&buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	out := buf.String()

	for _, want := range []string{
		"Area     func() float64",
		"String   func() string",
		// Rect lacks Area in its value method set; *Rect has it.
		"Rect         false  true      true",
		"*Rect        true   true      true",
		"Counter      false  false     true",
		"Stack[int]   false  false     true",
		"Rect assignable to Shape:  false",
		"*Rect assignable to Shape: true",
		// Counter is allowed by ~int; string is not in Number.
		"Counter  satisfies Number: true",
		"string   satisfies Number: false",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}
