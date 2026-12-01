package parser

import (
	"strings"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/ast"
	"github.com/zakiraghakishiyev/implex/internal/lexer"
)

func TestParseBasicStatements(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		check func(*testing.T, ast.Stmt)
	}{
		{
			name: "skip",
			src:  "skip;",
			check: func(t *testing.T, statement ast.Stmt) {
				if _, ok := statement.(*ast.SkipStmt); !ok {
					t.Fatalf("statement type = %T, want *ast.SkipStmt", statement)
				}
			},
		},
		{
			name: "declaration",
			src:  "let total = 100;",
			check: func(t *testing.T, statement ast.Stmt) {
				declaration, ok := statement.(*ast.VarDeclStmt)
				if !ok {
					t.Fatalf("statement type = %T, want *ast.VarDeclStmt", statement)
				}
				if declaration.Name != "total" || intValue(t, declaration.Initializer) != 100 {
					t.Fatalf("declaration = %#v", declaration)
				}
			},
		},
		{
			name: "assignment",
			src:  "total = total + 10;",
			check: func(t *testing.T, statement ast.Stmt) {
				assignment, ok := statement.(*ast.AssignStmt)
				if !ok {
					t.Fatalf("statement type = %T, want *ast.AssignStmt", statement)
				}
				if assignment.Name != "total" {
					t.Fatalf("assignment target = %q, want total", assignment.Name)
				}
				binary, ok := assignment.Value.(*ast.BinaryArithExpr)
				if !ok || binary.Operator != ast.ArithAdd {
					t.Fatalf("assignment value = %#v, want addition", assignment.Value)
				}
			},
		},
		{
			name: "read",
			src:  "read total;",
			check: func(t *testing.T, statement ast.Stmt) {
				read, ok := statement.(*ast.ReadStmt)
				if !ok || read.Name != "total" {
					t.Fatalf("read statement = %#v", statement)
				}
			},
		},
		{
			name: "print",
			src:  "print total * 2;",
			check: func(t *testing.T, statement ast.Stmt) {
				print, ok := statement.(*ast.PrintStmt)
				if !ok {
					t.Fatalf("statement type = %T, want *ast.PrintStmt", statement)
				}
				binary, ok := print.Expression.(*ast.BinaryArithExpr)
				if !ok || binary.Operator != ast.ArithMultiply {
					t.Fatalf("print expression = %#v, want multiplication", print.Expression)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := mustParse(t, test.src)
			if len(program.Statements) != 1 {
				t.Fatalf("got %d statements, want 1", len(program.Statements))
			}
			test.check(t, program.Statements[0])
		})
	}
}

func TestParseProgramsAndBlocks(t *testing.T) {
	t.Run("empty program", func(t *testing.T) {
		program := mustParse(t, "")
		if len(program.Statements) != 0 {
			t.Fatalf("empty program has %d statements", len(program.Statements))
		}
	})

	t.Run("sequential statements", func(t *testing.T) {
		program := mustParse(t, "skip; read x; print 1;")
		if len(program.Statements) != 3 {
			t.Fatalf("got %d statements, want 3", len(program.Statements))
		}
		if _, ok := program.Statements[0].(*ast.SkipStmt); !ok {
			t.Fatalf("first statement = %T, want skip", program.Statements[0])
		}
		if _, ok := program.Statements[1].(*ast.ReadStmt); !ok {
			t.Fatalf("second statement = %T, want read", program.Statements[1])
		}
		if _, ok := program.Statements[2].(*ast.PrintStmt); !ok {
			t.Fatalf("third statement = %T, want print", program.Statements[2])
		}
	})

	t.Run("empty block", func(t *testing.T) {
		program := mustParse(t, "{}")
		block, ok := program.Statements[0].(ast.BlockStmt)
		if !ok {
			t.Fatalf("statement = %T, want ast.BlockStmt", program.Statements[0])
		}
		if len(block.Statements) != 0 {
			t.Fatalf("empty block has %d statements", len(block.Statements))
		}
	})

	t.Run("block statement order", func(t *testing.T) {
		program := mustParse(t, "{ let x = 1; print x; skip; }")
		block := program.Statements[0].(ast.BlockStmt)
		if len(block.Statements) != 3 {
			t.Fatalf("got %d block statements, want 3", len(block.Statements))
		}
		if _, ok := block.Statements[0].(*ast.VarDeclStmt); !ok {
			t.Fatalf("first block statement = %T, want declaration", block.Statements[0])
		}
		if _, ok := block.Statements[1].(*ast.PrintStmt); !ok {
			t.Fatalf("second block statement = %T, want print", block.Statements[1])
		}
		if _, ok := block.Statements[2].(*ast.SkipStmt); !ok {
			t.Fatalf("third block statement = %T, want skip", block.Statements[2])
		}
	})
}

