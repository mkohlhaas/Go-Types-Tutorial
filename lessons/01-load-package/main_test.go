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
		"name:        sample",
		"import path: gotypes-tutorial/sample",
		"files:       2",
		"sizes:       int=",
		"imports:",
		"fmt          path=fmt",
		"strings      path=strings",
		"package scope:",
		"  Draw       func",
		"  Pi         const",
		"  Stack      type",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}

	// Imports must be listed in sorted order.
	fmtAt := strings.Index(out, "path=fmt")
	ioAt := strings.Index(out, "path=io")
	stringsAt := strings.Index(out, "path=strings")
	if !(fmtAt < ioAt && ioAt < stringsAt) {
		t.Errorf("imports not sorted: fmt=%d io=%d strings=%d", fmtAt, ioAt, stringsAt)
	}
}
