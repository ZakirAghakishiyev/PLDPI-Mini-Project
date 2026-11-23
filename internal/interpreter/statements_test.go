package interpreter

import (
	"errors"
	"reflect"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/ast"
	"github.com/zakiraghakishiyev/implex/internal/lexer"
	"github.com/zakiraghakishiyev/implex/internal/parser"
	"github.com/zakiraghakishiyev/implex/internal/runtime"
)

func TestSkipLeavesRuntimeStateUnchanged(t *testing.T) {
	state := runtime.NewRuntime([]runtime.Value{9})
	if err := state.Declare("x", 5); err != nil {
		t.Fatal(err)
	}
	beforeOutput := state.OutputValues()
	if err := NewEvaluator(state).EvalStatement(&ast.SkipStmt{}); err != nil {
		t.Fatalf("EvalStatement(skip) error = %v", err)
	}
	assertRuntimeValue(t, state, "x", 5)
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after skip = %d, want 1", got)
	}
	if got := state.OutputValues(); !reflect.DeepEqual(got, beforeOutput) {
		t.Fatalf("output after skip = %v, want %v", got, beforeOutput)
	}
	if input, err := state.ReadInput(); err != nil || input != 9 {
		t.Fatalf("input after skip = %d, %v; want 9, nil", input, err)
	}
}

func TestDeclarationAndAssignmentExecution(t *testing.T) {
	state, err := executeSource(t, `let x = 10; x = x + 5; print x;`, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertRuntimeValue(t, state, "x", 15)
	assertOutput(t, state, 15)

	if _, err := executeSource(t, `let x = 1; let x = 2;`, nil); !errors.Is(err, runtime.ErrDuplicateDeclaration) {
		t.Fatalf("duplicate declaration error = %v, want ErrDuplicateDeclaration", err)
	}
	if _, err := executeSource(t, `x = 2;`, nil); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("assignment error = %v, want ErrUndeclaredVariable", err)
	}
}

func TestDeclarationAndAssignmentEvaluateBeforeUpdatingState(t *testing.T) {
	state := runtime.NewRuntime(nil)
	if err := NewEvaluator(state).EvalStatement(&ast.VarDeclStmt{
		Name:        "x",
		Initializer: &ast.VariableExpr{Name: "missing"},
	}); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("declaration error = %v, want initializer error", err)
	}
	if _, err := state.Lookup("x"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("failed declaration created x: %v", err)
	}

	if err := state.Declare("x", 10); err != nil {
		t.Fatal(err)
	}
	if err := NewEvaluator(state).EvalStatement(&ast.AssignStmt{
		Name:  "x",
		Value: &ast.VariableExpr{Name: "missing"},
	}); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("assignment error = %v, want expression error", err)
	}
	assertRuntimeValue(t, state, "x", 10)
}

func TestReadExecutionAndInputErrors(t *testing.T) {
	state, err := executeSource(t, "let x = 0; let y = 0; read x; read y; print x + y;", []runtime.Value{15, 30})
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state, 45)
	assertRuntimeValue(t, state, "x", 15)
	assertRuntimeValue(t, state, "y", 30)

	state = runtime.NewRuntime([]runtime.Value{7})
	if err := NewEvaluator(state).EvalStatement(&ast.ReadStmt{Name: "missing"}); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("read undeclared variable error = %v, want ErrUndeclaredVariable", err)
	}
	if input, err := state.ReadInput(); err != nil || input != 7 {
		t.Fatalf("read consumed input for an undeclared target: %d, %v", input, err)
	}

	state = runtime.NewRuntime(nil)
	if err := state.Declare("x", 2); err != nil {
		t.Fatal(err)
	}
	if err := NewEvaluator(state).EvalStatement(&ast.ReadStmt{Name: "x"}); !errors.Is(err, runtime.ErrInputExhausted) {
		t.Fatalf("read error = %v, want ErrInputExhausted", err)
	}
	assertRuntimeValue(t, state, "x", 2)
}

func TestPrintAppendsValuesInOrderAndOnlyOnSuccess(t *testing.T) {
	state, err := executeSource(t, "print 10; print 20; print 30;", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state, 10, 20, 30)

	state = runtime.NewRuntime(nil)
	evaluator := NewEvaluator(state)
	err = evaluator.EvalStatement(&ast.PrintStmt{
		Expression: &ast.VariableExpr{Name: "missing"},
	})
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("failed print error = %v, want ErrUndeclaredVariable", err)
	}
	assertOutput(t, state)
}

func TestSequentialExecutionStopsAtFirstError(t *testing.T) {
	state, err := executeSource(t, `
let x = 10;
x = x + 5;
print x;
x = missing;
print 100;
`, nil)
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("execution error = %v, want ErrUndeclaredVariable", err)
	}
	assertRuntimeValue(t, state, "x", 15)
	assertOutput(t, state, 15)

	state = runtime.NewRuntime(nil)
	sequence := &ast.SequenceStmt{Statements: []ast.Stmt{
		&ast.VarDeclStmt{Name: "x", Initializer: &ast.IntLiteral{Value: 3}},
		&ast.PrintStmt{Expression: &ast.VariableExpr{Name: "x"}},
		&ast.AssignStmt{Name: "missing", Value: &ast.IntLiteral{Value: 0}},
		&ast.PrintStmt{Expression: &ast.IntLiteral{Value: 99}},
	}}
	err = NewEvaluator(state).EvalStatement(sequence)
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("sequence execution error = %v, want ErrUndeclaredVariable", err)
	}
	assertRuntimeValue(t, state, "x", 3)
	assertOutput(t, state, 3)
}