func TestParseArithmeticExpressions(t *testing.T) {
	t.Run("integer", func(t *testing.T) {
		if got := intValue(t, printExpression(t, "print 42;")); got != 42 {
			t.Fatalf("integer value = %d, want 42", got)
		}
	})

	t.Run("variable", func(t *testing.T) {
		variable, ok := printExpression(t, "print counter;").(*ast.VariableExpr)
		if !ok || variable.Name != "counter" {
			t.Fatalf("expression = %#v, want variable counter", printExpression(t, "print counter;"))
		}
	})

	t.Run("binary operators", func(t *testing.T) {
		for _, test := range []struct {
			source   string
			operator ast.ArithOperator
		}{
			{"print 2 + 3;", ast.ArithAdd},
			{"print 2 - 3;", ast.ArithSubtract},
			{"print 2 * 3;", ast.ArithMultiply},
			{"print 6 / 3;", ast.ArithDivide},
			{"print 2 ^ 3;", ast.ArithPower},
		} {
			expression := printExpression(t, test.source)
			binary, ok := expression.(*ast.BinaryArithExpr)
			if !ok || binary.Operator != test.operator {
				t.Errorf("%s parsed as %#v, want operator %d", test.source, expression, test.operator)
			}
		}
	})

	t.Run("unary negation", func(t *testing.T) {
		expression := printExpression(t, "print -value;")
		unary, ok := expression.(*ast.UnaryArithExpr)
		if !ok || unary.Operator != ast.UnaryArithNegate {
			t.Fatalf("expression = %#v, want unary negation", expression)
		}
		if variable, ok := unary.Operand.(*ast.VariableExpr); !ok || variable.Name != "value" {
			t.Fatalf("negation operand = %#v, want variable value", unary.Operand)
		}
	})

	t.Run("precedence and left associativity", func(t *testing.T) {
		expression := printExpression(t, "print 2 + 3 * 4;")
		addition := binaryExpression(t, expression, ast.ArithAdd)
		binaryExpression(t, addition.Right, ast.ArithMultiply)

		expression = printExpression(t, "print 10 - 3 - 2;")
		subtraction := binaryExpression(t, expression, ast.ArithSubtract)
		binaryExpression(t, subtraction.Left, ast.ArithSubtract)
		if intValue(t, subtraction.Right) != 2 {
			t.Fatal("right side of left-associative subtraction should be 2")
		}
	})

	t.Run("division and exponentiation precedence and associativity", func(t *testing.T) {
		expression := printExpression(t, "print 10 / 2 * 3;")
		multiply := binaryExpression(t, expression, ast.ArithMultiply)
		binaryExpression(t, multiply.Left, ast.ArithDivide)
		if intValue(t, multiply.Right) != 3 {
			t.Fatal("right side of left-associative multiplication should be 3")
		}

		expression = printExpression(t, "print 2 * 3 ^ 2;")
		multiply = binaryExpression(t, expression, ast.ArithMultiply)
		binaryExpression(t, multiply.Right, ast.ArithPower)

		expression = printExpression(t, "print 20 / 5 + 2;")
		addition := binaryExpression(t, expression, ast.ArithAdd)
		binaryExpression(t, addition.Left, ast.ArithDivide)

		expression = printExpression(t, "print 2 ^ 3 ^ 2;")
		power := binaryExpression(t, expression, ast.ArithPower)
		if intValue(t, power.Left) != 2 {
			t.Fatal("left operand of right-associative exponentiation should be 2")
		}
		binaryExpression(t, power.Right, ast.ArithPower)

		expression = printExpression(t, "print -2 ^ 2;")
		negation, ok := expression.(*ast.UnaryArithExpr)
		if !ok || negation.Operator != ast.UnaryArithNegate {
			t.Fatalf("expression = %#v, want unary negation around exponentiation", expression)
		}
		binaryExpression(t, negation.Operand, ast.ArithPower)

		expression = printExpression(t, "print (-2) ^ 2;")
		power = binaryExpression(t, expression, ast.ArithPower)
		if _, ok := power.Left.(*ast.UnaryArithExpr); !ok {
			t.Fatalf("left operand = %#v, want parenthesized unary negation", power.Left)
		}

		expression = printExpression(t, "print (2 + 3) ^ 2;")
		power = binaryExpression(t, expression, ast.ArithPower)
		binaryExpression(t, power.Left, ast.ArithAdd)
	})

	t.Run("parentheses and nested expressions", func(t *testing.T) {
		expression := printExpression(t, "print -(2 + 3) * (4 - 1);")
		multiply := binaryExpression(t, expression, ast.ArithMultiply)
		negation, ok := multiply.Left.(*ast.UnaryArithExpr)
		if !ok {
			t.Fatalf("left operand = %#v, want unary negation", multiply.Left)
		}
		binaryExpression(t, negation.Operand, ast.ArithAdd)
		binaryExpression(t, multiply.Right, ast.ArithSubtract)
	})

	t.Run("signed 64-bit limits", func(t *testing.T) {
		expression := printExpression(t, "print -9223372036854775808;")
		literal, ok := expression.(*ast.IntLiteral)
		if !ok || literal.Value != -1<<63 {
			t.Fatalf("minimum integer expression = %#v", expression)
		}
		for _, source := range []string{
			"print 9223372036854775808;",
			"print -9223372036854775809;",
		} {
			if _, err := parseSource(source); err == nil {
				t.Errorf("ParseProgram(%q) succeeded, want integer range error", source)
			}
		}
	})
}

