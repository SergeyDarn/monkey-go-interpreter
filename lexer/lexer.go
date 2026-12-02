// Package lexer parses the provided string into an array of tokens
package lexer

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Lexer struct {
	input    string
	position int
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:    input,
		position: 0,
	}
}

func (l Lexer) charInfo(i int) (rune, int) {
	if l.isEOF() {
		panic("can't read current char: EOF")
	}

	rune, size := utf8.DecodeRuneInString(l.input[i:])
	return rune, size
}

func (l Lexer) currentChar() rune {
	char, _ := l.charInfo(l.position)
	return char
}

func (l Lexer) nextChar() rune {
	_, size := l.charInfo(l.position)

	char, _ := l.charInfo(l.position + size)
	return char
}

func (l *Lexer) next() {
	_, size := l.charInfo(l.position)
	l.position += size
}

func (l *Lexer) eatWhitespace() {
	for !l.isEOF() && IsWhitespace(l.currentChar()) {
		l.next()
	}
}

func (l Lexer) isEOF() bool {
	return l.position >= len(l.input)
}

func (l Lexer) isLastChar() bool {
	return l.position+1 == len(l.input)
}

func (l *Lexer) readChar() (TokenType, error) {
	ttype, err := TokenTypeFromChar(l.currentChar())
	if err != nil {
		return 0, err
	}

	fmt.Println("🪚 readChar ttype:", ttype)
	if !ttype.IsAmbiguous() || l.isLastChar() {
		return ttype, nil
	}

	ttypeForTwo, err := TokenTypeFromString(string(l.currentChar())+string(l.nextChar()), true)
	if err == nil {
		// Skipping 1 additional character because we found a 2 character match
		l.next()
		return ttypeForTwo, nil
	}

	return ttype, nil
}

func (l *Lexer) readStr() Token {
	var sb strings.Builder

	sb.WriteRune(l.currentChar())

	for !IsWhitespace(l.nextChar()) && !IsCharToken(l.nextChar()) {
		sb.WriteRune(l.nextChar())
		l.next()
	}

	ttype, _ := TokenTypeFromString(sb.String(), false)
	return NewToken(ttype, sb.String())
}

func (l *Lexer) ReadToken() Token {
	l.eatWhitespace()

	if l.isEOF() {
		return NewToken(TokenEOF, TokenEOF.String())
	}

	defer l.next()

	ttype, err := l.readChar()
	if err == nil {
		return NewToken(ttype, ttype.String())
	}

	return l.readStr()
}
