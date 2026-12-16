// Package lexer splits Cool source text into tokens, following section 10
// of the Cool manual.
package lexer

import (
	"fmt"
	"strconv"
	"strings"
)

type Kind int

const (
	EOF Kind = iota
	Error
	TypeID
	ObjectID
	IntConst
	StrConst
	BoolConst

	// Keywords.
	Class
	Else
	Fi
	If
	In
	Inherits
	IsVoid
	Let
	Loop
	Pool
	Then
	While
	Case
	Esac
	New
	Of
	Not

	// Symbols.
	LBrace   // {
	RBrace   // }
	LParen   // (
	RParen   // )
	LBracket // [  (array extension)
	RBracket // ]
	Semi     // ;
	Colon    // :
	Comma    // ,
	Dot      // .
	At       // @
	Tilde    // ~
	Star     // *
	Slash    // /
	Plus     // +
	Minus    // -
	Less     // <
	LessEq   // <=
	Equal    // =
	Assign   // <-
	Arrow    // =>
)

var keywords = map[string]Kind{
	"class": Class, "else": Else, "fi": Fi, "if": If, "in": In,
	"inherits": Inherits, "isvoid": IsVoid, "let": Let, "loop": Loop,
	"pool": Pool, "then": Then, "while": While, "case": Case, "esac": Esac,
	"new": New, "of": Of, "not": Not,
}

var names = map[Kind]string{
	EOF: "end of file", Error: "error", TypeID: "type name", ObjectID: "name",
	IntConst: "integer", StrConst: "string", BoolConst: "boolean",
	LBrace: "'{'", RBrace: "'}'", LParen: "'('", RParen: "')'",
	LBracket: "'['", RBracket: "']'", Semi: "';'", Colon: "':'", Comma: "','",
	Dot: "'.'", At: "'@'", Tilde: "'~'", Star: "'*'", Slash: "'/'",
	Plus: "'+'", Minus: "'-'", Less: "'<'", LessEq: "'<='", Equal: "'='",
	Assign: "'<-'", Arrow: "'=>'",
}

