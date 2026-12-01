package tests

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	goruntime "runtime"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/interpreter"
	"github.com/zakiraghakishiyev/implex/internal/lexer"
	"github.com/zakiraghakishiyev/implex/internal/parser"
	iruntime "github.com/zakiraghakishiyev/implex/internal/runtime"
)

func TestExamplePrograms(t *testing.T) {
	_, currentFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("could not locate integration test source file")
	}
	examplesDir := filepath.Join(filepath.Dir(currentFile), "..", "examples")

	tests := []struct {
		name  string
		file  string
		input []iruntime.Value
		want  []iruntime.Value
	}{
		{"addition", "addition.imp", []iruntime.Value{5, 7}, []iruntime.Value{12}},
		{"addition zero", "addition.imp", []iruntime.Value{0, 0}, []iruntime.Value{0}},
		{"addition multiple", "addition.imp", []iruntime.Value{100, 250}, []iruntime.Value{350}},
		{"half even", "half.imp", []iruntime.Value{10}, []iruntime.Value{5}},
		{"half odd", "half.imp", []iruntime.Value{9}, []iruntime.Value{4}},
		{"half zero", "half.imp", []iruntime.Value{0}, []iruntime.Value{0}},
		{"half one", "half.imp", []iruntime.Value{1}, []iruntime.Value{0}},
		{"half two", "half.imp", []iruntime.Value{2}, []iruntime.Value{1}},
		{"half large odd", "half.imp", []iruntime.Value{99}, []iruntime.Value{49}},
		{"factorial five", "factorial.imp", []iruntime.Value{5}, []iruntime.Value{120}},
		{"factorial zero", "factorial.imp", []iruntime.Value{0}, []iruntime.Value{1}},
		{"factorial one", "factorial.imp", []iruntime.Value{1}, []iruntime.Value{1}},
		{"factorial two", "factorial.imp", []iruntime.Value{2}, []iruntime.Value{2}},
		{"factorial three", "factorial.imp", []iruntime.Value{3}, []iruntime.Value{6}},
		{"factorial ten", "factorial.imp", []iruntime.Value{10}, []iruntime.Value{3628800}},
		{"fibonacci zero", "fibonacci.imp", []iruntime.Value{0}, []iruntime.Value{0}},
		{"fibonacci one", "fibonacci.imp", []iruntime.Value{1}, []iruntime.Value{1}},
		{"fibonacci two", "fibonacci.imp", []iruntime.Value{2}, []iruntime.Value{1}},
		{"fibonacci three", "fibonacci.imp", []iruntime.Value{3}, []iruntime.Value{2}},
		{"fibonacci five", "fibonacci.imp", []iruntime.Value{5}, []iruntime.Value{5}},
		{"fibonacci ten", "fibonacci.imp", []iruntime.Value{10}, []iruntime.Value{55}},
		{"fibonacci fifteen", "fibonacci.imp", []iruntime.Value{15}, []iruntime.Value{610}},
		{"scope shadowing", "scoping.imp", nil, []iruntime.Value{70, 100}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(examplesDir, test.file))
			if err != nil {
				t.Fatal(err)
			}
			output, err := executeSource(string(source), test.input)
			if err != nil {
				t.Fatalf("execute example: %v", err)
			}
			if !reflect.DeepEqual(output, test.want) {
				t.Fatalf("output = %v, want %v", output, test.want)
			}
		})
	}
}

func TestExecuteSourceErrorsAndMultipleOutput(t *testing.T) {
	output, err := executeSource("print 2; print 4; print 8;", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []iruntime.Value{2, 4, 8}; !reflect.DeepEqual(output, want) {
		t.Fatalf("multiple output = %v, want %v", output, want)
	}

	tests := []struct {
		name   string
		source string
		input  []iruntime.Value
		want   error
	}{
		{"missing input", "let x = 0; read x;", nil, iruntime.ErrInputExhausted},
		{"invalid syntax", "let x = ;", nil, nil},
		{"runtime error", "print missing;", nil, iruntime.ErrUndeclaredVariable},
		{"overflow", "print 9223372036854775807 + 1;", nil, iruntime.ErrIntegerOverflow},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := executeSource(test.source, test.input)
			if test.want != nil && !errors.Is(err, test.want) {
				t.Fatalf("executeSource() error = %v, want %v", err, test.want)
			}
			if test.want == nil && err == nil {
				t.Fatal("executeSource() succeeded, want parse error")
			}
		})
	}
}

func TestExecuteArithmeticOperatorsInPrograms(t *testing.T) {
	source := `
let x = 10 / 2;
let y = 2 ^ 3;
print x;
print y;
print x + y;
let combined = 0;
combined = x / 5 + y ^ 0;
print combined;
print 2 + 3 * 4;
print 10 / 2 * 3;
print 2 ^ 3 ^ 2;
print 2 * 3 ^ 2;
print 20 / 5 + 2;
print -2 ^ 2;
print (-2) ^ 2;
print (2 + 3) ^ 2;

let i = 0;
while i < 2 ^ 2 {
    i = i + 1;
}
if i / 2 == 2 {
    print i ^ 2;
} else {
    print 0;
}
`
	output, err := executeSource(source, nil)
	if err != nil {
		t.Fatalf("execute arithmetic program: %v", err)
	}
	want := []iruntime.Value{5, 8, 13, 2, 14, 15, 512, 18, 6, -4, 4, 25, 16}
	if !reflect.DeepEqual(output, want) {
		t.Fatalf("output = %v, want %v", output, want)
	}
}

func TestExecuteDivisionAndExponentiationRuntimeErrors(t *testing.T) {
	for _, test := range []struct {
		name   string
		source string
		want   error
	}{
		{"division by zero", "print 10 / 0;", iruntime.ErrDivisionByZero},
		{"negative exponent", "print 2 ^ -1;", iruntime.ErrNegativeExponent},
		{"division overflow", "print -9223372036854775808 / -1;", iruntime.ErrIntegerOverflow},
		{"power overflow", "print 2 ^ 63;", iruntime.ErrIntegerOverflow},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := executeSource(test.source, nil)
			if !errors.Is(err, test.want) {
				t.Fatalf("executeSource() error = %v, want %v", err, test.want)
			}
		})
	}
}

func executeSource(source string, input []iruntime.Value) ([]iruntime.Value, error) {
	tokens, err := lexer.New(source).Tokenize()
	if err != nil {
		return nil, err
	}
	program, err := parser.New(tokens).ParseProgram()
	if err != nil {
		return nil, err
	}
	state := iruntime.NewRuntime(input)
	if err := interpreter.NewEvaluator(state).EvalProgram(program); err != nil {
		return state.OutputValues(), err
	}
	return state.OutputValues(), nil
}
