package interpreter

import (
	"errors"
	"strings"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/ast"
	"github.com/zakiraghakishiyev/implex/internal/runtime"
)

const (
	minValue runtime.Value = -1 << 63
	maxValue runtime.Value = 1<<63 - 1
)

func TestEvaluateArithmeticExpressions(t *testing.T) {
	state := runtime.NewRuntime(nil)
	evaluator := NewEvaluator(state)
	if err := state.Declare("amount", 12); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		expr ast.ArithmeticExpr
		want runtime.Value
	}{
		{"integer literal", integer(42), 42},
		{"variable", &ast.VariableExpr{Name: "amount"}, 12},
		{"addition", binary(ast.ArithAdd, integer(7), integer(5)), 12},
		{"subtraction", binary(ast.ArithSubtract, integer(7), integer(5)), 2},
		{"multiplication", binary(ast.ArithMultiply, integer(7), integer(5)), 35},
		{
			"unary negation",
			&ast.UnaryArithExpr{Operator: ast.UnaryArithNegate, Operand: integer(7)},
			-7,
		},
		{
			"nested arithmetic and variable",
			binary(ast.ArithMultiply,
				binary(ast.ArithAdd, &ast.VariableExpr{Name: "amount"}, integer(3)),
				&ast.UnaryArithExpr{Operator: ast.UnaryArithNegate, Operand: integer(2)}),
			-30,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := evaluator.EvalArithmetic(test.expr)
			if err != nil {
				t.Fatalf("EvalArithmetic() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("EvalArithmetic() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestArithmeticOverflow(t *testing.T) {
	tests := []struct {
		name     string
		operator ast.ArithOperator
		left     runtime.Value
		right    runtime.Value
	}{
		{"addition above max", ast.ArithAdd, maxValue, 1},
		{"addition below min", ast.ArithAdd, minValue, -1},
		{"subtraction above max", ast.ArithSubtract, maxValue, -1},
		{"subtraction below min", ast.ArithSubtract, minValue, 1},
		{"positive multiplication overflow", ast.ArithMultiply, maxValue, 2},
		{"negative multiplication overflow", ast.ArithMultiply, minValue, 2},
		{"minimum times negative one", ast.ArithMultiply, minValue, -1},
		{"minimum times negative two", ast.ArithMultiply, minValue, -2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			evaluator := NewEvaluator(runtime.NewRuntime(nil))
			expression := binary(test.operator, integer(int64(test.left)), integer(int64(test.right)))
			_, err := evaluator.EvalArithmetic(expression)
			if !errors.Is(err, runtime.ErrIntegerOverflow) {
				t.Fatalf("EvalArithmetic() error = %v, want ErrIntegerOverflow", err)
			}
		})
	}
}

func TestArithmeticInt64BoundariesAndZeroMultiplication(t *testing.T) {
	tests := []struct {
		name  string
		expr  ast.ArithmeticExpr
		value runtime.Value
	}{
		{"maximum plus zero", binary(ast.ArithAdd, integer(int64(maxValue)), integer(0)), maxValue},
		{"minimum minus zero", binary(ast.ArithSubtract, integer(int64(minValue)), integer(0)), minValue},
		{"minimum times one", binary(ast.ArithMultiply, integer(int64(minValue)), integer(1)), minValue},
		{"minimum times zero", binary(ast.ArithMultiply, integer(int64(minValue)), integer(0)), 0},
		{"negative products", binary(ast.ArithMultiply, integer(-12), integer(-3)), 36},
	}
	evaluator := NewEvaluator(runtime.NewRuntime(nil))
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := evaluator.EvalArithmetic(test.expr)
			if err != nil {
				t.Fatalf("EvalArithmetic() error = %v", err)
			}
			if got != test.value {
				t.Fatalf("EvalArithmetic() = %d, want %d", got, test.value)
			}
		})
	}
}

func TestUnaryNegationOfMinimumOverflows(t *testing.T) {
	evaluator := NewEvaluator(runtime.NewRuntime(nil))
	expression := &ast.UnaryArithExpr{
		Operator: ast.UnaryArithNegate,
		Operand:  integer(int64(minValue)),
	}
	_, err := evaluator.EvalArithmetic(expression)
	if !errors.Is(err, runtime.ErrIntegerOverflow) {
		t.Fatalf("EvalArithmetic() error = %v, want ErrIntegerOverflow", err)
	}
}

func TestVariableErrorsAndLeftToRightArithmetic(t *testing.T) {
	evaluator := NewEvaluator(runtime.NewRuntime(nil))
	_, err := evaluator.EvalArithmetic(&ast.VariableExpr{Name: "missing"})
	if !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("variable evaluation error = %v, want ErrUndeclaredVariable", err)
	}

	expression := binary(
		ast.ArithAdd,
		&ast.VariableExpr{Name: "left"},
		&ast.VariableExpr{Name: "right"},
	)
	_, err = evaluator.EvalArithmetic(expression)
	if !errors.Is(err, runtime.ErrUndeclaredVariable) || !strings.Contains(err.Error(), `"left"`) {
		t.Fatalf("left-to-right evaluation error = %v, want undeclared left variable", err)
	}
}

