// Package lexer parses the provided string into an array of tokens
package lexer

import (
	"errors"
	"fmt"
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

func (l Lexer) charInfo(i int) (rune, int, error) {
	if l.isEOF() {
		return 0, 0, errors.New("can't read current rune: EOF")
	}

	rune, size := utf8.DecodeRuneInString(l.input[i:])
	return rune, size, nil
}

func (l Lexer) currentChar() (rune, error) {
	char, _, err := l.charInfo(l.position)
	return char, err
}

func (l Lexer) nextChar() (rune, error) {
	_, size, err := l.charInfo(l.position)
	if err != nil {
		return 0, err
	}

	char, _, err := l.charInfo(l.position + size)
	return char, err
}

func (l *Lexer) next() {
	_, size, err := l.charInfo(l.position)
	if err != nil {
		panic("next couldn't get current rune info: " + err.Error())
	}

	l.position += size
}

func (l *Lexer) eatWhitespace() error {
	for {
		if l.isEOF() {
			return nil
		}

		char, err := l.currentChar()
		if err != nil {
			return err
		}

		if !IsWhitespace(char) {
			return nil
		}

		l.next()
	}
}

func (l Lexer) isEOF() bool {
	return l.position >= len(l.input)
}

func (l Lexer) isLastChar() bool {
	return l.position+1 == len(l.input)
}

func (l *Lexer) readChar(char rune) (TokenType, error) {
	ttype, err := TokenTypeFromChar(char)
	if err != nil {
		return 0, err
	}

	fmt.Println("🪚 readChar ttype:", ttype)
	if !ttype.IsAmbiguous() || l.isLastChar() {
		return ttype, nil
	}

	nextChar, err := l.nextChar()
	if err != nil {
		return 0, err
	}

	ttypeForTwo, err := TokenTypeFromString(string(char)+string(nextChar), true)
	if err == nil {
		// Skipping 1 additional character because we found a 2 character match
		l.next()
		return ttypeForTwo, nil
	}

	return ttype, nil
}

func (l *Lexer) readStr(str string) (Token, error) {
	fmt.Println("🪚 str:", str)
	nextChar, err := l.nextChar()
	if err != nil {
		return NewToken(0, ""), err
	}

	if !IsWhitespace(nextChar) && !IsCharToken(nextChar) {
		l.next()
		return l.readStr(str + string(nextChar))
	}

	ttype, _ := TokenTypeFromString(str, false)
	return NewToken(ttype, str), nil
}

func (l *Lexer) ReadToken() Token {
	err := l.eatWhitespace()
	if err != nil {
		panic("readToken couldn't eat whitespace: " + err.Error())
	}

	if l.isEOF() {
		return NewToken(TokenEOF, "")
	}

	defer l.next()

	char, err := l.currentChar()
	if err != nil {
		panic("readToken couldn't get current char: " + err.Error())
	}

	ttype, err := l.readChar(char)
	isErrMatch := errors.Is(err, errMatch)
	if err != nil && !isErrMatch {
		panic(fmt.Sprintf("readToken couldn't readChar: %q err: %s", string(char), err.Error()))
	}

	if !isErrMatch {
		return NewToken(ttype, ttype.String())
	}

	token, err := l.readStr(string(char))
	if err != nil {
		panic(fmt.Sprintf("readToken couldn't readStr: %q err: %s", string(char), err.Error()))
	}

	return token
}
