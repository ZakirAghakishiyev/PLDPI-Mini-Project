package ast

import "testing"

func TestArithmeticExpressions(t *testing.T) {
	literal := &IntLiteral{Value: 42}
	variable := &VariableExpr{Name: "total"}
	if literal.Value != 42 {
		t.Fatalf("integer literal value = %d, want 42", literal.Value)
	}
	if variable.Name != "total" {
		t.Fatalf("variable name = %q, want total", variable.Name)
	}

	binary := &BinaryArithExpr{
		Left:     literal,
		Operator: ArithAdd,
		Right:    &IntLiteral{Value: 1},
	}
	if binary.Left != literal || binary.Operator != ArithAdd || binary.Right.(*IntLiteral).Value != 1 {
		t.Fatal("binary arithmetic expression did not preserve its operands and operator")
	}

	unary := &UnaryArithExpr{Operator: UnaryArithNegate, Operand: variable}
	if unary.Operator != UnaryArithNegate || unary.Operand != variable {
		t.Fatal("unary arithmetic expression did not preserve negation and operand")
	}
}

func TestBooleanExpressions(t *testing.T) {
	truth := &BoolLiteral{Value: true}
	if !truth.Value {
		t.Fatal("Boolean literal value = false, want true")
	}

	comparison := &ComparisonExpr{
		Left:     &VariableExpr{Name: "a"},
		Operator: CompareLessEqual,
		Right:    &IntLiteral{Value: 10},
	}
	if _, ok := comparison.Left.(ArithmeticExpr); !ok {
		t.Fatal("comparison left operand is not an arithmetic expression")
	}
	if _, ok := comparison.Right.(ArithmeticExpr); !ok {
		t.Fatal("comparison right operand is not an arithmetic expression")
	}

	logical := &BinaryLogicalExpr{
		Left:     comparison,
		Operator: LogicalAnd,
		Right:    &BoolLiteral{Value: true},
	}
	if logical.Operator != LogicalAnd {
		t.Fatalf("logical operator = %d, want LogicalAnd", logical.Operator)
	}
	if _, ok := logical.Left.(BooleanExpr); !ok {
		t.Fatal("logical left operand is not a Boolean expression")
	}
	if _, ok := logical.Right.(BooleanExpr); !ok {
		t.Fatal("logical right operand is not a Boolean expression")
	}

	not := &UnaryLogicalExpr{Operator: UnaryLogicalNot, Operand: truth}
	if not.Operator != UnaryLogicalNot || not.Operand != truth {
		t.Fatal("unary logical expression did not preserve NOT and operand")
	}
}

func TestDeclarationsAndAssignments(t *testing.T) {
	initialValue := &IntLiteral{Value: 10}
	declaration := &VarDeclStmt{Name: "total", Initializer: initialValue}
	if declaration.Name != "total" || declaration.Initializer != initialValue {
		t.Fatal("declaration did not preserve its name and arithmetic initializer")
	}

	assignedValue := &BinaryArithExpr{
		Left:     &VariableExpr{Name: "total"},
		Operator: ArithAdd,
		Right:    &IntLiteral{Value: 5},
	}
	assignment := &AssignStmt{Name: "total", Value: assignedValue}
	if assignment.Name != "total" || assignment.Value != assignedValue {
		t.Fatal("assignment did not preserve its target and arithmetic expression")
	}
}

func TestStatementsAndProgram(t *testing.T) {
	first := &VarDeclStmt{Name: "x", Initializer: &IntLiteral{Value: 10}}
	second := &PrintStmt{Expression: &VariableExpr{Name: "x"}}
	third := &SkipStmt{}
	input := &ReadStmt{Name: "input"}
	if input.Name != "input" || second.Expression.(*VariableExpr).Name != "x" {
		t.Fatal("input or output statement did not preserve its value or target")
	}

	sequence := &SequenceStmt{Statements: []Stmt{first, second}}
	block := &BlockStmt{Statements: []Stmt{first, second, third}}
	if len(block.Statements) != 3 || block.Statements[0] != first ||
		block.Statements[1] != second || block.Statements[2] != third {
		t.Fatal("block did not preserve its statements in order")
	}
	if len(sequence.Statements) != 2 || sequence.Statements[0] != first || sequence.Statements[1] != second {
		t.Fatal("sequence did not preserve its statements in order")
	}

	condition := &ComparisonExpr{
		Left:     &VariableExpr{Name: "x"},
		Operator: CompareGreater,
		Right:    &IntLiteral{Value: 0},
	}
	thenBranch := BlockStmt{Statements: []Stmt{second}}
	elseBranch := BlockStmt{Statements: []Stmt{third}}
	conditional := &IfStmt{
		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
	}
	if conditional.Condition != condition ||
		len(conditional.ThenBranch.Statements) != 1 ||
		len(conditional.ElseBranch.Statements) != 1 {
		t.Fatal("conditional did not preserve its condition and block branches")
	}

	loop := &WhileStmt{Condition: condition, Body: *block}
	if loop.Condition != condition || len(loop.Body.Statements) != 3 {
		t.Fatal("while statement did not preserve its condition and block body")
	}

	program := &Program{Statements: []Stmt{first, conditional, loop}}
	if len(program.Statements) != 3 ||
		program.Statements[0] != first ||
		program.Statements[1] != conditional ||
		program.Statements[2] != loop {
		t.Fatal("program did not preserve its statements in order")
	}
}

func TestNodeSourceSpan(t *testing.T) {
	expected := Span{
		Start: Position{Offset: 3, Line: 1, Column: 4},
		End:   Position{Offset: 5, Line: 1, Column: 6},
	}
	node := &IntLiteral{Value: 42, Span: expected}
	if got := node.GetSpan(); got != expected {
		t.Fatalf("GetSpan() = %+v, want %+v", got, expected)
	}
}
