package interpreter

import (
	"fmt"

	"github.com/zakiraghakishiyev/implex/internal/ast"
)

// EvalProgram executes a program's top-level statements in order.
func (e *Evaluator) EvalProgram(program *ast.Program) error {
	if e == nil || e.runtime == nil {
		return fmt.Errorf("cannot execute without a runtime")
	}
	if program == nil {
		return fmt.Errorf("cannot execute a nil program")
	}
	return e.evalStatements(program.Statements)
}

// EvalStatement executes one statement using the evaluator's runtime.
func (e *Evaluator) EvalStatement(statement ast.Stmt) error {
	if e == nil || e.runtime == nil {
		return fmt.Errorf("cannot execute without a runtime")
	}

	switch node := statement.(type) {
	case *ast.SkipStmt:
		return nil
	case *ast.VarDeclStmt:
		value, err := e.EvalArithmetic(node.Initializer)
		if err != nil {
			return err
		}
		return e.runtime.Declare(node.Name, value)
	case *ast.AssignStmt:
		value, err := e.EvalArithmetic(node.Value)
		if err != nil {
			return err
		}
		return e.runtime.Assign(node.Name, value)
	case *ast.ReadStmt:
		if _, err := e.runtime.Lookup(node.Name); err != nil {
			return err
		}
		value, err := e.runtime.ReadInput()
		if err != nil {
			return err
		}
		return e.runtime.Assign(node.Name, value)
	case *ast.PrintStmt:
		value, err := e.EvalArithmetic(node.Expression)
		if err != nil {
			return err
		}
		e.runtime.AppendOutput(value)
		return nil
	case *ast.SequenceStmt:
		return e.evalStatements(node.Statements)
	case ast.BlockStmt:
		return e.evalBlock(node)
	case *ast.BlockStmt:
		if node == nil {
			return fmt.Errorf("cannot execute a nil block")
		}
		return e.evalBlock(*node)
	case *ast.IfStmt:
		condition, err := e.EvalBoolean(node.Condition)
		if err != nil {
			return err
		}
		if condition {
			return e.evalBlock(node.ThenBranch)
		}
		return e.evalBlock(node.ElseBranch)
	case *ast.WhileStmt:
		for {
			condition, err := e.EvalBoolean(node.Condition)
			if err != nil {
				return err
			}
			if !condition {
				return nil
			}
			if err := e.evalBlock(node.Body); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported statement %T", statement)
	}
}

func (e *Evaluator) evalStatements(statements []ast.Stmt) error {
	for _, statement := range statements {
		if err := e.EvalStatement(statement); err != nil {
			return err
		}
	}
	return nil
}

func (e *Evaluator) evalBlock(block ast.BlockStmt) (err error) {
	e.runtime.PushScope()
	defer func() {
		if popErr := e.runtime.PopScope(); popErr != nil && err == nil {
			err = popErr
		}
	}()
	return e.evalStatements(block.Statements)
}
