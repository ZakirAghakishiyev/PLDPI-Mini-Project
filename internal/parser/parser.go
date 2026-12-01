// Package parser parses IMPlex tokens into an abstract syntax tree.
package parser

import (
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/zakiraghakishiyev/implex/internal/ast"
	"github.com/zakiraghakishiyev/implex/internal/lexer"
)

const minInt64Magnitude = "9223372036854775808"

// Parser consumes tokens in source order and constructs an IMPlex AST.
type Parser struct {
	tokens []lexer.Token
	index  int
}

// ParseError describes a syntax error at the current or offending token.
type ParseError struct {
	Position ast.Position
	Message  string
	Token    lexer.Token
}

func (e *ParseError) Error() string {
	found := string(e.Token.Type)
	if e.Token.Lexeme != "" {
		found += fmt.Sprintf(" %q", e.Token.Lexeme)
	}
	return fmt.Sprintf("parse error at %d:%d: %s (found %s)",
		e.Position.Line, e.Position.Column, e.Message, found)
}

// New creates a parser for tokens. An EOF token is added if the input omits it.
func New(tokens []lexer.Token) *Parser {
	parserTokens := append([]lexer.Token(nil), tokens...)
	if len(parserTokens) == 0 || parserTokens[len(parserTokens)-1].Type != lexer.EOF {
		position := ast.Position{Line: 1, Column: 1}
		if len(parserTokens) > 0 {
			position = tokenEndPosition(parserTokens[len(parserTokens)-1])
		}
		parserTokens = append(parserTokens, lexer.Token{Type: lexer.EOF, Position: position})
	}
	return &Parser{tokens: parserTokens}
}

// ParseProgram parses all tokens into a program.
func (p *Parser) ParseProgram() (*ast.Program, error) {
	statements := make([]ast.Stmt, 0)
	start := p.current().Position
	for p.current().Type != lexer.EOF {
		statement, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement)
	}

	end := p.current().Position
	if len(statements) > 0 {
		start = statements[0].GetSpan().Start
		end = statements[len(statements)-1].GetSpan().End
	}
	return &ast.Program{
		Statements: statements,
		Span:       ast.Span{Start: start, End: end},
	}, nil
}

func (p *Parser) parseStatement() (ast.Stmt, error) {
	switch p.current().Type {
	case lexer.Skip:
		return p.parseSkipStatement()
	case lexer.Let:
		return p.parseDeclaration()
	case lexer.Read:
		return p.parseReadStatement()
	case lexer.Print:
		return p.parsePrintStatement()
	case lexer.LBrace:
		return p.parseBlock()
	case lexer.If:
		return p.parseIfStatement()
	case lexer.While:
		return p.parseWhileStatement()
	case lexer.Identifier:
		return p.parseAssignment()
	default:
		return nil, p.errorf("expected a statement")
	}
}

func (p *Parser) parseSkipStatement() (ast.Stmt, error) {
	start := p.advance().Position
	semicolon, err := p.expect(lexer.Semicolon, "';' after skip")
	if err != nil {
		return nil, err
	}
	return &ast.SkipStmt{Span: ast.Span{Start: start, End: tokenEndPosition(semicolon)}}, nil
}

func (p *Parser) parseDeclaration() (ast.Stmt, error) {
	start := p.advance().Position
	name, err := p.expect(lexer.Identifier, "a variable name after 'let'")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.Assign, "'=' after the variable name"); err != nil {
		return nil, err
	}
	value, err := p.parseArithmeticExpression()
	if err != nil {
		return nil, err
	}
	semicolon, err := p.expect(lexer.Semicolon, "';' after the declaration")
	if err != nil {
		return nil, err
	}
	return &ast.VarDeclStmt{
		Name:        name.Lexeme,
		Initializer: value,
		Span:        ast.Span{Start: start, End: tokenEndPosition(semicolon)},
	}, nil
}

func (p *Parser) parseAssignment() (ast.Stmt, error) {
	name := p.advance()
	if _, err := p.expect(lexer.Assign, "'=' after the assignment target"); err != nil {
		return nil, err
	}
	value, err := p.parseArithmeticExpression()
	if err != nil {
		return nil, err
	}
	semicolon, err := p.expect(lexer.Semicolon, "';' after the assignment")
	if err != nil {
		return nil, err
	}
	return &ast.AssignStmt{
		Name:  name.Lexeme,
		Value: value,
		Span:  ast.Span{Start: name.Position, End: tokenEndPosition(semicolon)},
	}, nil
}

