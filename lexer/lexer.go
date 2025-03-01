package lexer

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

type TokenType int

// The list of token types
const (
	EOF TokenType = iota
	ERROR

	// self and self_type
	SELF
	SELF_TYPE

	// Keywords
	CLASS
	INHERITS
	ISVOID
	IF
	ELSE
	FI
	THEN
	LET
	IN
	WHILE
	CASE
	ESAC
	LOOP
	POOL
	NEW
	OF
	NOT

	// Data types
	STR_CONST
	BOOL_CONST
	INT_CONST

	// Identifiers
	TYPEID
	OBJECTID

	// Operators
	ASSIGN // <-
	DARROW // =>
	LT     // <
	LE     // <=
	EQ     // =
	PLUS   // +
	MINUS  // -
	TIMES  // *
	DIVIDE // /
	LPAREN // (
	RPAREN // )
	LBRACE // {
	RBRACE // }
	SEMI   // ;
	COLON  // :
	COMMA  // ,
	DOT    // .
	AT     // @
	NEG    // ~
	AND	// &
	OR
	LBRACKET // [
	RBRACKET // ]
)

func (tt TokenType) String() string {
    return [...]string{
        "EOF",        // 0
        "ERROR",      // 1
        "SELF",       // 2
        "SELF_TYPE",  // 3
        "CLASS",      // 4
        "INHERITS",   // 5
        "ISVOID",     // 6
        "IF",         // 7
        "ELSE",       // 8
        "FI",         // 9
        "THEN",       // 10
        "LET",        // 11
        "IN",         // 12
        "WHILE",      // 13
        "CASE",       // 14
        "ESAC",       // 15
        "LOOP",       // 16
        "POOL",       // 17
        "NEW",        // 18
        "OF",         // 19
        "NOT",        // 20
        "STR_CONST",  // 21
        "BOOL_CONST", // 22
        "INT_CONST",  // 23
        "TYPEID",     // 24
        "OBJECTID",   // 25
        "ASSIGN",     // 26
        "DARROW",     // 27
        "LT",         // 28
        "LE",         // 29
        "EQ",         // 30
        "PLUS",       // 31
        "MINUS",      // 32
        "TIMES",      // 33
        "DIVIDE",     // 34
        "LPAREN",     // 35
        "RPAREN",     // 36
        "LBRACE",     // 37
        "RBRACE",     // 38
        "SEMI",       // 39
        "COLON",      // 40
        "COMMA",      // 41
        "DOT",        // 42
        "AT",         // 43
        "NEG",        // 44
		"AND",        // 45
		"OR",         // 46
		"LBRACKET",   // 47
		"RBRACKET",   // 48
    }[tt]
}

// Token represents a lexical token with its type, value, and position.
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

// Lexer is the lexical analyzer.
type Lexer struct {
	reader *bufio.Reader
	line   int
	column int
	char   rune
}

// NewLexer creates a new lexer from an io.Reader
func NewLexer(reader io.Reader) *Lexer {
	l := &Lexer{
		reader: bufio.NewReader(reader),
		line:   1,
		column: 0,
		char:   ' ',
	}
	return l
}

// readChar reads the next character from the input.
func (l *Lexer) readChar() {
	var err error
	l.char, _, err = l.reader.ReadRune()
	if err != nil {
		l.char = 0 // EOF
	}

	l.column++
	if l.char == '\n' {
		l.line++
		l.column = 0
	}
}

// peekChar returns the next character without advancing the stream.
func (l *Lexer) peekChar() rune {
	char, _, err := l.reader.ReadRune()
	if err != nil {
		return 0
	}
	l.reader.UnreadRune()
	return char
}

// skipWhiteSpace whitespace characters.
func (l *Lexer) skipWhiteSpace() {
	for unicode.IsSpace(l.char) {
		l.readChar()
	}
}

func (l *Lexer) readNumber() (string, bool) {
	var sb strings.Builder
	for unicode.IsDigit(l.char) {
		sb.WriteRune(l.char)
		l.readChar()
	}
	
	return sb.String(), true
}

