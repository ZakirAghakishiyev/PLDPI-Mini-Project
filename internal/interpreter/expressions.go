package interpreter

import (
	"fmt"

	"github.com/zakiraghakishiyev/implex/internal/ast"
	"github.com/zakiraghakishiyev/implex/internal/runtime"
)

const (
	minInt64 runtime.Value = -1 << 63
	maxInt64 runtime.Value = 1<<63 - 1
)

// Evaluator evaluates IMPlex expressions against a runtime state.
type Evaluator struct {
	runtime *runtime.Runtime
}

// NewEvaluator creates an expression evaluator backed by rt.
func NewEvaluator(rt *runtime.Runtime) *Evaluator {
	return &Evaluator{runtime: rt}
}

// EvalArithmetic evaluates an arithmetic expression with checked Int64
// arithmetic.
func (e *Evaluator) EvalArithmetic(expression ast.ArithmeticExpr) (runtime.Value, error) {
	if e == nil || e.runtime == nil {
		return 0, fmt.Errorf("cannot evaluate without a runtime")
	}

	switch node := expression.(type) {
	case *ast.IntLiteral:
		return runtime.Value(node.Value), nil
	case *ast.VariableExpr:
		return e.runtime.Lookup(node.Name)
	case *ast.BinaryArithExpr:
		left, err := e.EvalArithmetic(node.Left)
		if err != nil {
			return 0, err
		}
		right, err := e.EvalArithmetic(node.Right)
		if err != nil {
			return 0, err
		}
		switch node.Operator {
		case ast.ArithAdd:
			return checkedAdd(left, right)
		case ast.ArithSubtract:
			return checkedSubtract(left, right)
		case ast.ArithMultiply:
			return checkedMultiply(left, right)
		case ast.ArithDivide:
			return checkedDivide(left, right)
		case ast.ArithPower:
			return checkedPower(left, right)
		default:
			return 0, fmt.Errorf("unsupported arithmetic operator %d", node.Operator)
		}
	case *ast.UnaryArithExpr:
		operand, err := e.EvalArithmetic(node.Operand)
		if err != nil {
			return 0, err
		}
		switch node.Operator {
		case ast.UnaryArithNegate:
			if operand == minInt64 {
				return 0, fmt.Errorf("%w during negation", runtime.ErrIntegerOverflow)
			}
			return -operand, nil
		default:
			return 0, fmt.Errorf("unsupported unary arithmetic operator %d", node.Operator)
		}
	default:
		return 0, fmt.Errorf("unsupported arithmetic expression %T", expression)
	}
}

// EvalBoolean evaluates a Boolean expression. Both operands of logical binary
// expressions are evaluated from left to right, as required by IMPlex semantics.
func (e *Evaluator) EvalBoolean(expression ast.BooleanExpr) (bool, error) {
	if e == nil || e.runtime == nil {
		return false, fmt.Errorf("cannot evaluate without a runtime")
	}

	switch node := expression.(type) {
	case *ast.BoolLiteral:
		return node.Value, nil
	case *ast.ComparisonExpr:
		left, err := e.EvalArithmetic(node.Left)
		if err != nil {
			return false, err
		}
		right, err := e.EvalArithmetic(node.Right)
		if err != nil {
			return false, err
		}
		switch node.Operator {
		case ast.CompareEqual:
			return left == right, nil
		case ast.CompareNotEqual:
			return left != right, nil
		case ast.CompareLess:
			return left < right, nil
		case ast.CompareLessEqual:
			return left <= right, nil
		case ast.CompareGreater:
			return left > right, nil
		case ast.CompareGreaterEqual:
			return left >= right, nil
		default:
			return false, fmt.Errorf("unsupported comparison operator %d", node.Operator)
		}
	case *ast.UnaryLogicalExpr:
		operand, err := e.EvalBoolean(node.Operand)
		if err != nil {
			return false, err
		}
		switch node.Operator {
		case ast.UnaryLogicalNot:
			return !operand, nil
		default:
			return false, fmt.Errorf("unsupported unary logical operator %d", node.Operator)
		}
	case *ast.BinaryLogicalExpr:
		left, err := e.EvalBoolean(node.Left)
		if err != nil {
			return false, err
		}
		right, err := e.EvalBoolean(node.Right)
		if err != nil {
			return false, err
		}
		switch node.Operator {
		case ast.LogicalAnd:
			return left && right, nil
		case ast.LogicalOr:
			return left || right, nil
		default:
			return false, fmt.Errorf("unsupported logical operator %d", node.Operator)
		}
	default:
		return false, fmt.Errorf("unsupported Boolean expression %T", expression)
	}
}

func checkedAdd(left, right runtime.Value) (runtime.Value, error) {
	if right > 0 && left > maxInt64-right || right < 0 && left < minInt64-right {
		return 0, fmt.Errorf("%w during addition", runtime.ErrIntegerOverflow)
	}
	return left + right, nil
}

func checkedSubtract(left, right runtime.Value) (runtime.Value, error) {
	if right < 0 && left > maxInt64+right || right > 0 && left < minInt64+right {
		return 0, fmt.Errorf("%w during subtraction", runtime.ErrIntegerOverflow)
	}
	return left - right, nil
}

func checkedMultiply(left, right runtime.Value) (runtime.Value, error) {
	if left == 0 || right == 0 {
		return 0, nil
	}
	if left > 0 {
		if right > 0 && left > maxInt64/right ||
			right < 0 && right < minInt64/left {
			return 0, fmt.Errorf("%w during multiplication", runtime.ErrIntegerOverflow)
		}
	} else if right > 0 {
		if left < minInt64/right {
			return 0, fmt.Errorf("%w during multiplication", runtime.ErrIntegerOverflow)
		}
	} else if right < maxInt64/left {
		return 0, fmt.Errorf("%w during multiplication", runtime.ErrIntegerOverflow)
	}
	return left * right, nil
}

func checkedDivide(left, right runtime.Value) (runtime.Value, error) {
	if right == 0 {
		return 0, fmt.Errorf("%w during integer division", runtime.ErrDivisionByZero)
	}
	if left == minInt64 && right == -1 {
		return 0, fmt.Errorf("%w during integer division", runtime.ErrIntegerOverflow)
	}
	return left / right, nil
}

func checkedPower(base, exponent runtime.Value) (runtime.Value, error) {
	if exponent < 0 {
		return 0, fmt.Errorf("%w: %d", runtime.ErrNegativeExponent, exponent)
	}
	if exponent == 0 {
		return 1, nil
	}
	if base == 0 {
		return 0, nil
	}
	if base == 1 {
		return 1, nil
	}
	if base == -1 {
		if exponent%2 == 0 {
			return 1, nil
		}
		return -1, nil
	}

	result := runtime.Value(1)
	for exponent > 0 {
		if exponent&1 != 0 {
			var err error
			result, err = checkedMultiply(result, base)
			if err != nil {
				return 0, fmt.Errorf("%w during exponentiation", runtime.ErrIntegerOverflow)
			}
		}
		exponent >>= 1
		if exponent > 0 {
			var err error
			base, err = checkedMultiply(base, base)
			if err != nil {
				return 0, fmt.Errorf("%w during exponentiation", runtime.ErrIntegerOverflow)
			}
		}
	}
	return result, nil
}
