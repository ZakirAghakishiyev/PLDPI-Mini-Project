// Package ast defines the syntax tree for IMPlex programs.
package ast

// Position identifies a location in source code. Line and Column are one-based
// when known; Offset is a byte offset.
type Position struct {
	Offset int
	Line   int
	Column int
}

// Span identifies a range in source code.
type Span struct {
	Start Position
	End   Position
}

// Node is implemented by every syntax tree node.
type Node interface {
	GetSpan() Span
}

// ArithmeticExpr is an integer-valued expression.
type ArithmeticExpr interface {
	Node
	arithmeticExprNode()
}

// BooleanExpr is a Boolean-valued expression.
type BooleanExpr interface {
	Node
	booleanExprNode()
}

// Stmt is an executable statement in the IMPlex syntax tree.
type Stmt interface {
	Node
	stmtNode()
}

// Program is a complete IMPlex program.
type Program struct {
	Statements []Stmt
	Span       Span
}

// GetSpan returns the source range of the program.
func (n *Program) GetSpan() Span { return n.Span }

// IntLiteral is an integer constant.
type IntLiteral struct {
	Value int64
	Span  Span
}

func (*IntLiteral) arithmeticExprNode() {}

// GetSpan returns the source range of the literal.
func (n *IntLiteral) GetSpan() Span { return n.Span }

// VariableExpr refers to a variable by name.
type VariableExpr struct {
	Name string
	Span Span
}

func (*VariableExpr) arithmeticExprNode() {}

// GetSpan returns the source range of the variable reference.
func (n *VariableExpr) GetSpan() Span { return n.Span }

// ArithOperator is a binary arithmetic operator.
type ArithOperator uint8

const (
	// ArithAdd adds two arithmetic expressions.
	ArithAdd ArithOperator = iota + 1
	// ArithSubtract subtracts the right expression from the left expression.
	ArithSubtract
	// ArithMultiply multiplies two arithmetic expressions.
	ArithMultiply
	// ArithDivide divides the left expression by the right expression.
	ArithDivide
	// ArithPower raises the left expression to the right expression.
	ArithPower
)

// BinaryArithExpr applies a binary arithmetic operator to two expressions.
type BinaryArithExpr struct {
	Left     ArithmeticExpr
	Operator ArithOperator
	Right    ArithmeticExpr
	Span     Span
}

func (*BinaryArithExpr) arithmeticExprNode() {}

// GetSpan returns the source range of the binary expression.
func (n *BinaryArithExpr) GetSpan() Span { return n.Span }

// UnaryArithOperator is an arithmetic unary operator.
type UnaryArithOperator uint8

const (
	// UnaryArithNegate negates an arithmetic expression.
	UnaryArithNegate UnaryArithOperator = iota + 1
)

// UnaryArithExpr applies a unary arithmetic operator to an expression.
type UnaryArithExpr struct {
	Operator UnaryArithOperator
	Operand  ArithmeticExpr
	Span     Span
}

func (*UnaryArithExpr) arithmeticExprNode() {}

// GetSpan returns the source range of the unary expression.
func (n *UnaryArithExpr) GetSpan() Span { return n.Span }

// BoolLiteral is a Boolean constant.
type BoolLiteral struct {
	Value bool
	Span  Span
}

func (*BoolLiteral) booleanExprNode() {}

// GetSpan returns the source range of the Boolean literal.
func (n *BoolLiteral) GetSpan() Span { return n.Span }

// ComparisonOperator compares two arithmetic expressions.
type ComparisonOperator uint8

const (
	// CompareEqual tests whether two values are equal.
	CompareEqual ComparisonOperator = iota + 1
	// CompareNotEqual tests whether two values are unequal.
	CompareNotEqual
	// CompareLess tests whether the left value is less than the right value.
	CompareLess
	// CompareLessEqual tests whether the left value is at most the right value.
	CompareLessEqual
	// CompareGreater tests whether the left value is greater than the right value.
	CompareGreater
	// CompareGreaterEqual tests whether the left value is at least the right value.
	CompareGreaterEqual
)

// ComparisonExpr compares two arithmetic expressions.
type ComparisonExpr struct {
	Left     ArithmeticExpr
	Operator ComparisonOperator
	Right    ArithmeticExpr
	Span     Span
}