func (p *Parser) parseReadStatement() (ast.Stmt, error) {
	start := p.advance().Position
	name, err := p.expect(lexer.Identifier, "a variable name after 'read'")
	if err != nil {
		return nil, err
	}
	semicolon, err := p.expect(lexer.Semicolon, "';' after the read target")
	if err != nil {
		return nil, err
	}
	return &ast.ReadStmt{
		Name: name.Lexeme,
		Span: ast.Span{Start: start, End: tokenEndPosition(semicolon)},
	}, nil
}

func (p *Parser) parsePrintStatement() (ast.Stmt, error) {
	start := p.advance().Position
	expression, err := p.parseArithmeticExpression()
	if err != nil {
		return nil, err
	}
	semicolon, err := p.expect(lexer.Semicolon, "';' after the print expression")
	if err != nil {
		return nil, err
	}
	return &ast.PrintStmt{
		Expression: expression,
		Span:       ast.Span{Start: start, End: tokenEndPosition(semicolon)},
	}, nil
}

func (p *Parser) parseBlock() (ast.BlockStmt, error) {
	opening, err := p.expect(lexer.LBrace, "'{' to start a block")
	if err != nil {
		return ast.BlockStmt{}, err
	}
	statements := make([]ast.Stmt, 0)
	for p.current().Type != lexer.RBrace && p.current().Type != lexer.EOF {
		statement, err := p.parseStatement()
		if err != nil {
			return ast.BlockStmt{}, err
		}
		statements = append(statements, statement)
	}
	closing, err := p.expect(lexer.RBrace, "'}' to close the block")
	if err != nil {
		return ast.BlockStmt{}, err
	}
	return ast.BlockStmt{
		Statements: statements,
		Span:       ast.Span{Start: opening.Position, End: tokenEndPosition(closing)},
	}, nil
}

func (p *Parser) parseIfStatement() (ast.Stmt, error) {
	start := p.advance().Position
	condition, err := p.parseBooleanExpression()
	if err != nil {
		return nil, err
	}
	thenBranch, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	elseBranch := ast.BlockStmt{
		Statements: []ast.Stmt{&ast.SkipStmt{
			Span: emptySpan(thenBranch.Span.End),
		}},
		Span: emptySpan(thenBranch.Span.End),
	}
	end := thenBranch.Span.End
	if p.current().Type == lexer.Else {
		p.advance()
		elseBranch, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
		end = elseBranch.Span.End
	}

	return &ast.IfStmt{
		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
		Span:       ast.Span{Start: start, End: end},
	}, nil
}

func (p *Parser) parseWhileStatement() (ast.Stmt, error) {
	start := p.advance().Position
	condition, err := p.parseBooleanExpression()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.WhileStmt{
		Condition: condition,
		Body:      body,
		Span:      ast.Span{Start: start, End: body.Span.End},
	}, nil
}

func (p *Parser) parseArithmeticExpression() (ast.ArithmeticExpr, error) {
	return p.parseArithmeticAt(1)
}

func (p *Parser) parseArithmeticAt(minPrecedence int) (ast.ArithmeticExpr, error) {
	left, err := p.parseArithmeticPrefix()
	if err != nil {
		return nil, err
	}
	for {
		precedence, operator := arithmeticOperator(p.current().Type)
		if precedence < minPrecedence {
			return left, nil
		}
		p.advance()
		rightPrecedence := precedence + 1
		if operator == ast.ArithPower {
			rightPrecedence = precedence
		}
		right, err := p.parseArithmeticAt(rightPrecedence)
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryArithExpr{
			Left:     left,
			Operator: operator,
			Right:    right,
			Span:     ast.Span{Start: left.GetSpan().Start, End: right.GetSpan().End},
		}
	}
}