func TestEvaluateBooleanExpressions(t *testing.T) {
	state := runtime.NewRuntime(nil)
	if err := state.Declare("x", 5); err != nil {
		t.Fatal(err)
	}
	if err := state.Declare("y", 8); err != nil {
		t.Fatal(err)
	}
	evaluator := NewEvaluator(state)

	tests := []struct {
		name string
		expr ast.BooleanExpr
		want bool
	}{
		{"true literal", &ast.BoolLiteral{Value: true}, true},
		{"false literal", &ast.BoolLiteral{Value: false}, false},
		{"equal", comparison(ast.CompareEqual, integer(5), integer(5)), true},
		{"not equal", comparison(ast.CompareNotEqual, integer(5), integer(8)), true},
		{"less", comparison(ast.CompareLess, integer(5), integer(8)), true},
		{"less or equal", comparison(ast.CompareLessEqual, integer(8), integer(8)), true},
		{"greater", comparison(ast.CompareGreater, integer(8), integer(5)), true},
		{"greater or equal", comparison(ast.CompareGreaterEqual, integer(8), integer(8)), true},
		{
			"logical NOT",
			&ast.UnaryLogicalExpr{Operator: ast.UnaryLogicalNot, Operand: &ast.BoolLiteral{Value: false}},
			true,
		},
		{
			"logical AND",
			logical(ast.LogicalAnd, &ast.BoolLiteral{Value: true}, &ast.BoolLiteral{Value: true}),
			true,
		},
		{
			"logical OR",
			logical(ast.LogicalOr, &ast.BoolLiteral{Value: false}, &ast.BoolLiteral{Value: true}),
			true,
		},
		{
			"comparison with variables and arithmetic",
			comparison(
				ast.CompareGreater,
				binary(ast.ArithAdd, &ast.VariableExpr{Name: "x"}, integer(2)),
				&ast.VariableExpr{Name: "y"},
			),
			false,
		},
		{
			"nested Boolean expression",
			logical(
				ast.LogicalOr,
				logical(
					ast.LogicalAnd,
					comparison(ast.CompareLess, &ast.VariableExpr{Name: "x"}, &ast.VariableExpr{Name: "y"}),
					&ast.BoolLiteral{Value: true},
				),
				&ast.BoolLiteral{Value: false},
			),
			true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := evaluator.EvalBoolean(test.expr)
			if err != nil {
				t.Fatalf("EvalBoolean() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("EvalBoolean() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestLogicalOperatorsEvaluateRightOperand(t *testing.T) {
	evaluator := NewEvaluator(runtime.NewRuntime(nil))
	right := comparison(ast.CompareEqual, &ast.VariableExpr{Name: "undeclared"}, integer(0))

	for _, test := range []struct {
		name     string
		operator ast.LogicalOperator
		left     bool
	}{
		{"and evaluates right after false", ast.LogicalAnd, false},
		{"or evaluates right after true", ast.LogicalOr, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			expression := logical(test.operator,
				&ast.BoolLiteral{Value: test.left}, right)
			_, err := evaluator.EvalBoolean(expression)
			if !errors.Is(err, runtime.ErrUndeclaredVariable) {
				t.Fatalf("EvalBoolean() error = %v, want right-side undeclared-variable error", err)
			}
		})
	}
}

func TestBooleanEvaluationPropagatesArithmeticErrorsInOrder(t *testing.T) {
	evaluator := NewEvaluator(runtime.NewRuntime(nil))
	_, err := evaluator.EvalBoolean(comparison(
		ast.CompareEqual,
		&ast.VariableExpr{Name: "left"},
		&ast.VariableExpr{Name: "right"},
	))
	if !errors.Is(err, runtime.ErrUndeclaredVariable) || !strings.Contains(err.Error(), `"left"`) {
		t.Fatalf("comparison error = %v, want left operand error", err)
	}

	overflowing := comparison(
		ast.CompareEqual,
		binary(ast.ArithAdd, integer(int64(maxValue)), integer(1)),
		integer(0),
	)
	if _, err := evaluator.EvalBoolean(overflowing); !errors.Is(err, runtime.ErrIntegerOverflow) {
		t.Fatalf("comparison overflow error = %v, want ErrIntegerOverflow", err)
	}
}

func integer(value int64) *ast.IntLiteral {
	return &ast.IntLiteral{Value: value}
}

func binary(operator ast.ArithOperator, left, right ast.ArithmeticExpr) *ast.BinaryArithExpr {
	return &ast.BinaryArithExpr{Left: left, Operator: operator, Right: right}
}

func comparison(operator ast.ComparisonOperator, left, right ast.ArithmeticExpr) *ast.ComparisonExpr {
	return &ast.ComparisonExpr{Left: left, Operator: operator, Right: right}
}

func logical(operator ast.LogicalOperator, left, right ast.BooleanExpr) *ast.BinaryLogicalExpr {
	return &ast.BinaryLogicalExpr{Left: left, Operator: operator, Right: right}
}

func TestEvaluatorReportsUnsupportedNodes(t *testing.T) {
	evaluator := NewEvaluator(runtime.NewRuntime(nil))
	_, err := evaluator.EvalArithmetic(nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported arithmetic expression") {
		t.Fatalf("EvalArithmetic(nil) error = %v", err)
	}
	_, err = evaluator.EvalBoolean(nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported Boolean expression") {
		t.Fatalf("EvalBoolean(nil) error = %v", err)
	}
}
