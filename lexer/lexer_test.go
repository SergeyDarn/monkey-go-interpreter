package lexer

import (
	"fmt"
	"testing"
)

func TestOneCharTokens(t *testing.T) {
	const input = "!+-/%=(){},;<>"
	fmt.Println("Test input: " + input)
	want := []Token{
		NewToken(TokenNot, "!"),
		NewToken(TokenPlus, "+"),
		NewToken(TokenMinus, "-"),
		NewToken(TokenDivide, "/"),
		NewToken(TokenRemainder, "%"),
		NewToken(TokenAssign, "="),
		NewToken(TokenOpenParan, "("),
		NewToken(TokenCloseParan, ")"),
		NewToken(TokenOpenBracket, "{"),
		NewToken(TokenCloseBracket, "}"),
		NewToken(TokenComma, ","),
		NewToken(TokenSemicolon, ";"),
		NewToken(TokenLt, "<"),
		NewToken(TokenGt, ">"),
		NewToken(TokenEOF, "EOF"),
	}

	testLexer(t, input, want)
}

func TestTwoCharTokens(t *testing.T) {
	const input = `
		== =
		<<=<
		!!=!
		>>=>

	`
	fmt.Println("Test input: " + input)
	want := []Token{
		NewToken(TokenEq, "=="),
		NewToken(TokenAssign, "="),

		NewToken(TokenLt, "<"),
		NewToken(TokenLtEq, "<="),
		NewToken(TokenLt, "<"),

		NewToken(TokenNot, "!"),
		NewToken(TokenNotEq, "!="),
		NewToken(TokenNot, "!"),

		NewToken(TokenGt, ">"),
		NewToken(TokenGtEq, ">="),
		NewToken(TokenGt, ">"),

		NewToken(TokenEOF, "EOF"),
	}

	testLexer(t, input, want)
}

func TestSimpelMathOperators(t *testing.T) {
	const input = "+=-/*%<>"
	fmt.Println("Test input: " + input)
	want := []Token{
		NewToken(TokenPlus, "+"),
		NewToken(TokenAssign, "="),
		NewToken(TokenMinus, "-"),
		NewToken(TokenDivide, "/"),
		NewToken(TokenMultiply, "*"),
		NewToken(TokenRemainder, "%"),
		NewToken(TokenLt, "<"),
		NewToken(TokenGt, ">"),

		NewToken(TokenEOF, "EOF"),
	}

	testLexer(t, input, want)
}

func TestIfElseFunctionTokens(t *testing.T) {
	const input = `
        fn avenger(is_cool) {
             if (is_cool) {
                 return 1;
             } else {
                 return 0;
             }
         }
	`
	fmt.Println("Test input: " + input)
	want := []Token{
		NewToken(TokenFunction, "fn"),
		NewToken(TokenIdentifier, "avenger"),
		NewToken(TokenOpenParan, "("),
		NewToken(TokenIdentifier, "is_cool"),
		NewToken(TokenCloseParan, ")"),
		NewToken(TokenOpenBracket, "{"),

		NewToken(TokenIf, "if"),
		NewToken(TokenOpenParan, "("),
		NewToken(TokenIdentifier, "is_cool"),
		NewToken(TokenCloseParan, ")"),
		NewToken(TokenOpenBracket, "{"),

		NewToken(TokenReturn, "return"),
		NewToken(TokenInt, "1"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenCloseBracket, "}"),
		NewToken(TokenElse, "else"),
		NewToken(TokenOpenBracket, "{"),

		NewToken(TokenReturn, "return"),
		NewToken(TokenInt, "0"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenCloseBracket, "}"),

		NewToken(TokenCloseBracket, "}"),

		NewToken(TokenEOF, "EOF"),
	}

	testLexer(t, input, want)
}

func TestBoolTokens(t *testing.T) {
	const input = `
         let is_admin = false;
         let is_user = true;
    `

	fmt.Println("Test input: " + input)
	want := []Token{
		NewToken(TokenLet, "let"),
		NewToken(TokenIdentifier, "is_admin"),
		NewToken(TokenAssign, "="),
		NewToken(TokenBool, "false"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenLet, "let"),
		NewToken(TokenIdentifier, "is_user"),
		NewToken(TokenAssign, "="),
		NewToken(TokenBool, "true"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenEOF, "EOF"),
	}

	testLexer(t, input, want)
}

func TestCommon(t *testing.T) {
	const input = `
        let five = 5;
        let ten = 10;
        let add = fn(x, y) {
            x + y;
        };
        let result = add(five, ten);
    `

	fmt.Println("Test input: " + input)
	want := []Token{
		NewToken(TokenLet, "let"),
		NewToken(TokenIdentifier, "five"),
		NewToken(TokenAssign, "="),
		NewToken(TokenInt, "5"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenLet, "let"),
		NewToken(TokenIdentifier, "ten"),
		NewToken(TokenAssign, "="),
		NewToken(TokenInt, "10"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenLet, "let"),
		NewToken(TokenIdentifier, "add"),
		NewToken(TokenAssign, "="),
		NewToken(TokenFunction, "fn"),
		NewToken(TokenOpenParan, "("),
		NewToken(TokenIdentifier, "x"),
		NewToken(TokenComma, ","),
		NewToken(TokenIdentifier, "y"),
		NewToken(TokenCloseParan, ")"),
		NewToken(TokenOpenBracket, "{"),

		NewToken(TokenIdentifier, "x"),
		NewToken(TokenPlus, "+"),
		NewToken(TokenIdentifier, "y"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenCloseBracket, "}"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenLet, "let"),
		NewToken(TokenIdentifier, "result"),
		NewToken(TokenAssign, "="),
		NewToken(TokenIdentifier, "add"),
		NewToken(TokenOpenParan, "("),
		NewToken(TokenIdentifier, "five"),
		NewToken(TokenComma, ","),
		NewToken(TokenIdentifier, "ten"),
		NewToken(TokenCloseParan, ")"),
		NewToken(TokenSemicolon, ";"),

		NewToken(TokenEOF, "EOF"),
	}

	testLexer(t, input, want)
}

func testLexer(t *testing.T, input string, want []Token) {
	l := NewLexer(input)
	fail := false

	for _, wantToken := range want {
		got := l.ReadToken()

		if wantToken.Type != got.Type {
			t.Logf("wanted type %q, got %q", wantToken.Type, got.Type)
			fail = true
		}

		if wantToken.Literal != got.Literal {
			t.Logf("wanted literal %q, got %q", wantToken.Literal, got.Literal)
			fail = true
		}
	}

	if fail {
		t.Fail()
	}
}
