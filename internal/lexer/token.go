// Package lexer converts IMPlex source text into tokens.
package lexer

import "github.com/zakiraghakishiyev/implex/internal/ast"

// TokenType identifies a lexical token.
type TokenType string

const (
	// Illegal represents an invalid source character or operator.
	Illegal TokenType = "ILLEGAL"
	// EOF marks the end of the source.
	EOF TokenType = "EOF"

	// Identifier is a user-defined variable name.
	Identifier TokenType = "IDENTIFIER"
	// Integer is an integer literal.
	Integer TokenType = "INTEGER"

	// Let is the let keyword.
	Let TokenType = "LET"
	// Read is the read keyword.
	Read TokenType = "READ"
	// Print is the print keyword.
	Print TokenType = "PRINT"
	// Skip is the skip keyword.
	Skip TokenType = "SKIP"
	// If is the if keyword.
	If TokenType = "IF"
	// Else is the else keyword.
	Else TokenType = "ELSE"
	// While is the while keyword.
	While TokenType = "WHILE"
	// True is the true keyword.
	True TokenType = "TRUE"
	// False is the false keyword.
	False TokenType = "FALSE"

	// Assign is the assignment operator "=".
	Assign TokenType = "="
	// Equal is the equality operator "==".
	Equal TokenType = "=="
	// NotEqual is the inequality operator "!=".
	NotEqual TokenType = "!="
	// Less is the less-than operator "<".
	Less TokenType = "<"
	// LessEqual is the less-than-or-equal operator "<=".
	LessEqual TokenType = "<="
	// Greater is the greater-than operator ">".
	Greater TokenType = ">"
	// GreaterEqual is the greater-than-or-equal operator ">=".
	GreaterEqual TokenType = ">="
	// And is the logical AND operator "&&".
	And TokenType = "&&"
	// Or is the logical OR operator "||".
	Or TokenType = "||"
	// Not is the logical NOT operator "!".
	Not TokenType = "!"
	// Plus is the addition operator "+".
	Plus TokenType = "+"
	// Minus is the subtraction or negation operator "-".
	Minus TokenType = "-"
	// Star is the multiplication operator "*".
	Star TokenType = "*"
	// Slash is the integer division operator "/".
	Slash TokenType = "/"
	// Caret is the exponentiation operator "^".
	Caret TokenType = "^"

	// Semicolon terminates a statement.
	Semicolon TokenType = ";"
	// LParen is a left parenthesis.
	LParen TokenType = "("
	// RParen is a right parenthesis.
	RParen TokenType = ")"
	// LBrace is a left brace.
	LBrace TokenType = "{"
	// RBrace is a right brace.
	RBrace TokenType = "}"
)

// Token is a lexical unit with its original source text and starting position.
type Token struct {
	Type     TokenType
	Lexeme   string
	Position ast.Position
}
