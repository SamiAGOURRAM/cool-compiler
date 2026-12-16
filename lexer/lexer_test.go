package lexer

import (
	"strings"
	"testing"
)

func kinds(src string) []Kind {
	var ks []Kind
	for _, t := range All(src) {
		ks = append(ks, t.Kind)
	}
	return ks
}

func TestKeywordsAndIdentifiers(t *testing.T) {
	toks := All("CLASS Class class iNhErItS tRuE True false fALSE self SELF_TYPE x_1")
	want := []Kind{Class, Class, Class, Inherits, BoolConst, TypeID, BoolConst, BoolConst, ObjectID, TypeID, ObjectID, EOF}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Fatalf("token %d = %v, want %v", i, toks[i].Kind, k)
		}
	}
	if !toks[4].Bool || toks[6].Bool || toks[7].Bool {
		t.Fatal("wrong boolean values")
	}
}

func TestSymbols(t *testing.T) {
	got := kinds("<- <= < => = ~ @ . [ ] ( ) { } ; : , + - * /")
	want := []Kind{Assign, LessEq, Less, Arrow, Equal, Tilde, At, Dot, LBracket, RBracket,
		LParen, RParen, LBrace, RBrace, Semi, Colon, Comma, Plus, Minus, Star, Slash, EOF}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestCommentsAndLines(t *testing.T) {
	toks := All("a -- comment\n(* outer (* nested *) still \n comment *) b\n")
	if len(toks) != 3 || toks[0].Text != "a" || toks[1].Text != "b" || toks[1].Line != 3 {
		t.Fatalf("got %+v", toks)
	}
}

func TestStrings(t *testing.T) {
	toks := All(`"a\tb\nc\"d\\e\qf" "line\` + "\n" + `next"`)
	if toks[0].Text != "a\tb\nc\"d\\eqf" {
		t.Fatalf("escapes: %q", toks[0].Text)
	}
	if toks[1].Text != "line\nnext" || toks[2].Line != 2 {
		t.Fatalf("escaped newline: %+v", toks[1:])
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		`"abc` + "\n":                         "unterminated string constant",
		`"abc`:                                "EOF in string constant",
		"(* never closed":                     "EOF in comment",
		"*)":                                  "unmatched *)",
		"#":                                   "invalid character",
		"99999999999":                         "integer constant too large",
		`"` + strings.Repeat("x", 1025) + `"`: "string constant too long",
		"\"a\x00b\"":                          "null character",
	}
	for src, want := range cases {
		tok := All(src)[0]
		if tok.Kind != Error || !strings.Contains(tok.Text, want) {
			t.Errorf("%q: got %v %q, want error %q", src, tok.Kind, tok.Text, want)
		}
	}
	// After an unterminated string, lexing goes on at the next line.
	toks := All("\"abc\nx")
	if toks[1].Kind != ObjectID || toks[1].Line != 2 {
		t.Errorf("no recovery after unterminated string: %+v", toks)
	}
}
