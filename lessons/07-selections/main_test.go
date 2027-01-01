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
		"o.X",
		"kind=FieldVal",
		"kind=MethodVal",
		"kind=MethodExpr",
		"(*Outer).P",
		"s.String",
		"index=[0 0] indirect=false",
		"index=[0] indirect=true",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}

	for _, kind := range []string{"FieldVal", "MethodVal", "MethodExpr"} {
		if !strings.Contains(out, "kind="+kind) {
			t.Errorf("output missing selection kind %s", kind)
		}
	}
}