func TestParseBooleanExpressions(t *testing.T) {
	t.Run("boolean literals", func(t *testing.T) {
		for _, test := range []struct {
			source string
			value  bool
		}{
			{"if true {}", true},
			{"if false {}", false},
		} {
			conditional := ifStatement(t, mustParse(t, test.source).Statements[0])
			literal, ok := conditional.Condition.(*ast.BoolLiteral)
			if !ok || literal.Value != test.value {
				t.Errorf("%s condition = %#v", test.source, conditional.Condition)
			}
		}
	})

	t.Run("comparison operators", func(t *testing.T) {
		for _, test := range []struct {
			source   string
			operator ast.ComparisonOperator
		}{
			{"==", ast.CompareEqual},
			{"!=", ast.CompareNotEqual},
			{"<", ast.CompareLess},
			{"<=", ast.CompareLessEqual},
			{">", ast.CompareGreater},
			{">=", ast.CompareGreaterEqual},
		} {
			conditional := ifStatement(t, mustParse(t, "if a "+test.source+" b {}").Statements[0])
			comparison, ok := conditional.Condition.(*ast.ComparisonExpr)
			if !ok || comparison.Operator != test.operator {
				t.Errorf("operator %q condition = %#v", test.source, conditional.Condition)
			}
		}
	})

	t.Run("logical operators and precedence", func(t *testing.T) {
		conditional := ifStatement(t, mustParse(t, "if x > 5 && y < 10 || true {}").Statements[0])
		disjunction := logicalExpression(t, conditional.Condition, ast.LogicalOr)
		conjunction := logicalExpression(t, disjunction.Left, ast.LogicalAnd)
		comparisonExpression(t, conjunction.Left, ast.CompareGreater)
		comparisonExpression(t, conjunction.Right, ast.CompareLess)
		if literal, ok := disjunction.Right.(*ast.BoolLiteral); !ok || !literal.Value {
			t.Fatalf("right side of disjunction = %#v, want true", disjunction.Right)
		}
	})

	t.Run("not and parenthesized Boolean expression", func(t *testing.T) {
		conditional := ifStatement(t, mustParse(t, "if (x > 5 || y < 10) && !(x == y) {}").Statements[0])
		conjunction := logicalExpression(t, conditional.Condition, ast.LogicalAnd)
		logicalExpression(t, conjunction.Left, ast.LogicalOr)
		not, ok := conjunction.Right.(*ast.UnaryLogicalExpr)
		if !ok || not.Operator != ast.UnaryLogicalNot {
			t.Fatalf("right side of conjunction = %#v, want logical NOT", conjunction.Right)
		}
		comparisonExpression(t, not.Operand, ast.CompareEqual)
	})

	t.Run("comparison chaining rejected", func(t *testing.T) {
		if _, err := parseSource("if 1 < 2 < 3 {}"); err == nil ||
			!strings.Contains(err.Error(), "chained comparisons") {
			t.Fatalf("got error %v, want chained-comparison error", err)
		}
	})
}

