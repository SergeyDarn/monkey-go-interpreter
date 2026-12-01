package lexer

import (
	"errors"
	"unicode/utf8"
)

type TokenType int

const (
	// Single char
	TokenAssign TokenType = iota + 1
	TokenPlus
	TokenMinus
	TokenMultiply
	TokenDivide
	TokenRemainder
	TokenComma
	TokenSemicolon
	TokenNot
	TokenLt
	TokenGt
	TokenOpenParan
	TokenCloseParan
	TokenOpenBracket
	TokenCloseBracket

	// Double char comparison
	TokenEq
	TokenNotEq
	TokenLtEq
	TokenGtEq

	// Keywords
	TokenFunction
	TokenLet
	TokenIf
	TokenElse
	TokenReturn

	// Special
	TokenInt
	TokenBool
	TokenIdentifier
	TokenIllegal
	TokenEOF
)

func (tt TokenType) IsAmbiguous() bool {
	switch tt {
	case TokenAssign, TokenNot, TokenLt, TokenGt:
		return true
	}

	return false
}

var singleCharTokens = []TokenType{
	TokenAssign,
	TokenPlus,
	TokenMinus,
	TokenMultiply,
	TokenDivide,
	TokenRemainder,
	TokenComma,
	TokenSemicolon,
	TokenNot,
	TokenLt,
	TokenGt,
	TokenOpenParan,
	TokenCloseParan,
	TokenOpenBracket,
	TokenCloseBracket,
}

var multiCharTokens = []TokenType{
	TokenEq,
	TokenNotEq,
	TokenLtEq,
	TokenGtEq,

	TokenFunction,
	TokenLet,
	TokenIf,
	TokenElse,
	TokenReturn,
}

var errMatch = errors.New("string doesn't match any tokens")

func matchTokenType(ttypes []TokenType, str string) (TokenType, error) {
	for _, ttype := range ttypes {
		if ttype.String() == str {
			return ttype, nil
		}
	}

	return 0, errMatch
}

func IsCharToken(char rune) bool {
	_, err := TokenTypeFromChar(char)
	return err == nil
}

func TokenTypeFromChar(char rune) (TokenType, error) {
	return matchTokenType(singleCharTokens, string(char))
}

func TokenTypeFromString(str string, exact bool) (TokenType, error) {
	ttype, err := matchTokenType(multiCharTokens, str)
	if err == nil {
		return ttype, nil
	}

	if exact {
		return 0, err
	}

	rune, _ := utf8.DecodeRuneInString(str)
	if IsDigit(rune) {
		return TokenInt, nil
	}

	if IsBoolean(str) {
		return TokenBool, nil
	}

	return TokenIdentifier, nil
}

func IsWhitespace(char rune) bool {
	switch char {
	case ' ', '\t', '\n', '\r':
		return true
	}

	return false
}

func IsDigit(char rune) bool {
	return char >= '0' && char <= '9'
}

func IsBoolean(str string) bool {
	return str == "true" || str == "false"
}

var tokenTypeMap = map[TokenType]string{
	TokenAssign:       "=",
	TokenPlus:         "+",
	TokenMinus:        "-",
	TokenMultiply:     "*",
	TokenDivide:       "/",
	TokenRemainder:    "%",
	TokenComma:        ",",
	TokenSemicolon:    ";",
	TokenNot:          "!",
	TokenLt:           "<",
	TokenGt:           ">",
	TokenOpenParan:    "(",
	TokenCloseParan:   ")",
	TokenOpenBracket:  "{",
	TokenCloseBracket: "}",

	TokenEq:    "==",
	TokenNotEq: "!=",
	TokenLtEq:  "<=",
	TokenGtEq:  ">=",

	TokenFunction: "fn",
	TokenLet:      "let",
	TokenIf:       "if",
	TokenElse:     "else",
	TokenReturn:   "return",

	TokenInt:        "int",
	TokenBool:       "bool",
	TokenIdentifier: "identifier",
	TokenIllegal:    "illegal",
	TokenEOF:        "EOF",
}

func (tt TokenType) String() string {
	return tokenTypeMap[tt]
}

type Token struct {
	Type    TokenType
	Literal string
}

func NewToken(ttype TokenType, literal string) Token {
	return Token{
		Type:    ttype,
		Literal: literal,
	}
}