func isIdentifierStart(char rune) bool {
	return unicode.IsLetter(char) || char == '_'
}

func isIdentifierPart(char rune) bool {
	return isIdentifierStart(char) || unicode.IsDigit(char)
}

func (l *Lexer) readIdentifier() string {
	var sb strings.Builder
	for isIdentifierPart(l.char) {
		sb.WriteRune(l.char)
		l.readChar()
	}
	return sb.String()
}

func (l *Lexer) readString() (string, error) {
	var sb strings.Builder
	l.readChar() // Move past the opening quote

	for l.char != '"' {
		if l.char == 0 {
			return "", fmt.Errorf("EOF in string constant")
		}
		if l.char == '\n' {
			return "", fmt.Errorf("unterminated string constant")
		}
		if l.char == '\\' {
			l.readChar() // Move past the backslash
			switch l.char {
			case 'b':
				sb.WriteRune('\b')
			case 't':
				sb.WriteRune('\t')
			case 'n':
				sb.WriteRune('\n')
			case 'f':
				sb.WriteRune('\f')
			case '\\':
				sb.WriteRune('\\')
			case '"':
				sb.WriteRune('"')
			default:
				// For any other character after a backslash, just write it as is
				sb.WriteRune('\\')   // Write the backslash
				sb.WriteRune(l.char) // Write the character following the backslash
			}
		} else {
			sb.WriteRune(l.char)
		}
		l.readChar()
	}

	l.readChar() // Move past the closing quote
	return sb.String(), nil
}