func TestBlocksCreateScopesAndPreserveOuterChanges(t *testing.T) {
	state, err := executeSource(t, `
let x = 1;
{
    let x = 2;
    let bonus = 20;
    {
        x = x + 1;
    }
    print x + bonus;
}
print x;
`, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state, 23, 1)
	assertRuntimeValue(t, state, "x", 1)
	if _, err := state.Lookup("bonus"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("block-local bonus escaped its scope: %v", err)
	}
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after blocks = %d, want 1", got)
	}

	state, err = executeSource(t, "let x = 10; { x = 25; } print x;", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertRuntimeValue(t, state, "x", 25)
	assertOutput(t, state, 25)
}

func TestBlockScopeRestoredAfterErrors(t *testing.T) {
	state, err := executeSource(t, `
let outer = 1;
{
    let local = 2;
    {
        print missing;
    }
}
`, nil)
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("block execution error = %v, want ErrUndeclaredVariable", err)
	}
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after block error = %d, want 1", got)
	}
	assertRuntimeValue(t, state, "outer", 1)
	if _, err := state.Lookup("local"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("failed block leaked local: %v", err)
	}
}

func TestConditionalBranchesAndScopes(t *testing.T) {
	state, err := executeSource(t, `
let x = 10;
if x > 5 {
    let result = 100;
    print result;
} else {
    print missing;
}
`, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state, 100)
	if _, err := state.Lookup("result"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("then-branch local escaped: %v", err)
	}

	state, err = executeSource(t, `
let x = 3;
if x > 5 {
    print missing;
} else {
    let result = 200;
    print result;
}
`, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state, 200)
	if _, err := state.Lookup("result"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("else-branch local escaped: %v", err)
	}

	state, err = executeSource(t, "if false { print 1; }", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state)
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after conditional = %d, want 1", got)
	}
}

func TestConditionalErrorPropagatesAndPopsScope(t *testing.T) {
	state, err := executeSource(t, "if true { let local = 1; print missing; } else { skip; }", nil)
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("conditional error = %v, want ErrUndeclaredVariable", err)
	}
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after conditional error = %d, want 1", got)
	}
	if _, err := state.Lookup("local"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("failed branch leaked local: %v", err)
	}
}

func TestWhileLoopsAndFreshIterationScopes(t *testing.T) {
	state, err := executeSource(t, `
let counter = 3;
while counter > 0 {
    print counter;
    counter = counter - 1;
}
`, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state, 3, 2, 1)
	assertRuntimeValue(t, state, "counter", 0)
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after loop = %d, want 1", got)
	}

	state, err = executeSource(t, `
let i = 0;
while i < 3 {
    let temporary = i + 10;
    print temporary;
    i = i + 1;
}
`, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertOutput(t, state, 10, 11, 12)
	assertRuntimeValue(t, state, "i", 3)
	if _, err := state.Lookup("temporary"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("loop-local variable escaped: %v", err)
	}
}

func TestWhileFalseAndLoopErrors(t *testing.T) {
	state, err := executeSource(t, "let x = 0; while false { x = 1; print 5; }", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertRuntimeValue(t, state, "x", 0)
	assertOutput(t, state)

	state, err = executeSource(t, "let i = 0; while true { let local = 1; print missing; }", nil)
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("loop error = %v, want ErrUndeclaredVariable", err)
	}
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after loop error = %d, want 1", got)
	}
	assertRuntimeValue(t, state, "i", 0)
	if _, err := state.Lookup("local"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("failed iteration leaked local: %v", err)
	}
	assertOutput(t, state)
}

func TestInputAndOutputStateSurviveBlockError(t *testing.T) {
	state, err := executeSource(t, `
let x = 0;
{
    read x;
    print missing;
}
`, []runtime.Value{42})
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("block error = %v, want ErrUndeclaredVariable", err)
	}
	assertRuntimeValue(t, state, "x", 42)
	if _, err := state.ReadInput(); !errors.Is(err, runtime.ErrInputExhausted) {
		t.Fatalf("input was not consumed in failed block: %v", err)
	}
	if got := state.ScopeDepth(); got != 1 {
		t.Fatalf("scope depth after block error = %d, want 1", got)
	}
}

func executeSource(t *testing.T, source string, input []runtime.Value) (*runtime.Runtime, error) {
	t.Helper()
	tokens, err := lexer.New(source).Tokenize()
	if err != nil {
		t.Fatalf("lex source: %v", err)
	}
	program, err := parser.New(tokens).ParseProgram()
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	state := runtime.NewRuntime(input)
	err = NewEvaluator(state).EvalProgram(program)
	return state, err
}

func assertRuntimeValue(t *testing.T, state *runtime.Runtime, name string, want runtime.Value) {
	t.Helper()
	got, err := state.Lookup(name)
	if err != nil {
		t.Fatalf("Lookup(%q) error = %v", name, err)
	}
	if got != want {
		t.Fatalf("Lookup(%q) = %d, want %d", name, got, want)
	}
}

func assertOutput(t *testing.T, state *runtime.Runtime, want ...runtime.Value) {
	t.Helper()
	expected := append([]runtime.Value{}, want...)
	if got := state.OutputValues(); !reflect.DeepEqual(got, expected) {
		t.Fatalf("OutputValues() = %v, want %v", got, expected)
	}
}
