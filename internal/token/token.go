package token

type TokenType int

const (
	ILLEGAL TokenType = iota
	EOF

	IDENT

	STRING
	INT
	FLOAT
	MONEY

	TABLE
	END
	IF
	ELSE
	RETURN
	LIST
	TRUE
	FALSE

	TEXT
	INTEGER
	NUMBER
	MONEY_TYPE
	BOOLEAN

	ASSIGN
	PLUS
	MINUS
	STAR
	SLASH

	EQ
	NEQ
	LT
	GT
	LE
	GE

	DOT
	COMMA
	COLON
	LPAREN
	RPAREN
	LBRACE
	RBRACE
)

var keywords = map[string]TokenType{
	"TABLE":   TABLE,
	"END":     END,
	"IF":      IF,
	"ELSE":    ELSE,
	"RETURN":  RETURN,
	"LIST":    LIST,
	"true":    TRUE,
	"false":   FALSE,
	"TEXT":    TEXT,
	"INTEGER": INTEGER,
	"NUMBER":  NUMBER,
	"MONEY":   MONEY_TYPE,
	"BOOLEAN": BOOLEAN,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Col     int
}

func (t Token) String() string {
	return t.Literal
}