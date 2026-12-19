package lexer

import (
	"testing"

	"github.com/kiserp/tbasic/internal/token"
)

func TestLexerBasics(t *testing.T) {
	input := `TABLE Customer
    Name TEXT
    Email TEXT
    Balance MONEY
END
c = Customer.CREATE({Name: "Alice", Balance: $1000.00})
c.SAVE()
LIST Customer
`

	l := New(input)
	toks := []token.Token{}
	for {
		tok := l.NextToken()
		if tok.Type == token.EOF {
			break
		}
		toks = append(toks, tok)
	}

	expected := []struct {
		typ token.TokenType
		lit string
	}{
		{token.TABLE, "TABLE"},
		{token.IDENT, "Customer"},
		{token.IDENT, "Name"},
		{token.TEXT, "TEXT"},
		{token.IDENT, "Email"},
		{token.TEXT, "TEXT"},
		{token.IDENT, "Balance"},
		{token.MONEY_TYPE, "MONEY"},
		{token.END, "END"},
		{token.IDENT, "c"},
		{token.ASSIGN, "="},
		{token.IDENT, "Customer"},
		{token.DOT, "."},
		{token.IDENT, "CREATE"},
		{token.LPAREN, "("},
		{token.LBRACE, "{"},
		{token.IDENT, "Name"},
		{token.COLON, ":"},
		{token.STRING, "Alice"},
		{token.COMMA, ","},
		{token.IDENT, "Balance"},
		{token.COLON, ":"},
		{token.MONEY, "$1000.00"},
		{token.RBRACE, "}"},
		{token.RPAREN, ")"},
		{token.IDENT, "c"},
		{token.DOT, "."},
		{token.IDENT, "SAVE"},
		{token.LPAREN, "("},
		{token.RPAREN, ")"},
		{token.LIST, "LIST"},
		{token.IDENT, "Customer"},
	}

	if len(toks) != len(expected) {
		t.Fatalf("expected %d tokens, got %d: %v", len(expected), len(toks), toks)
	}
	for i, e := range expected {
		if toks[i].Type != e.typ {
			t.Errorf("token %d: expected type %v, got %v (%s)", i, e.typ, toks[i].Type, toks[i].Literal)
		}
		if toks[i].Literal != e.lit {
			t.Errorf("token %d: expected lit %q, got %q", i, e.lit, toks[i].Literal)
		}
	}
}