func TestParseControlFlow(t *testing.T) {
	t.Run("if and normalized missing else", func(t *testing.T) {
		program := mustParse(t, "if x > 10 { print x; } else { print 0; }")
		conditional := ifStatement(t, program.Statements[0])
		comparisonExpression(t, conditional.Condition, ast.CompareGreater)
		if len(conditional.ThenBranch.Statements) != 1 || len(conditional.ElseBranch.Statements) != 1 {
			t.Fatal("if branches did not preserve their block statements")
		}

		program = mustParse(t, "if true { skip; }")
		conditional = ifStatement(t, program.Statements[0])
		if len(conditional.ElseBranch.Statements) != 1 {
			t.Fatalf("normalized else branch has %d statements, want skip", len(conditional.ElseBranch.Statements))
		}
		if _, ok := conditional.ElseBranch.Statements[0].(*ast.SkipStmt); !ok {
			t.Fatalf("normalized else statement = %T, want *ast.SkipStmt", conditional.ElseBranch.Statements[0])
		}
	})

	t.Run("while loop", func(t *testing.T) {
		program := mustParse(t, "while counter > 0 { print counter; counter = counter - 1; }")
		loop, ok := program.Statements[0].(*ast.WhileStmt)
		if !ok {
			t.Fatalf("statement = %T, want *ast.WhileStmt", program.Statements[0])
		}
		comparisonExpression(t, loop.Condition, ast.CompareGreater)
		if len(loop.Body.Statements) != 2 {
			t.Fatalf("loop body has %d statements, want 2", len(loop.Body.Statements))
		}
	})

	t.Run("nested conditionals, loops, and blocks", func(t *testing.T) {
		program := mustParse(t, "while true { { if false { while true {} } } }")
		outer, ok := program.Statements[0].(*ast.WhileStmt)
		if !ok {
			t.Fatalf("outer statement = %T, want while", program.Statements[0])
		}
		innerBlock := outer.Body.Statements[0].(ast.BlockStmt)
		conditional := ifStatement(t, innerBlock.Statements[0])
		nestedLoop, ok := conditional.ThenBranch.Statements[0].(*ast.WhileStmt)
		if !ok || len(nestedLoop.Body.Statements) != 0 {
			t.Fatalf("nested while = %#v", conditional.ThenBranch.Statements[0])
		}

		program = mustParse(t, "if true { if false { skip; } else { skip; } }")
		outerConditional := ifStatement(t, program.Statements[0])
		innerConditional := ifStatement(t, outerConditional.ThenBranch.Statements[0])
		if len(innerConditional.ThenBranch.Statements) != 1 || len(innerConditional.ElseBranch.Statements) != 1 {
			t.Fatal("nested conditional did not preserve both branches")
		}
	})
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{"missing semicolon", "skip"},
		{"missing closing brace", "if true { skip;"},
		{"missing opening brace", "if true skip;"},
		{"missing expression", "print ;"},
		{"missing assignment operator", "let x 1;"},
		{"missing assignment operator in assignment", "x 1;"},
		{"unexpected token", "skip print;"},
		{"invalid statement", "else {}"},
		{"incomplete comparison", "if x < { skip; }"},
		{"chained comparison", "if 1 < 2 < 3 {}"},
		{"unexpected end of input", "x = 10"},
		{"missing declaration identifier", "let = 10;"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseSource(test.source); err == nil {
				t.Fatalf("ParseProgram(%q) succeeded, want syntax error", test.source)
			}
		})
	}
}

