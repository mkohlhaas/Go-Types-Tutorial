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
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}

	// Check a few package-scope entries regardless of column alignment.
	scopeKinds := map[string]string{"Draw": "func", "Pi": "const", "Stack": "type", "Coordinate": "type"}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if want, ok := scopeKinds[fields[0]]; ok && fields[1] == want {
			delete(scopeKinds, fields[0])
		}
	}
	for name, kind := range scopeKinds {
		t.Errorf("package scope missing %s (%s)", name, kind)
	}

	// Imports must be listed in sorted order.
	fmtAt := strings.Index(out, "path=fmt")
	ioAt := strings.Index(out, "path=io")
	stringsAt := strings.Index(out, "path=strings")
	if !(fmtAt < ioAt && ioAt < stringsAt) {
		t.Errorf("imports not sorted: fmt=%d io=%d strings=%d", fmtAt, ioAt, stringsAt)
	}
}
