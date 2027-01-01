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
		"type param T constraint=any",
		"Stack[int]: args=1 arg0=int",
		"field items has type []int",
		"method set of *Stack[int]:",
		"Len   func() int",
		"Pop   func() (int, bool)",
		"Push  func(v int)",
		"func type param T constraint=Number",
		"signature: func[T Number](xs ...T) T",
		"Sum[int]:   func(xs ...int) int",
		"is method set only: false",
		"union with 3 terms: ~int ~int64 ~float64",
		"Counter  satisfies Number: true",
		"string   satisfies Number: false",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}

	// Instantiating with the wrong number of type arguments must report
	// an error, not print <nil>.
	found := false
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "instantiate with 2 args: ") {
			continue
		}
		found = true
		if strings.HasSuffix(line, "<nil>") {
			t.Errorf("expected an error for wrong arity, got %q", line)
		}
	}
	if !found {
		t.Error("output missing the wrong-arity instantiation line")
	}
}
