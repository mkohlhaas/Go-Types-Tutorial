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
		"parsed package demo with 4 declaration(s)",
		"checked example.com/demo, complete=true",
		"importer was asked for: [fmt strings]",
		"== 3. definitions collected in info.Defs ==",
		"type   Pair     Pair[A, B any]",
		"Pair[string, int]{…} : Pair[string, int]",
		"check error:",
		"partial info: Count defined as var",
		"== 6. collecting every error with Config.Error ==",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}

	// Section 6 should report both errors in multiErrSrc.
	errorLines := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "  error: ") {
			errorLines++
			if !strings.Contains(line, "multi.go:") {
				t.Errorf("collected error missing position: %q", line)
			}
		}
	}
	if errorLines != 2 {
		t.Errorf("Config.Error collected %d errors, want 2", errorLines)
	}

	// The deliberately ill-typed file must report a non-nil error.
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "check error: ") {
			continue
		}
		if strings.HasSuffix(line, "<nil>") {
			t.Errorf("expected a type-check error, got %q", line)
		}
	}
}
