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
		"== package scope, detailed ==",
		"Pi            const   value=314159/100000 type=untyped float",
		"Draw          func    func(w io.Writer, shapes ...Shape) error",
		"Join          var     type=func(elems []string, sep string) string",
		"Point         type    Point",
		"== inner scopes (excluding the package scope) ==",
		"(file scope):",
		"(block/function scope):",
		"    fmt      package fmt",
		"    strings  package strings",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}
