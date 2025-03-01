package lexer

import (
	"strings"
	"testing"
)
func TestNextToken(t *testing.T) {
    tests := []struct {
        input             string
        expectedTokenType []TokenType
        expectedLiteral   []string
    }{
        {
            "attr2 : Bool <- false;",
            []TokenType{OBJECTID, COLON, TYPEID, ASSIGN, BOOL_CONST, SEMI, EOF},
            []string{"attr2", ":", "Bool", "<-", "false", ";", ""},
        }, 

        // Basic structure and keywords
        {
            "class Main {};",
            []TokenType{CLASS, TYPEID, LBRACE, RBRACE, SEMI, EOF},
            []string{"class", "Main", "{", "}", ";", ""},
        },
        {
            "let a:A in true",
            []TokenType{LET, OBJECTID, COLON, TYPEID, IN, BOOL_CONST, EOF},
            []string{"let", "a", ":", "A", "in", "true", ""},
        },
        {
            "case a of b:B => false esac",
            []TokenType{CASE, OBJECTID, OF, OBJECTID, COLON, TYPEID, DARROW, BOOL_CONST, ESAC, EOF},
            []string{"case", "a", "of", "b", ":", "B", "=>", "false", "esac", ""},
        },
        {
            "if x < 10 then y <- 20 else z <- 30 fi",
            []TokenType{IF, OBJECTID, LT, INT_CONST, THEN, OBJECTID, ASSIGN, INT_CONST, ELSE, OBJECTID, ASSIGN, INT_CONST, FI, EOF},
            []string{"if", "x", "<", "10", "then", "y", "<-", "20", "else", "z", "<-", "30", "fi", ""},
        },
        {
            "while x < 0 loop x <- x - 1 pool",
            []TokenType{WHILE, OBJECTID, LT, INT_CONST, LOOP, OBJECTID, ASSIGN, OBJECTID, MINUS, INT_CONST, POOL, EOF},
            []string{"while", "x", "<", "0", "loop", "x", "<-", "x", "-", "1", "pool", ""},
        },
        {
            "isvoid x",
            []TokenType{ISVOID, OBJECTID, EOF},
            []string{"isvoid", "x", ""},
        },
        {
            "new T",
            []TokenType{NEW, TYPEID, EOF},
            []string{"new", "T", ""},
        },
        {
            "not a",
            []TokenType{NOT, OBJECTID, EOF},
            []string{"not", "a", ""},
        },
        {
            "self",
            []TokenType{SELF, EOF},
            []string{"self", ""},
        },
        {
            "SELF_TYPE",
            []TokenType{TYPEID, EOF},
            []string{"SELF_TYPE", ""},
        },

        // Strings
        {
            `"Hello, World!"`,
            []TokenType{STR_CONST, EOF},
            []string{"Hello, World!", ""},
        },
        {
            `"This is a \b backspace"`,
            []TokenType{STR_CONST, EOF},
            []string{"This is a \b backspace", ""},
        },
        {
            `"This is a	 tab"`,
            []TokenType{STR_CONST, EOF},
            []string{"This is a\t tab", ""},
        },
        {
            `"This is a \n newline"`,
            []TokenType{STR_CONST, EOF},
            []string{"This is a \n newline", ""},
        },
        {
            `"This is a \f formfeed"`,
            []TokenType{STR_CONST, EOF},
            []string{"This is a \f formfeed", ""},
        },
        {
            `"This is a \\ backslash"`,
            []TokenType{STR_CONST, EOF},
            []string{"This is a \\ backslash", ""},
        },
        {
            `"This is a \" quote"`,
            []TokenType{STR_CONST, EOF},
            []string{"This is a \" quote", ""},
        },
		{
			`"This is a \123 character"`,
			[]TokenType{STR_CONST, EOF},
			[]string{"This is a \\123 character", ""},
		},
        {
            `"This is a
This is not OK"`,
            []TokenType{ERROR},
            []string{"unterminated string constant"},
        },
        // {
        //     `"This is a \0 null"`,
        //     []TokenType{ERROR},
        //     []string{"Null character in string constant"},
        // },
        {
            `"This is a`,
            []TokenType{ERROR, EOF},
            []string{"EOF in string constant", ""},
        },

        // Comments
        {
            "x <- true;-- One line comment\nx <- false;",
            []TokenType{OBJECTID, ASSIGN, BOOL_CONST, SEMI, OBJECTID, ASSIGN, BOOL_CONST, SEMI, EOF},
            []string{"x", "<-", "true", ";", "x", "<-", "false", ";", ""},
        },
        {
            "x <- true; (* Multi-line comment \n second line\n third line comment *) x <- false;",
            []TokenType{OBJECTID, ASSIGN, BOOL_CONST, SEMI, OBJECTID, ASSIGN, BOOL_CONST, SEMI, EOF},
            []string{"x", "<-", "true", ";", "x", "<-", "false", ";", ""},
        },
        {
            "x <- true; (* Nested (* comment *) *) x <- false;",
            []TokenType{OBJECTID, ASSIGN, BOOL_CONST, SEMI, OBJECTID, ASSIGN, BOOL_CONST, SEMI, EOF},
            []string{"x", "<-", "true", ";", "x", "<-", "false", ";", ""},
        },
        {
            "x <- true; (* Unterminated comment",
            []TokenType{OBJECTID, ASSIGN, BOOL_CONST, SEMI, ERROR, EOF},
            []string{"x", "<-", "true", ";", "Unterminated comment", ""},
        },

        // Identifiers
        {
            "a b C d_E F1 G_2",
            []TokenType{OBJECTID, OBJECTID, TYPEID, OBJECTID, TYPEID, TYPEID, EOF},
            []string{"a", "b", "C", "d_E", "F1", "G_2", ""},
        },
        {
            "self SELF_TYPE",
            []TokenType{SELF, TYPEID, EOF},
            []string{"self", "SELF_TYPE", ""},
        },
        {
            "123 4567 890",
            []TokenType{INT_CONST, INT_CONST, INT_CONST, EOF},
            []string{"123", "4567", "890", ""},
        },
        {
            "123abc",
            []TokenType{INT_CONST,OBJECTID, EOF},
            []string{"123", "abc", ""},
        },
		{
            "123*12",
            []TokenType{INT_CONST,TIMES,INT_CONST, EOF},
            []string{"123", "*","12", "" },
        },
		{
            "123-12",
            []TokenType{INT_CONST,MINUS,INT_CONST, EOF},
            []string{"123", "-","12", "" },
        },

        // Special Notation
        {
            "(){};,<=+-@*.",
            []TokenType{LPAREN, RPAREN, LBRACE, RBRACE, SEMI, COMMA, LE, PLUS,MINUS,AT, TIMES, DOT, EOF},
            []string{"(", ")", "{", "}", ";", ",", "<=", "+","-","@", "*", ".", ""},
        },

        // Whitespace
        {
            "   \t\n\r\v  ",
            []TokenType{EOF},
            []string{""},
        },
        {
            " a \t b \n c \r d \v e ",
            []TokenType{OBJECTID, OBJECTID, OBJECTID, OBJECTID, OBJECTID, EOF},
            []string{"a", "b", "c", "d", "e", ""},
        },

    }

    for _, tt := range tests {
        l := NewLexer(strings.NewReader(tt.input))
        for i, expTType := range tt.expectedTokenType {
            tok := l.NextToken()
            if tok.Type != expTType {
                t.Fatalf("[%q]: Wrong token type %d-th Token. expected=%s, got %s, this is the literal %q", tt.input, i, expTType, tok.Type, tok.Literal)
            }
            if tok.Literal != tt.expectedLiteral[i] {
                t.Fatalf("[%q]: Wrong literal at test %d-th Token. expected=%q, got %q", tt.input, i, tt.expectedLiteral[i], tok.Literal)
            }
        }
    }
}