func TestParserErrorsIncludeSourcePosition(t *testing.T) {
	_, err := parseSource("let = 10;")
	parseError, ok := err.(*ParseError)
	if !ok {
		t.Fatalf("error type = %T, want *ParseError", err)
	}
	if parseError.Position.Line != 1 || parseError.Position.Column != 5 {
		t.Fatalf("error position = %+v, want line 1, column 5", parseError.Position)
	}
	if !strings.Contains(err.Error(), "expected a variable name") {
		t.Fatalf("error message %q does not explain the expected construct", err)
	}
}

func TestLexerAndParserIntegration(t *testing.T) {
	t.Run("conditional source", func(t *testing.T) {
		program := mustParse(t, `
let x = 10;
let y = 20;

if x < y {
    print x + y;
} else {
    print 0;
}`)
		if len(program.Statements) != 3 {
			t.Fatalf("program has %d statements, want 3", len(program.Statements))
		}
		conditional := ifStatement(t, program.Statements[2])
		comparisonExpression(t, conditional.Condition, ast.CompareLess)
		print := conditional.ThenBranch.Statements[0].(*ast.PrintStmt)
		binaryExpression(t, print.Expression, ast.ArithAdd)
	})

	t.Run("while source", func(t *testing.T) {
		program := mustParse(t, `
let counter = 3;

while counter > 0 {
    print counter;
    counter = counter - 1;
}`)
		if len(program.Statements) != 2 {
			t.Fatalf("program has %d statements, want 2", len(program.Statements))
		}
		loop, ok := program.Statements[1].(*ast.WhileStmt)
		if !ok {
			t.Fatalf("second statement = %T, want while", program.Statements[1])
		}
		comparisonExpression(t, loop.Condition, ast.CompareGreater)
		if len(loop.Body.Statements) != 2 {
			t.Fatalf("while body has %d statements, want 2", len(loop.Body.Statements))
		}
	})
}

func mustParse(t *testing.T, source string) *ast.Program {
	t.Helper()
	program, err := parseSource(source)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	return program
}

func parseSource(source string) (*ast.Program, error) {
	tokens, err := lexer.New(source).Tokenize()
	if err != nil {
		return nil, err
	}
	return New(tokens).ParseProgram()
}

func printExpression(t *testing.T, source string) ast.ArithmeticExpr {
	t.Helper()
	program := mustParse(t, source)
	statement, ok := program.Statements[0].(*ast.PrintStmt)
	if !ok {
		t.Fatalf("statement = %T, want print", program.Statements[0])
	}
	return statement.Expression
}

func intValue(t *testing.T, expression ast.ArithmeticExpr) int64 {
	t.Helper()
	literal, ok := expression.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expression = %#v, want integer literal", expression)
	}
	return literal.Value
}

func binaryExpression(t *testing.T, expression ast.ArithmeticExpr, operator ast.ArithOperator) *ast.BinaryArithExpr {
	t.Helper()
	binary, ok := expression.(*ast.BinaryArithExpr)
	if !ok || binary.Operator != operator {
		t.Fatalf("expression = %#v, want binary operator %d", expression, operator)
	}
	return binary
}

func ifStatement(t *testing.T, statement ast.Stmt) *ast.IfStmt {
	t.Helper()
	conditional, ok := statement.(*ast.IfStmt)
	if !ok {
		t.Fatalf("statement = %T, want *ast.IfStmt", statement)
	}
	return conditional
}

func logicalExpression(t *testing.T, expression ast.BooleanExpr, operator ast.LogicalOperator) *ast.BinaryLogicalExpr {
	t.Helper()
	logical, ok := expression.(*ast.BinaryLogicalExpr)
	if !ok || logical.Operator != operator {
		t.Fatalf("expression = %#v, want logical operator %d", expression, operator)
	}
	return logical
}

func comparisonExpression(t *testing.T, expression ast.BooleanExpr, operator ast.ComparisonOperator) *ast.ComparisonExpr {
	t.Helper()
	comparison, ok := expression.(*ast.ComparisonExpr)
	if !ok || comparison.Operator != operator {
		t.Fatalf("expression = %#v, want comparison operator %d", expression, operator)
	}
	return comparison
}
