package lexer

import (
	"strings"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/ast"
)

func TestKeywordsAndIdentifiers(t *testing.T) {
	input := "let read print skip if else while true false x whileCount _private balance_1"
	wantTypes := []TokenType{
		Let, Read, Print, Skip, If, Else, While, True, False,
		Identifier, Identifier, Identifier, Identifier, EOF,
	}
	wantLexemes := []string{
		"let", "read", "print", "skip", "if", "else", "while", "true", "false",
		"x", "whileCount", "_private", "balance_1", "",
	}
	assertTokens(t, input, wantTypes, wantLexemes)
}

func TestIntegerLexemesArePreserved(t *testing.T) {
	large := "999999999999999999999999999999999999999999999999999999999999"
	assertTokens(t, "0 10 12345 "+large,
		[]TokenType{Integer, Integer, Integer, Integer, EOF},
		[]string{"0", "10", "12345", large, ""})
}

func TestOperatorsAndPunctuation(t *testing.T) {
	assertTokens(t, "+ - * / ^ == != < <= > >= && || ! = ; ( ) { }",
		[]TokenType{
			Plus, Minus, Star, Slash, Caret, Equal, NotEqual, Less, LessEqual, Greater,
			GreaterEqual, And, Or, Not, Assign, Semicolon, LParen, RParen,
			LBrace, RBrace, EOF,
		},
		[]string{"+", "-", "*", "/", "^", "==", "!=", "<", "<=", ">", ">=", "&&", "||",
			"!", "=", ";", "(", ")", "{", "}", ""})
}

func TestWhitespaceAndPositions(t *testing.T) {
	input := " \tlet\r\n  x\t= 7;\nprint x;"
	tokens := tokenize(t, input)
	if len(tokens) != 9 {
		t.Fatalf("got %d tokens, want 9", len(tokens))
	}
	assertPosition(t, tokens[0], ast.Position{Offset: 2, Line: 1, Column: 3})
	assertPosition(t, tokens[1], ast.Position{Offset: 9, Line: 2, Column: 3})
	assertPosition(t, tokens[2], ast.Position{Offset: 11, Line: 2, Column: 5})
	assertPosition(t, tokens[5], ast.Position{Offset: 16, Line: 3, Column: 1})
	assertPosition(t, tokens[8], ast.Position{Offset: 24, Line: 3, Column: 9})
}

func TestMultipleStatementsAndEOF(t *testing.T) {
	assertTokens(t, "let x = 10;\nprint x + 5;",
		[]TokenType{
			Let, Identifier, Assign, Integer, Semicolon,
			Print, Identifier, Plus, Integer, Semicolon, EOF,
		},
		[]string{"let", "x", "=", "10", ";", "print", "x", "+", "5", ";", ""})
}

func TestEmptySourceProducesEOF(t *testing.T) {
	tokens := tokenize(t, "")
	if len(tokens) != 1 || tokens[0].Type != EOF || tokens[0].Lexeme != "" {
		t.Fatalf("empty source tokens = %#v, want one EOF token", tokens)
	}
	assertPosition(t, tokens[0], ast.Position{Offset: 0, Line: 1, Column: 1})
}

func TestInvalidCharacterReportsPositionAndCanContinue(t *testing.T) {
	l := New("let x;\n  @x")
	for range 3 {
		if _, err := l.NextToken(); err != nil {
			t.Fatalf("unexpected error before invalid character: %v", err)
		}
	}
	token, err := l.NextToken()
	if err == nil {
		t.Fatal("expected an error for '@'")
	}
	lexError, ok := err.(*LexError)
	if !ok {
		t.Fatalf("error type = %T, want *LexError", err)
	}
	if token.Type != Illegal || token.Lexeme != "@" {
		t.Fatalf("invalid token = %#v, want ILLEGAL('@')", token)
	}
	if lexError.Lexeme != "@" || lexError.Position != (ast.Position{Offset: 9, Line: 2, Column: 3}) {
		t.Fatalf("lexical error = %#v, want '@' at 2:3", lexError)
	}
	if !strings.Contains(err.Error(), "2:3") || !strings.Contains(err.Error(), "@") {
		t.Fatalf("error message %q does not identify character and position", err)
	}

	next, err := l.NextToken()
	if err != nil || next.Type != Identifier || next.Lexeme != "x" {
		t.Fatalf("token after invalid character = %#v, %v; want IDENTIFIER('x')", next, err)
	}
}

func TestSingleLogicalOperatorCharactersAreRejected(t *testing.T) {
	for _, input := range []string{"&", "|"} {
		t.Run(input, func(t *testing.T) {
			token, err := New(input).NextToken()
			if err == nil {
				t.Fatalf("expected an error for %q", input)
			}
			if token.Type != Illegal || token.Lexeme != input {
				t.Fatalf("invalid token = %#v, want ILLEGAL(%q)", token, input)
			}
			if !strings.Contains(err.Error(), "1:1") {
				t.Fatalf("error %q has no source position", err)
			}
		})
	}
}

func TestLongestMatchForOperators(t *testing.T) {
	assertTokens(t, "= == ! != < <= > >=",
		[]TokenType{Assign, Equal, Not, NotEqual, Less, LessEqual, Greater, GreaterEqual, EOF},
		[]string{"=", "==", "!", "!=", "<", "<=", ">", ">=", ""})
}

func assertTokens(t *testing.T, input string, wantTypes []TokenType, wantLexemes []string) {
	t.Helper()
	tokens := tokenize(t, input)
	if len(tokens) != len(wantTypes) || len(tokens) != len(wantLexemes) {
		t.Fatalf("got %d tokens, want %d", len(tokens), len(wantTypes))
	}
	for i, token := range tokens {
		if token.Type != wantTypes[i] || token.Lexeme != wantLexemes[i] {
			t.Errorf("token %d = (%s, %q), want (%s, %q)",
				i, token.Type, token.Lexeme, wantTypes[i], wantLexemes[i])
		}
	}
}

func tokenize(t *testing.T, input string) []Token {
	t.Helper()
	tokens, err := New(input).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize(%q): %v", input, err)
	}
	return tokens
}

func assertPosition(t *testing.T, token Token, want ast.Position) {
	t.Helper()
	if token.Position != want {
		t.Errorf("token %q position = %+v, want %+v", token.Lexeme, token.Position, want)
	}
}