func (l *Lexer) NextToken() Token {
	l.skipWhiteSpace()

	tok := Token{
		Line:   l.line,
		Column: l.column,
	}

	switch {
	case l.char == 0:
		tok.Type = EOF
		tok.Literal = ""
	case l.char == '(':
		if l.peekChar() == '*' {
			// This is a multi-line comment
			l.readChar() // Read the '*'
			l.readChar() // Move past the '(*'
			depth := 1
			for depth > 0 {
				if l.char == 0 {
					// End of file reached without closing the comment
					// Handle error or return an appropriate token
					tok.Type = ERROR
					tok.Literal = "Unterminated comment"
					return tok
				}
				if l.char == '*' && l.peekChar() == ')' {
					l.readChar() // Read the '*'
					l.readChar() // Read the ')'
					depth--
				} else if l.char == '(' && l.peekChar() == '*' {
					l.readChar() // Read the '('
					l.readChar() // Read the '*'
					depth++
				} else {
					l.readChar()
				}
			}
			return l.NextToken() // Skip the comment and get the next token
		} else {
			tok.Type = LPAREN
			tok.Literal = "("
			l.readChar()
		}
	case l.char == ')':
		tok.Type = RPAREN
		tok.Literal = ")"
		l.readChar()
	case l.char == '{':
		tok.Type = LBRACE
		tok.Literal = "{"
		l.readChar()
	case l.char == '}':
		tok.Type = RBRACE
		tok.Literal = "}"
		l.readChar()
	case l.char == '[':
		tok.Type = LBRACKET
		tok.Literal = "["
		l.readChar()
	case l.char == ']':
		tok.Type = RBRACKET
		tok.Literal = "]"
		l.readChar()
	case l.char == ';':
		tok.Type = SEMI
		tok.Literal = ";"
		l.readChar()
	case l.char == ':':
		tok.Type = COLON
		tok.Literal = ":"
		l.readChar()
	case l.char == ',':
		tok.Type = COMMA
		tok.Literal = ","
		l.readChar()
	case l.char == '+':
		tok.Type = PLUS
		tok.Literal = "+"
		l.readChar()
	case l.char == '*':
		tok.Type = TIMES
		tok.Literal = "*"
		l.readChar()
	case l.char == '@':
		tok.Type = AT
		tok.Literal = "@"
		l.readChar()
	case l.char == '-':
		if l.peekChar() == '-' {
			// This is a single-line comment
			for l.char != '\n' && l.char != 0 {
				l.readChar()
			}
			return l.NextToken() // Skip the comment and get the next token
		} else {
			tok.Type = MINUS
			tok.Literal = "-"
			l.readChar()
		}

	case l.char == '/':
		tok.Type = DIVIDE
		tok.Literal = "/"
		l.readChar()
	case l.char == '~':
		tok.Type = NEG
		tok.Literal = "~"
		l.readChar()
	case l.char == '&':
		tok.Type = AND
		tok.Literal = "&"
		l.readChar()
	case l.char == '|':
		tok.Type = OR
		tok.Literal = "|"
		l.readChar()
	case l.char == '.':
		tok.Type = DOT
		tok.Literal = "."
		l.readChar()
	case l.char == '=':
		if l.peekChar() == '>' {
			tok.Type = DARROW
			tok.Literal = "=>"
			l.readChar()
			l.readChar()
		} else {
			tok.Type = EQ
			tok.Literal = "="
			l.readChar()
		}
	// Could be LT, LE, or ASSIGN
	case l.char == '<':
		if l.peekChar() == '-' {
			tok.Type = ASSIGN
			tok.Literal = "<-"
			l.readChar()
			l.readChar()
		} else if l.peekChar() == '=' {
			tok.Type = LE
			tok.Literal = "<="
			l.readChar()
			l.readChar()
		} else {
			tok.Type = LT
			tok.Literal = "<"
			l.readChar()
		}
	case l.char == '"':
		str, err := l.readString()
		if err != nil {
			tok.Type = ERROR
			tok.Literal = err.Error()
		} else {
			tok.Type = STR_CONST
			tok.Literal = str
		}
	case unicode.IsDigit(l.char):
		num, isValid := l.readNumber()
		if !isValid {
			tok.Type = ERROR
			tok.Literal = "Invalid number" // Include the invalid part in the error message
		}else{
		if _, err := strconv.Atoi(num); err != nil {
			tok.Type = ERROR
			tok.Literal = "Number out of range"
		} else {
			tok.Type = INT_CONST
			tok.Literal = num
		}
	}
	case isIdentifierStart(l.char):
		identifier := l.readIdentifier()
		tok.Literal = identifier
		// Boolean keywords are case sensitive
		if identifier == "true" || identifier == "false" {
			tok.Type = BOOL_CONST
			tok.Literal = identifier
		} else if identifier == "self" {
			tok.Type = SELF
		} else if identifier == "SELF_TYPE" {
			tok.Type = TYPEID
			tok.Literal = "SELF_TYPE"
		} else {
			switch strings.ToLower(identifier) {
			// Handle keywords
			case "class":
				tok.Type = CLASS
			case "if":
				tok.Type = IF
			case "fi":
				tok.Type = FI
			case "else":
				tok.Type = ELSE
			case "then":
				tok.Type = THEN
			case "case":
				tok.Type = CASE
			case "esac":
				tok.Type = ESAC
			case "while":
				tok.Type = WHILE
			case "loop":
				tok.Type = LOOP
			case "pool":
				tok.Type = POOL
			case "of":
				tok.Type = OF
			case "let":
				tok.Type = LET
			case "in":
				tok.Type = IN
			case "inherits":
				tok.Type = INHERITS
			case "isvoid":
				tok.Type = ISVOID
			case "new":
				tok.Type = NEW
			case "not":
				tok.Type = NOT
			// Handle boolean const
			default:
				if unicode.IsUpper(rune(identifier[0])) {
					// Types are all starting with an upper case.
					tok.Type = TYPEID
				} else {
					// If not a type then its an object.
					tok.Type = OBJECTID
				}
			}
		}
	default:
		tok.Type = ERROR
		tok.Literal = fmt.Sprintf("Unexpected character: %c", l.char)
		l.readChar()
	}
	return tok
}
