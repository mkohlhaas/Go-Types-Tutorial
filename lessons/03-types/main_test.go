package main

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRun(t *testing.T) {
	var buf bytes.Buffer
	if err := run(&buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	out := buf.String()

	for _, want := range []string{
		"Counter and int are identical: false",
		"Counter assignable to int:     false (needs a conversion)",
		"Counter convertible to int:    true",
		"Point assignable to Point:     true",
		"absolute Point: gotypes-tutorial/sample.Point",
		"relative Point: Point",
		"Coordinate (*types.Alias) -> Point   identical to RHS: true",
		"Label      (*types.Alias) -> string  identical to RHS: true",
		"Point      not an alias (*types.Named)",
		"Rect field 0: Point   type=Point",
		"Stack field 0: items type=[]T",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestAbbreviate(t *testing.T) {
	const short = "struct{X int; Y int}"
	if got := abbreviate(short); got != short {
		t.Errorf("abbreviate(%q) = %q, want unchanged", short, got)
	}

	long := strings.Repeat("é", 60)
	got := abbreviate(long)
	if !utf8.ValidString(got) {
		t.Errorf("abbreviate produced invalid UTF-8: %q", got)
	}
	if n := len([]rune(got)); n != 48 {
		t.Errorf("abbreviate length = %d runes, want 48", n)
	}
}
