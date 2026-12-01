package lexer

import (
	"fmt"
	"unicode/utf8"

	"github.com/zakiraghakishiyev/implex/internal/ast"
)

// Lexer reads IMPlex source and returns tokens in source order.
type Lexer struct {
	source string
	offset int
	line   int
	column int
}

// LexError describes an invalid character or unsupported operator.
type LexError struct {
	Lexeme   string
	Position ast.Position
	Reason   string
}

func (e *LexError) Error() string {
	return fmt.Sprintf("lexical error at %d:%d: %s %q",
		e.Position.Line, e.Position.Column, e.Reason, e.Lexeme)
}

// New creates a lexer for source text.
func New(source string) *Lexer {
	return &Lexer{source: source, line: 1, column: 1}
}

// NextToken returns the next token, or a lexical error at the first invalid
// source character. Invalid input is consumed so callers may continue scanning.
func (l *Lexer) NextToken() (Token, error) {
	l.skipWhitespace()
	position := l.position()
	if l.atEnd() {
		return Token{Type: EOF, Position: position}, nil
	}

	start := l.offset
	ch := l.currentByte()
	if isLetter(ch) {
		l.advance()
		for !l.atEnd() && isIdentifierPart(l.currentByte()) {
			l.advance()
		}
		lexeme := l.source[start:l.offset]
		return Token{Type: keywordType(lexeme), Lexeme: lexeme, Position: position}, nil
	}
	if isDigit(ch) {
		l.advance()
		for !l.atEnd() && isDigit(l.currentByte()) {
			l.advance()
		}
		return Token{Type: Integer, Lexeme: l.source[start:l.offset], Position: position}, nil
	}

	switch ch {
	case '=':
		l.advance()
		if l.match('=') {
			return l.token(Equal, start, position), nil
		}
		return l.token(Assign, start, position), nil
	case '!':
		l.advance()
		if l.match('=') {
			return l.token(NotEqual, start, position), nil
		}
		return l.token(Not, start, position), nil
	case '<':
		l.advance()
		if l.match('=') {
			return l.token(LessEqual, start, position), nil
		}
		return l.token(Less, start, position), nil
	case '>':
		l.advance()
		if l.match('=') {
			return l.token(GreaterEqual, start, position), nil
		}
		return l.token(Greater, start, position), nil
	case '&':
		l.advance()
		if l.match('&') {
			return l.token(And, start, position), nil
		}
		return l.illegalToken(start, position, "single '&' is invalid; use '&&'")
	case '|':
		l.advance()
		if l.match('|') {
			return l.token(Or, start, position), nil
		}
		return l.illegalToken(start, position, "single '|' is invalid; use '||'")
	case '+':
		l.advance()
		return l.token(Plus, start, position), nil
	case '-':
		l.advance()
		return l.token(Minus, start, position), nil
	case '*':
		l.advance()
		return l.token(Star, start, position), nil
	case '/':
		l.advance()
		return l.token(Slash, start, position), nil
	case '^':
		l.advance()
		return l.token(Caret, start, position), nil
	case ';':
		l.advance()
		return l.token(Semicolon, start, position), nil
	case '(':
		l.advance()
		return l.token(LParen, start, position), nil
	case ')':
		l.advance()
		return l.token(RParen, start, position), nil
	case '{':
		l.advance()
		return l.token(LBrace, start, position), nil
	case '}':
		l.advance()
		return l.token(RBrace, start, position), nil
	default:
		l.advance()
		return l.illegalToken(start, position, "invalid character")
	}
}

// Tokenize scans the entire source and includes one EOF token at the end.
// It returns the first lexical error encountered.
func (l *Lexer) Tokenize() ([]Token, error) {
	tokens := make([]Token, 0)
	for {
		token, err := l.NextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
		if token.Type == EOF {
			return tokens, nil
		}
	}
}

func (l *Lexer) token(tokenType TokenType, start int, position ast.Position) Token {
	return Token{Type: tokenType, Lexeme: l.source[start:l.offset], Position: position}
}

func (l *Lexer) illegalToken(start int, position ast.Position, reason string) (Token, error) {
	lexeme := l.source[start:l.offset]
	token := Token{Type: Illegal, Lexeme: lexeme, Position: position}
	return token, &LexError{Lexeme: lexeme, Position: position, Reason: reason}
}

func (l *Lexer) skipWhitespace() {
	for !l.atEnd() {
		switch l.currentByte() {
		case ' ', '\t', '\r', '\n':
			l.advance()
		default:
			return
		}
	}
}

func (l *Lexer) position() ast.Position {
	return ast.Position{Offset: l.offset, Line: l.line, Column: l.column}
}

func (l *Lexer) atEnd() bool {
	return l.offset >= len(l.source)
}

func (l *Lexer) currentByte() byte {
	return l.source[l.offset]
}

func (l *Lexer) match(want byte) bool {
	if l.atEnd() || l.currentByte() != want {
		return false
	}
	l.advance()
	return true
}

func (l *Lexer) advance() {
	if l.atEnd() {
		return
	}
	ch, size := utf8.DecodeRuneInString(l.source[l.offset:])
	l.offset += size
	switch ch {
	case '\r':
		if l.offset < len(l.source) && l.source[l.offset] == '\n' {
			l.offset++
		}
		l.line++
		l.column = 1
	case '\n':
		l.line++
		l.column = 1
	default:
		l.column++
	}
}

func isLetter(ch byte) bool {
	return ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isIdentifierPart(ch byte) bool {
	return isLetter(ch) || isDigit(ch)
}

func keywordType(lexeme string) TokenType {
	switch lexeme {
	case "let":
		return Let
	case "read":
		return Read
	case "print":
		return Print
	case "skip":
		return Skip
	case "if":
		return If
	case "else":
		return Else
	case "while":
		return While
	case "true":
		return True
	case "false":
		return False
	default:
		return Identifier
	}
}
