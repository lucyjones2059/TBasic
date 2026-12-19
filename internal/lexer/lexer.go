package lexer

import (
	"github.com/kiserp/tbasic/internal/token"
)

type Lexer struct {
	input   string
	pos     int
	readPos int
	ch      byte
	line    int
	col     int
}

func New(input string) *Lexer {
	l := &Lexer{input: input, line: 1, col: 0}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPos]
	}
	l.pos = l.readPos
	l.readPos++
	l.col++
}

func (l *Lexer) peekChar() byte {
	if l.readPos >= len(l.input) {
		return 0
	}
	return l.input[l.readPos]
}

func (l *Lexer) NextToken() token.Token {
	l.skipWhitespace()

	var tok token.Token
	tok.Line = l.line
	tok.Col = l.col

	switch l.ch {
	case 0:
		tok.Type = token.EOF
		tok.Literal = ""
		return tok
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok.Type = token.EQ
			tok.Literal = string(ch) + string(l.ch)
		} else {
			tok.Type = token.ASSIGN
			tok.Literal = "="
		}
	case '+':
		tok.Type = token.PLUS
		tok.Literal = "+"
	case '-':
		tok.Type = token.MINUS
		tok.Literal = "-"
	case '*':
		tok.Type = token.STAR
		tok.Literal = "*"
	case '/':
		if l.peekChar() == '/' {
			l.skipLineComment()
			return l.NextToken()
		} else if l.peekChar() == '*' {
			l.skipBlockComment()
			return l.NextToken()
		} else {
			tok.Type = token.SLASH
			tok.Literal = "/"
		}
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok.Type = token.NEQ
			tok.Literal = string(ch) + string(l.ch)
		} else {
			tok.Type = token.ILLEGAL
			tok.Literal = "!"
		}
	case '<':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok.Type = token.LE
			tok.Literal = string(ch) + string(l.ch)
		} else {
			tok.Type = token.LT
			tok.Literal = "<"
		}
	case '>':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok.Type = token.GE
			tok.Literal = string(ch) + string(l.ch)
		} else {
			tok.Type = token.GT
			tok.Literal = ">"
		}
	case '.':
		tok.Type = token.DOT
		tok.Literal = "."
	case ',':
		tok.Type = token.COMMA
		tok.Literal = ","
	case ':':
		tok.Type = token.COLON
		tok.Literal = ":"
	case '(':
		tok.Type = token.LPAREN
		tok.Literal = "("
	case ')':
		tok.Type = token.RPAREN
		tok.Literal = ")"
	case '{':
		tok.Type = token.LBRACE
		tok.Literal = "{"
	case '}':
		tok.Type = token.RBRACE
		tok.Literal = "}"
	case '$':
		tok = l.readMoney()
	case '"':
		tok = l.readString()
	default:
		if isDigit(l.ch) {
			tok = l.readNumber()
		} else if isLetter(l.ch) {
			tok = l.readIdentifier()
		} else {
			tok.Type = token.ILLEGAL
			tok.Literal = string(l.ch)
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		if l.ch == '\n' {
			l.line++
			l.col = 0
		}
		l.readChar()
	}
}

func (l *Lexer) skipLineComment() {
	for l.ch != '\n' && l.ch != 0 {
		l.readChar()
	}
}

func (l *Lexer) skipBlockComment() {
	l.readChar()
	l.readChar()
	for {
		if l.ch == 0 {
			return
		}
		if l.ch == '*' && l.peekChar() == '/' {
			l.readChar()
			l.readChar()
			return
		}
		if l.ch == '\n' {
			l.line++
			l.col = 0
		}
		l.readChar()
	}
}

func (l *Lexer) readIdentifier() token.Token {
	start := l.pos
	startCol := l.col
	for isLetterOrDigit(l.ch) {
		l.readChar()
	}
	lit := l.input[start:l.pos]
	tokType := token.LookupIdent(lit)
	return token.Token{Type: tokType, Literal: lit, Line: l.line, Col: startCol}
}

func (l *Lexer) readNumber() token.Token {
	start := l.pos
	for isDigit(l.ch) {
		l.readChar()
	}
	if l.ch == '.' {
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
		lit := l.input[start:l.pos]
		return token.Token{Type: token.FLOAT, Literal: lit, Line: l.line, Col: l.col - len(lit) + 1}
	}
	lit := l.input[start:l.pos]
	return token.Token{Type: token.INT, Literal: lit, Line: l.line, Col: l.col - len(lit) + 1}
}

func (l *Lexer) readMoney() token.Token {
	start := l.pos
	l.readChar()
	for isDigit(l.ch) {
		l.readChar()
	}
	if l.ch == '.' {
		l.readChar()
		if isDigit(l.ch) {
			l.readChar()
		}
		if isDigit(l.ch) {
			l.readChar()
		}
	}
	lit := l.input[start:l.pos]
	return token.Token{Type: token.MONEY, Literal: lit, Line: l.line, Col: l.col - len(lit) + 1}
}

func (l *Lexer) readString() token.Token {
	start := l.pos + 1
	for {
		l.readChar()
		if l.ch == '"' || l.ch == 0 {
			break
		}
	}
	lit := l.input[start:l.pos]
	return token.Token{Type: token.STRING, Literal: lit, Line: l.line, Col: l.col - len(lit) - 1}
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func isLetterOrDigit(ch byte) bool {
	return isLetter(ch) || isDigit(ch)
}