func (p *Parser) parseArithmeticPrefix() (ast.ArithmeticExpr, error) {
	token := p.current()
	switch token.Type {
	case lexer.Integer:
		p.advance()
		value, err := strconv.ParseInt(token.Lexeme, 10, 64)
		if err != nil {
			return nil, p.errorAt(token, "integer literal %q is outside the signed 64-bit range", token.Lexeme)
		}
		return &ast.IntLiteral{
			Value: value,
			Span:  ast.Span{Start: token.Position, End: tokenEndPosition(token)},
		}, nil
	case lexer.Identifier:
		p.advance()
		return &ast.VariableExpr{
			Name: token.Lexeme,
			Span: ast.Span{Start: token.Position, End: tokenEndPosition(token)},
		}, nil
	case lexer.Minus:
		operator := p.advance()
		if p.current().Type == lexer.Integer && p.current().Lexeme == minInt64Magnitude {
			literal := p.advance()
			return &ast.IntLiteral{
				Value: -1 << 63,
				Span:  ast.Span{Start: operator.Position, End: tokenEndPosition(literal)},
			}, nil
		}
		operand, err := p.parseArithmeticAt(3)
		if err != nil {
			return nil, err
		}
		return &ast.UnaryArithExpr{
			Operator: ast.UnaryArithNegate,
			Operand:  operand,
			Span:     ast.Span{Start: operator.Position, End: operand.GetSpan().End},
		}, nil
	case lexer.LParen:
		opening := p.advance()
		expression, err := p.parseArithmeticExpression()
		if err != nil {
			return nil, err
		}
		closing, err := p.expect(lexer.RParen, "')' after the arithmetic expression")
		if err != nil {
			return nil, err
		}
		setExpressionSpan(expression, ast.Span{Start: opening.Position, End: tokenEndPosition(closing)})
		return expression, nil
	default:
		return nil, p.errorf("expected an arithmetic expression")
	}
}

func (p *Parser) parseBooleanExpression() (ast.BooleanExpr, error) {
	return p.parseBooleanOr()
}

func (p *Parser) parseBooleanOr() (ast.BooleanExpr, error) {
	left, err := p.parseBooleanAnd()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.Or {
		p.advance()
		right, err := p.parseBooleanAnd()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryLogicalExpr{
			Left:     left,
			Operator: ast.LogicalOr,
			Right:    right,
			Span:     ast.Span{Start: left.GetSpan().Start, End: right.GetSpan().End},
		}
	}
	return left, nil
}

func (p *Parser) parseBooleanAnd() (ast.BooleanExpr, error) {
	left, err := p.parseBooleanNot()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.And {
		p.advance()
		right, err := p.parseBooleanNot()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryLogicalExpr{
			Left:     left,
			Operator: ast.LogicalAnd,
			Right:    right,
			Span:     ast.Span{Start: left.GetSpan().Start, End: right.GetSpan().End},
		}
	}
	return left, nil
}

func (p *Parser) parseBooleanNot() (ast.BooleanExpr, error) {
	if p.current().Type == lexer.Not {
		operator := p.advance()
		operand, err := p.parseBooleanNot()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryLogicalExpr{
			Operator: ast.UnaryLogicalNot,
			Operand:  operand,
			Span:     ast.Span{Start: operator.Position, End: operand.GetSpan().End},
		}, nil
	}
	return p.parseBooleanPrimary()
}

func (p *Parser) parseBooleanPrimary() (ast.BooleanExpr, error) {
	token := p.current()
	switch token.Type {
	case lexer.True, lexer.False:
		p.advance()
		return &ast.BoolLiteral{
			Value: token.Type == lexer.True,
			Span:  ast.Span{Start: token.Position, End: tokenEndPosition(token)},
		}, nil
	case lexer.LParen:
		if p.parenthesesContainBooleanSyntax() {
			opening := p.advance()
			expression, err := p.parseBooleanExpression()
			if err != nil {
				return nil, err
			}
			closing, err := p.expect(lexer.RParen, "')' after the Boolean expression")
			if err != nil {
				return nil, err
			}
			setExpressionSpan(expression, ast.Span{Start: opening.Position, End: tokenEndPosition(closing)})
			return expression, nil
		}
	}
	return p.parseComparison()
}