func (*ComparisonExpr) booleanExprNode() {}

// GetSpan returns the source range of the comparison.
func (n *ComparisonExpr) GetSpan() Span { return n.Span }

// LogicalOperator combines two Boolean expressions.
type LogicalOperator uint8

const (
	// LogicalAnd is logical conjunction.
	LogicalAnd LogicalOperator = iota + 1
	// LogicalOr is logical disjunction.
	LogicalOr
)

// BinaryLogicalExpr combines two Boolean expressions.
type BinaryLogicalExpr struct {
	Left     BooleanExpr
	Operator LogicalOperator
	Right    BooleanExpr
	Span     Span
}

func (*BinaryLogicalExpr) booleanExprNode() {}

// GetSpan returns the source range of the logical expression.
func (n *BinaryLogicalExpr) GetSpan() Span { return n.Span }

// UnaryLogicalOperator is a Boolean unary operator.
type UnaryLogicalOperator uint8

const (
	// UnaryLogicalNot negates a Boolean expression.
	UnaryLogicalNot UnaryLogicalOperator = iota + 1
)

// UnaryLogicalExpr applies a unary logical operator to an expression.
type UnaryLogicalExpr struct {
	Operator UnaryLogicalOperator
	Operand  BooleanExpr
	Span     Span
}

func (*UnaryLogicalExpr) booleanExprNode() {}

// GetSpan returns the source range of the unary logical expression.
func (n *UnaryLogicalExpr) GetSpan() Span { return n.Span }

// SkipStmt represents the no-operation statement.
type SkipStmt struct {
	Span Span
}

func (*SkipStmt) stmtNode() {}

// GetSpan returns the source range of the skip statement.
func (n *SkipStmt) GetSpan() Span { return n.Span }

// VarDeclStmt declares a variable and gives it an initial value.
type VarDeclStmt struct {
	Name        string
	Initializer ArithmeticExpr
	Span        Span
}

func (*VarDeclStmt) stmtNode() {}

// GetSpan returns the source range of the declaration.
func (n *VarDeclStmt) GetSpan() Span { return n.Span }

// AssignStmt assigns a new value to an existing variable.
type AssignStmt struct {
	Name  string
	Value ArithmeticExpr
	Span  Span
}

func (*AssignStmt) stmtNode() {}

// GetSpan returns the source range of the assignment.
func (n *AssignStmt) GetSpan() Span { return n.Span }

// ReadStmt reads input into the named variable.
type ReadStmt struct {
	Name string
	Span Span
}

func (*ReadStmt) stmtNode() {}

// GetSpan returns the source range of the input statement.
func (n *ReadStmt) GetSpan() Span { return n.Span }

// PrintStmt outputs the result of an arithmetic expression.
type PrintStmt struct {
	Expression ArithmeticExpr
	Span       Span
}

func (*PrintStmt) stmtNode() {}

// GetSpan returns the source range of the output statement.
func (n *PrintStmt) GetSpan() Span { return n.Span }

// SequenceStmt represents statements executed in their listed order.
type SequenceStmt struct {
	Statements []Stmt
	Span       Span
}

func (*SequenceStmt) stmtNode() {}

// GetSpan returns the source range of the sequence.
func (n *SequenceStmt) GetSpan() Span { return n.Span }

// BlockStmt represents a scoped block of statements.
type BlockStmt struct {
	Statements []Stmt
	Span       Span
}

func (BlockStmt) stmtNode() {}

// GetSpan returns the source range of the block.
func (n BlockStmt) GetSpan() Span { return n.Span }

// IfStmt represents a conditional with two scoped branches.
//
// ElseBranch is required. A parser should represent an omitted else branch as
// a block containing a SkipStmt.
type IfStmt struct {
	Condition  BooleanExpr
	ThenBranch BlockStmt
	ElseBranch BlockStmt
	Span       Span
}

func (*IfStmt) stmtNode() {}

// GetSpan returns the source range of the conditional.
func (n *IfStmt) GetSpan() Span { return n.Span }

// WhileStmt represents a loop with a scoped body.
type WhileStmt struct {
	Condition BooleanExpr
	Body      BlockStmt
	Span      Span
}

func (*WhileStmt) stmtNode() {}

// GetSpan returns the source range of the loop.
func (n *WhileStmt) GetSpan() Span { return n.Span }
