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
		"== sample/sample.go ==",
		"def type  Point",
		"use type  Point",
		"def const Pi",
		"def func  String",
		"use func  Sprintf",
		"def field X",
		"== implicit objects (Info.Implicits) ==",
		"import   fmt      -> fmt",
		"case var v        type=Point",
		"case var v        type=Circle",
		"case var v        type=Shape",
		"== generic instantiations (Info.Instances) ==",
		"Stack    args=[T] type=Stack[T]",
		"Stack    args=[int] type=Stack[int]",
		"Sum      args=[int] type=func(xs ...int) int",
		"== package initialization order (Info.InitOrder) ==",
		"Origin         = Point{}",
		"DefaultStack   = Stack[int]{}",
		"Total          = Sum(1, 2, 3)",
		"Join           = strings.Join",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}

	// Package names (fmt, io, ...) are deliberately skipped, and the
	// generated file is omitted to keep the output focused.
	for _, unwanted := range []string{"def package", "use package", "zz_generated_string.go"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("output should not contain %q", unwanted)
		}
	}
}

func TestShortName(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"/home/user/repo/sample/sample.go", "sample/sample.go"},
		{"sample/sample.go", "sample/sample.go"},
		{"sample.go", "./sample.go"},
	}
	for _, tc := range cases {
		if got := shortName(tc.path); got != tc.want {
			t.Errorf("shortName(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}
