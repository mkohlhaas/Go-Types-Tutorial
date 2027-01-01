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
		// Value method set has only the promoted String; *Rect adds Area.
		"Rect has 1 method(s):",
		"*Rect has 2 method(s):",
		"Circle has 2 method(s):",
		"Area     func() float64   (receiver *Rect)",
		"String   func() string   (receiver Point)",
		// Promoted field lookup: index path [0 0] through embedded Point.
		"Rect.X        -> field X (float64)            index=[0 0] indirect=false",
		"Rect.Area     -> <not found>",
		"Rect.Missing  -> <not found>",
		"addr Rect.Area -> func Area (func() float64)   index=[0] indirect=false",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}