func (k Kind) String() string {
	if s, ok := names[k]; ok {
		return s
	}
	for word, kw := range keywords {
		if kw == k {
			return "'" + word + "'"
		}
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

type Token struct {
	Kind Kind
	Text string // identifier name, string value, or error message
	Int  int32
	Bool bool
	Line int
}

const maxStringLen = 1024

// Lexer reads tokens from one source text.
type Lexer struct {
	src  string
	pos  int
	line int
}

func NewLexer(src string) *Lexer { return &Lexer{src: src, line: 1} }

// All returns every token up to and including EOF.
func All(src string) []Token {
	l := NewLexer(src)
	var toks []Token
	for {
		t := l.Next()
		toks = append(toks, t)
		if t.Kind == EOF {
			return toks
		}
	}
}

func (l *Lexer) peek(off int) byte {
	if l.pos+off < len(l.src) {
		return l.src[l.pos+off]
	}
	return 0
}

func (l *Lexer) errorf(format string, args ...any) Token {
	return Token{Kind: Error, Text: fmt.Sprintf(format, args...), Line: l.line}
}

// Next returns the next token. After an Error token, lexing goes on.
func (l *Lexer) Next() Token {
	if t, ok := l.skipSpaceAndComments(); !ok {
		return t
	}
	if l.pos >= len(l.src) {
		return Token{Kind: EOF, Line: l.line}
	}
	c := l.src[l.pos]
	line := l.line
	tok := func(k Kind, n int) Token {
		l.pos += n
		return Token{Kind: k, Line: line}
	}
	switch {
	case isDigit(c):
		start := l.pos
		for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
			l.pos++
		}
		n, err := strconv.ParseInt(l.src[start:l.pos], 10, 32)
		if err != nil {
			return l.errorf("integer constant too large: %s", l.src[start:l.pos])
		}
		return Token{Kind: IntConst, Int: int32(n), Line: line}
	case isLetter(c):
		start := l.pos
		for l.pos < len(l.src) && (isLetter(l.src[l.pos]) || isDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
			l.pos++
		}
		word := l.src[start:l.pos]
		lower := strings.ToLower(word)
		if k, ok := keywords[lower]; ok {
			return Token{Kind: k, Line: line}
		}
		// true and false must start with a lower-case letter.
		if (lower == "true" || lower == "false") && c >= 'a' && c <= 'z' {
			return Token{Kind: BoolConst, Bool: lower == "true", Line: line}
		}
		if c >= 'A' && c <= 'Z' {
			return Token{Kind: TypeID, Text: word, Line: line}
		}
		return Token{Kind: ObjectID, Text: word, Line: line}
	case c == '"':
		return l.readString()
	}
	two := l.src[l.pos:min(l.pos+2, len(l.src))]
	switch two {
	case "<=":
		return tok(LessEq, 2)
	case "<-":
		return tok(Assign, 2)
	case "=>":
		return tok(Arrow, 2)
	case "*)":
		l.pos += 2
		return l.errorf("unmatched *)")
	}
	switch c {
	case '{':
		return tok(LBrace, 1)
	case '}':
		return tok(RBrace, 1)
	case '(':
		return tok(LParen, 1)
	case ')':
		return tok(RParen, 1)
	case '[':
		return tok(LBracket, 1)
	case ']':
		return tok(RBracket, 1)
	case ';':
		return tok(Semi, 1)
	case ':':
		return tok(Colon, 1)
	case ',':
		return tok(Comma, 1)
	case '.':
		return tok(Dot, 1)
	case '@':
		return tok(At, 1)
	case '~':
		return tok(Tilde, 1)
	case '*':
		return tok(Star, 1)
	case '/':
		return tok(Slash, 1)
	case '+':
		return tok(Plus, 1)
	case '-':
		return tok(Minus, 1)
	case '<':
		return tok(Less, 1)
	case '=':
		return tok(Equal, 1)
	}
	l.pos++
	if c >= 0x20 && c < 0x7f {
		return l.errorf("invalid character %q", c)
	}
	return l.errorf("invalid character \\x%02x", c)
}

// skipSpaceAndComments returns ok=false with an Error token for an
// unterminated block comment.
func (l *Lexer) skipSpaceAndComments() (Token, bool) {
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		switch {
		case c == '\n':
			l.line++
			l.pos++
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			l.pos++
		case c == '-' && l.peek(1) == '-':
			for l.pos < len(l.src) && l.src[l.pos] != '\n' {
				l.pos++
			}
		case c == '(' && l.peek(1) == '*':
			l.pos += 2
			depth := 1
			for depth > 0 {
				if l.pos >= len(l.src) {
					return l.errorf("EOF in comment"), false
				}
				switch {
				case l.src[l.pos] == '(' && l.peek(1) == '*':
					depth++
					l.pos += 2
				case l.src[l.pos] == '*' && l.peek(1) == ')':
					depth--
					l.pos += 2
				default:
					if l.src[l.pos] == '\n' {
						l.line++
					}
					l.pos++
				}
			}
		default:
			return Token{}, true
		}
	}
	return Token{}, true
}

func (l *Lexer) readString() Token {
	line := l.line
	l.pos++ // opening quote
	var b strings.Builder
	var bad string // first error; the rest of the string is still consumed
	for {
		if l.pos >= len(l.src) {
			return l.errorf("EOF in string constant")
		}
		c := l.src[l.pos]
		switch c {
		case '"':
			l.pos++
			if bad != "" {
				return Token{Kind: Error, Text: bad, Line: line}
			}
			if b.Len() > maxStringLen {
				return Token{Kind: Error, Text: "string constant too long", Line: line}
			}
			return Token{Kind: StrConst, Text: b.String(), Line: line}
		case '\n':
			// The string ends here; lexing goes on at the next line.
			l.pos++
			l.line++
			return Token{Kind: Error, Text: "unterminated string constant", Line: line}
		case 0:
			bad = "string contains null character"
			l.pos++
		case '\\':
			l.pos++
			if l.pos >= len(l.src) {
				return l.errorf("EOF in string constant")
			}
			e := l.src[l.pos]
			l.pos++
			switch e {
			case 'b':
				b.WriteByte('\b')
			case 't':
				b.WriteByte('\t')
			case 'n':
				b.WriteByte('\n')
			case 'f':
				b.WriteByte('\f')
			case 0:
				bad = "string contains escaped null character"
			case '\n':
				l.line++
				b.WriteByte('\n')
			default:
				b.WriteByte(e)
			}
		default:
			b.WriteByte(c)
			l.pos++
		}
	}
}

func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