func (p *Parser) parseComparison() (ast.BooleanExpr, error) {
	left, err := p.parseArithmeticExpression()
	if err != nil {
		return nil, err
	}
	operatorToken := p.current()
	operator, ok := comparisonOperator(operatorToken.Type)
	if !ok {
		return nil, p.errorf("expected a comparison operator after the arithmetic expression")
	}
	p.advance()
	right, err := p.parseArithmeticExpression()
	if err != nil {
		return nil, err
	}
	if _, chained := comparisonOperator(p.current().Type); chained {
		return nil, p.errorf("chained comparisons are not supported")
	}
	return &ast.ComparisonExpr{
		Left:     left,
		Operator: operator,
		Right:    right,
		Span:     ast.Span{Start: left.GetSpan().Start, End: right.GetSpan().End},
	}, nil
}

func (p *Parser) parenthesesContainBooleanSyntax() bool {
	if p.current().Type != lexer.LParen {
		return false
	}
	depth := 0
	hasBooleanSyntax := false
	for index := p.index; index < len(p.tokens); index++ {
		tokenType := p.tokens[index].Type
		switch tokenType {
		case lexer.LParen:
			depth++
		case lexer.RParen:
			depth--
			if depth == 0 {
				return hasBooleanSyntax
			}
		case lexer.True, lexer.False, lexer.Not, lexer.And, lexer.Or,
			lexer.Equal, lexer.NotEqual, lexer.Less, lexer.LessEqual,
			lexer.Greater, lexer.GreaterEqual:
			hasBooleanSyntax = true
		}
	}
	return false
}

func (p *Parser) expect(tokenType lexer.TokenType, expected string) (lexer.Token, error) {
	token := p.current()
	if token.Type != tokenType {
		return lexer.Token{}, p.errorf("expected %s", expected)
	}
	return p.advance(), nil
}

func (p *Parser) current() lexer.Token {
	if p.index >= len(p.tokens) {
		return lexer.Token{Type: lexer.EOF, Position: ast.Position{Line: 1, Column: 1}}
	}
	return p.tokens[p.index]
}

func (p *Parser) advance() lexer.Token {
	token := p.current()
	if token.Type != lexer.EOF && p.index < len(p.tokens)-1 {
		p.index++
	}
	return token
}

func (p *Parser) errorf(format string, args ...interface{}) error {
	return p.errorAt(p.current(), format, args...)
}

func (p *Parser) errorAt(token lexer.Token, format string, args ...interface{}) error {
	return &ParseError{
		Position: token.Position,
		Message:  fmt.Sprintf(format, args...),
		Token:    token,
	}
}

func arithmeticOperator(tokenType lexer.TokenType) (int, ast.ArithOperator) {
	switch tokenType {
	case lexer.Plus:
		return 1, ast.ArithAdd
	case lexer.Minus:
		return 1, ast.ArithSubtract
	case lexer.Star:
		return 2, ast.ArithMultiply
	case lexer.Slash:
		return 2, ast.ArithDivide
	case lexer.Caret:
		return 3, ast.ArithPower
	default:
		return 0, 0
	}
}

func comparisonOperator(tokenType lexer.TokenType) (ast.ComparisonOperator, bool) {
	switch tokenType {
	case lexer.Equal:
		return ast.CompareEqual, true
	case lexer.NotEqual:
		return ast.CompareNotEqual, true
	case lexer.Less:
		return ast.CompareLess, true
	case lexer.LessEqual:
		return ast.CompareLessEqual, true
	case lexer.Greater:
		return ast.CompareGreater, true
	case lexer.GreaterEqual:
		return ast.CompareGreaterEqual, true
	default:
		return 0, false
	}
}

func setExpressionSpan(expression ast.Node, span ast.Span) {
	switch node := expression.(type) {
	case *ast.IntLiteral:
		node.Span = span
	case *ast.VariableExpr:
		node.Span = span
	case *ast.BinaryArithExpr:
		node.Span = span
	case *ast.UnaryArithExpr:
		node.Span = span
	case *ast.BoolLiteral:
		node.Span = span
	case *ast.ComparisonExpr:
		node.Span = span
	case *ast.BinaryLogicalExpr:
		node.Span = span
	case *ast.UnaryLogicalExpr:
		node.Span = span
	}
}

func tokenEndPosition(token lexer.Token) ast.Position {
	position := token.Position
	position.Offset += len(token.Lexeme)
	position.Column += utf8.RuneCountInString(token.Lexeme)
	return position
}

func emptySpan(position ast.Position) ast.Span {
	return ast.Span{Start: position, End: position}
}
