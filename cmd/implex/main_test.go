package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/runtime"
)

func TestParseInputValues(t *testing.T) {
	tests := []struct {
		input string
		want  []runtime.Value
	}{
		{"", []runtime.Value{}},
		{"   ", []runtime.Value{}},
		{"5", []runtime.Value{5}},
		{"5,7,10", []runtime.Value{5, 7, 10}},
		{" 0, 10, 100 ", []runtime.Value{0, 10, 100}},
		{"9223372036854775807", []runtime.Value{9223372036854775807}},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got, err := parseInputValues(test.input)
			if err != nil {
				t.Fatalf("parseInputValues(%q) error = %v", test.input, err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("parseInputValues(%q) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}

func TestParseInputValuesRejectsInvalidValues(t *testing.T) {
	for _, input := range []string{
		"-5",
		"-0",
		"+5",
		"5,abc",
		"5,,10",
		",5",
		"5,",
		"9223372036854775808",
	} {
		t.Run(input, func(t *testing.T) {
			if values, err := parseInputValues(input); err == nil {
				t.Fatalf("parseInputValues(%q) = %v, want an error", input, values)
			}
		})
	}
}

func TestRunExecutesProgramAndWritesOutput(t *testing.T) {
	path := writeProgram(t, `
let left = 0;
let right = 0;
read left;
read right;
print left + right;
print left * right;
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"-file", path, "-input", "5, 7"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() exit code = %d, stderr = %q", code, stderr.String())
	}
	if got, want := stdout.String(), "12\n35\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunWithOmittedInput(t *testing.T) {
	path := writeProgram(t, "print 7;")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-file", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("run() exit code = %d, stderr = %q", code, stderr.String())
	}
	if got, want := stdout.String(), "7\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunHelpAndMissingFileFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("help exit code = %d, want 0", code)
	}
	if !strings.Contains(stderr.String(), "Usage: implex") {
		t.Fatalf("help output = %q, want usage", stderr.String())
	}

	stderr.Reset()
	if code := run(nil, &stdout, &stderr); code == 0 {
		t.Fatal("run without -file succeeded")
	}
	if !strings.Contains(stderr.String(), "-file") {
		t.Fatalf("missing-file message = %q", stderr.String())
	}
}

func TestRunReportsInputFileSyntaxAndRuntimeErrors(t *testing.T) {
	validPath := writeProgram(t, "print 1;")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"invalid input", []string{"-file", validPath, "-input", "5,,7"}, "input value 2"},
		{"negative input", []string{"-file", validPath, "-input", "-5"}, "non-negative"},
		{"missing file", []string{"-file", filepath.Join(t.TempDir(), "missing.imp")}, "read source file"},
		{"invalid syntax", []string{"-file", writeProgram(t, "let x = ;")}, "parse error"},
		{"runtime error", []string{"-file", writeProgram(t, "print 1; print missing;")}, "undeclared variable"},
		{"input exhausted", []string{"-file", writeProgram(t, "let x = 0; read x;")}, "input exhausted"},
		{"integer overflow", []string{"-file", writeProgram(t, "print 9223372036854775807 + 1;")}, "integer overflow"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)
			if code == 0 {
				t.Fatal("run() succeeded, want an error exit")
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty on failure", stdout.String())
			}
			if !strings.Contains(stderr.String(), test.want) {
				t.Fatalf("stderr = %q, want it to contain %q", stderr.String(), test.want)
			}
		})
	}
}

func TestRunDoesNotPrintPartialOutputAfterFailure(t *testing.T) {
	path := writeProgram(t, "print 1; print missing;")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-file", path}, &stdout, &stderr); code == 0 {
		t.Fatal("run() succeeded, want runtime error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty when execution fails", stdout.String())
	}
	if !strings.Contains(stderr.String(), "undeclared variable") {
		t.Fatalf("stderr = %q, want runtime error", stderr.String())
	}
}

func writeProgram(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program.imp")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
