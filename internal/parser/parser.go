package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kiserp/tbasic/internal/ast"
	"github.com/kiserp/tbasic/internal/lexer"
	"github.com/kiserp/tbasic/internal/token"
)

type Parser struct {
	lex    *lexer.Lexer
	curTok token.Token
	peekTok token.Token
	errors []string
}

func New(input string) *Parser {
	l := lexer.New(input)
	p := &Parser{lex: l}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) Errors() []string { return p.errors }

func (p *Parser) nextToken() {
	p.curTok = p.peekTok
	p.peekTok = p.lex.NextToken()
}

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curTok.Type == t
}

func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekTok.Type == t
}

func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) peekError(t token.TokenType) {
	msg := fmt.Sprintf("line %d, col %d: expected next token %s, got %s",
		p.peekTok.Line, p.peekTok.Col, tokenTypeName(t), p.peekTok.Literal)
	p.errors = append(p.errors, msg)
}

func (p *Parser) ParseProgram() *ast.Program {
	prog := &ast.Program{Statements: []ast.Statement{}}
	for p.curTok.Type != token.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			prog.Statements = append(prog.Statements, stmt)
		}
	}
	return prog
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.curTok.Type {
	case token.TABLE:
		return p.parseTableDecl()
	case token.IF:
		return p.parseIfStmt()
	case token.RETURN:
		return p.parseReturnStmt()
	case token.LIST:
		return p.parseListStmt()
	default:
		return p.parseAssignOrExpr()
	}
}

func (p *Parser) parseTableDecl() ast.Statement {
	stmt := &ast.TableDecl{Token: p.curTok, Name: p.peekTok.Literal}
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	p.nextToken()
	stmt.Fields = []*ast.FieldDecl{}
	for p.curTok.Type != token.END && p.curTok.Type != token.EOF {
		if p.curTok.Type == token.IDENT {
			field := &ast.FieldDecl{Token: p.curTok, Name: p.curTok.Literal}
			if !p.expectPeek(token.TEXT) && !p.expectPeek(token.INTEGER) &&
				!p.expectPeek(token.NUMBER) && !p.expectPeek(token.MONEY_TYPE) &&
				!p.expectPeek(token.BOOLEAN) {
				msg := fmt.Sprintf("line %d, col %d: expected type (TEXT, INTEGER, NUMBER, MONEY, BOOLEAN), got %s",
					p.peekTok.Line, p.peekTok.Col, p.peekTok.Literal)
				p.errors = append(p.errors, msg)
				p.nextToken()
				continue
			}
			field.Type = p.curTok.Type
			stmt.Fields = append(stmt.Fields, field)
			p.nextToken()
		} else {
			msg := fmt.Sprintf("line %d, col %d: unexpected token %s in table body",
				p.curTok.Line, p.curTok.Col, p.curTok.Literal)
			p.errors = append(p.errors, msg)
			p.nextToken()
		}
	}
	if p.curTok.Type != token.END {
		msg := fmt.Sprintf("line %d, col %d: expected END for TABLE, got %s",
			p.curTok.Line, p.curTok.Col, p.curTok.Literal)
		p.errors = append(p.errors, msg)
	}
	p.nextToken()
	return stmt
}

func (p *Parser) parseIfStmt() ast.Statement {
	stmt := &ast.IfStmt{Token: p.curTok}
	p.nextToken()
	stmt.Cond = p.parseExpr()
	if stmt.Cond == nil {
		return nil
	}
	body := &ast.Program{Statements: []ast.Statement{}}
	for !p.curTokenIs(token.END) && !p.curTokenIs(token.ELSE) && !p.curTokenIs(token.EOF) {
		s := p.parseStatement()
		if s != nil {
			body.Statements = append(body.Statements, s)
		}
	}
	stmt.Body = body
	if p.curTokenIs(token.ELSE) {
		p.nextToken()
		elseBody := &ast.Program{Statements: []ast.Statement{}}
		for !p.curTokenIs(token.END) && !p.curTokenIs(token.EOF) {
			s := p.parseStatement()
			if s != nil {
				elseBody.Statements = append(elseBody.Statements, s)
			}
		}
		stmt.ElseBody = elseBody
	}
	if p.curTokenIs(token.END) {
		p.nextToken()
	}
	return stmt
}

func (p *Parser) parseReturnStmt() ast.Statement {
	stmt := &ast.ReturnStmt{Token: p.curTok}
	p.nextToken()
	stmt.Value = p.parseExpr()
	return stmt
}

func (p *Parser) parseListStmt() ast.Statement {
	stmt := &ast.ListStmt{Token: p.curTok}
	p.nextToken()
	stmt.Value = p.parseExpr()
	return stmt
}

func (p *Parser) parseAssignOrExpr() ast.Statement {
	startTok := p.curTok
	left := p.parseExpr()
	if left == nil {
		return nil
	}
	if p.curTokenIs(token.ASSIGN) {
		stmt := &ast.AssignStmt{Token: p.curTok, Left: left}
		p.nextToken()
		stmt.Right = p.parseExpr()
		return stmt
	}
	return &ast.ExpressionStmt{Token: startTok, Expr: left}
}

func (p *Parser) parseExpr() ast.Expression {
	return p.parseComparison()
}

func (p *Parser) parseComparison() ast.Expression {
	left := p.parseAddition()
	if left == nil {
		return nil
	}
	for p.curTokenIs(token.EQ) || p.curTokenIs(token.NEQ) ||
		p.curTokenIs(token.LT) || p.curTokenIs(token.GT) ||
		p.curTokenIs(token.LE) || p.curTokenIs(token.GE) {
		op := p.curTok.Literal
		p.nextToken()
		right := p.parseAddition()
		if right == nil {
			return nil
		}
		left = &ast.BinaryExpr{Token: p.curTok, Left: left, Op: op, Right: right}
	}
	return left
}

func (p *Parser) parseAddition() ast.Expression {
	left := p.parseTerm()
	if left == nil {
		return nil
	}
	for p.curTokenIs(token.PLUS) || p.curTokenIs(token.MINUS) {
		op := p.curTok.Literal
		p.nextToken()
		right := p.parseTerm()
		if right == nil {
			return nil
		}
		left = &ast.BinaryExpr{Token: p.curTok, Left: left, Op: op, Right: right}
	}
	return left
}

func (p *Parser) parseTerm() ast.Expression {
	left := p.parseUnary()
	if left == nil {
		return nil
	}
	for p.curTokenIs(token.STAR) || p.curTokenIs(token.SLASH) {
		op := p.curTok.Literal
		p.nextToken()
		right := p.parseUnary()
		if right == nil {
			return nil
		}
		left = &ast.BinaryExpr{Token: p.curTok, Left: left, Op: op, Right: right}
	}
	return left
}

func (p *Parser) parseUnary() ast.Expression {
	if p.curTokenIs(token.MINUS) {
		op := p.curTok.Literal
		p.nextToken()
		right := p.parsePrimary()
		if right == nil {
			return nil
		}
		return &ast.UnaryExpr{Token: p.curTok, Op: op, Right: right}
	}
	return p.parsePrimary()
}

func (p *Parser) parsePrimary() ast.Expression {
	switch p.curTok.Type {
	case token.IDENT:
		return p.parseIdentOrCall()
	case token.STRING, token.INT, token.FLOAT, token.MONEY, token.TRUE, token.FALSE:
		return p.parseLiteral()
	case token.LBRACE:
		return p.parseRecordLiteral()
	case token.LPAREN:
		return p.parseGroupedExpr()
	default:
		msg := fmt.Sprintf("line %d, col %d: unexpected token %s", p.curTok.Line, p.curTok.Col, p.curTok.Literal)
		p.errors = append(p.errors, msg)
		return nil
	}
}

func (p *Parser) parseIdentOrCall() ast.Expression {
	var expr ast.Expression = &ast.IdentExpr{Token: p.curTok, Name: p.curTok.Literal}
	p.nextToken()
	for p.curTokenIs(token.DOT) {
		p.nextToken()
		if p.curTok.Type != token.IDENT {
			msg := fmt.Sprintf("line %d, col %d: expected identifier after '.'", p.curTok.Line, p.curTok.Col)
			p.errors = append(p.errors, msg)
			return expr
		}
		expr = &ast.DotExpr{Token: p.curTok, Left: expr, Name: p.curTok.Literal}
		p.nextToken()
	}
	if p.curTokenIs(token.LPAREN) {
		return p.parseCallArgs(expr)
	}
	return expr
}

func (p *Parser) parseCallArgs(fn ast.Expression) ast.Expression {
	call := &ast.CallExpr{Token: p.curTok, Func: fn}
	p.nextToken()
	if p.curTokenIs(token.RPAREN) {
		p.nextToken()
		return call
	}
	call.Args = append(call.Args, p.parseExpr())
	for p.curTokenIs(token.COMMA) {
		p.nextToken()
		call.Args = append(call.Args, p.parseExpr())
	}
	if p.curTokenIs(token.RPAREN) {
		p.nextToken()
	} else {
		msg := fmt.Sprintf("line %d, col %d: expected ')'", p.curTok.Line, p.curTok.Col)
		p.errors = append(p.errors, msg)
	}
	return call
}

func (p *Parser) parseLiteral() ast.Expression {
	lit := &ast.LiteralExpr{Token: p.curTok}
	switch p.curTok.Type {
	case token.STRING:
		lit.Value = p.curTok.Literal
	case token.INT:
		v, err := strconv.ParseInt(p.curTok.Literal, 10, 64)
		if err == nil {
			lit.Value = v
		}
	case token.FLOAT:
		v, err := strconv.ParseFloat(p.curTok.Literal, 64)
		if err == nil {
			lit.Value = v
		}
	case token.MONEY:
		v, err := parseMoney(p.curTok.Literal)
		if err == nil {
			lit.Value = v
		}
	case token.TRUE:
		lit.Value = true
	case token.FALSE:
		lit.Value = false
	}
	p.nextToken()
	return lit
}

func (p *Parser) parseRecordLiteral() ast.Expression {
	rl := &ast.RecordLiteral{Token: p.curTok, Fields: map[string]ast.Expression{}, Order: []string{}}
	p.nextToken()
	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		if p.curTok.Type != token.IDENT {
			msg := fmt.Sprintf("line %d, col %d: expected field name in record literal", p.curTok.Line, p.curTok.Col)
			p.errors = append(p.errors, msg)
			p.nextToken()
			continue
		}
		fieldName := p.curTok.Literal
		if !p.expectPeek(token.COLON) {
			return nil
		}
		p.nextToken()
		val := p.parseExpr()
		if val == nil {
			return nil
		}
		rl.Fields[fieldName] = val
		rl.Order = append(rl.Order, fieldName)
		if p.curTokenIs(token.COMMA) {
			p.nextToken()
		}
	}
	if p.curTokenIs(token.RBRACE) {
		p.nextToken()
	} else {
		msg := fmt.Sprintf("line %d, col %d: expected '}'", p.curTok.Line, p.curTok.Col)
		p.errors = append(p.errors, msg)
	}
	return rl
}

func (p *Parser) parseGroupedExpr() ast.Expression {
	p.nextToken()
	expr := p.parseExpr()
	if expr == nil {
		return nil
	}
	if p.curTokenIs(token.RPAREN) {
		p.nextToken()
		return expr
	}
	msg := fmt.Sprintf("line %d, col %d: expected ')'", p.curTok.Line, p.curTok.Col)
	p.errors = append(p.errors, msg)
	return expr
}

func parseMoney(s string) (int64, error) {
	s = strings.TrimPrefix(s, "$")
	if strings.Contains(s, ".") {
		var whole, frac int64
		n, err := fmt.Sscanf(s, "%d.%d", &whole, &frac)
		if err != nil || n < 1 {
			return 0, fmt.Errorf("invalid money: %s", s)
		}
		if whole < 0 {
			return whole*100 - frac, nil
		}
		return whole*100 + frac, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	return v * 100, nil
}

func tokenTypeName(t token.TokenType) string {
	switch t {
	case token.ILLEGAL:
		return "ILLEGAL"
	case token.EOF:
		return "EOF"
	case token.IDENT:
		return "IDENTIFIER"
	case token.STRING:
		return "STRING"
	case token.INT:
		return "INT"
	case token.FLOAT:
		return "FLOAT"
	case token.MONEY:
		return "MONEY"
	case token.TABLE:
		return "TABLE"
	case token.END:
		return "END"
	case token.IF:
		return "IF"
	case token.ELSE:
		return "ELSE"
	case token.RETURN:
		return "RETURN"
	case token.LIST:
		return "LIST"
	case token.TRUE:
		return "TRUE"
	case token.FALSE:
		return "FALSE"
	case token.TEXT:
		return "TEXT"
	case token.INTEGER:
		return "INTEGER"
	case token.NUMBER:
		return "NUMBER"
	case token.MONEY_TYPE:
		return "MONEY"
	case token.BOOLEAN:
		return "BOOLEAN"
	case token.ASSIGN:
		return "="
	case token.PLUS:
		return "+"
	case token.MINUS:
		return "-"
	case token.STAR:
		return "*"
	case token.SLASH:
		return "/"
	case token.EQ:
		return "=="
	case token.NEQ:
		return "!="
	case token.LT:
		return "<"
	case token.GT:
		return ">"
	case token.LE:
		return "<="
	case token.GE:
		return ">="
	case token.DOT:
		return "."
	case token.COMMA:
		return ","
	case token.COLON:
		return ":"
	case token.LPAREN:
		return "("
	case token.RPAREN:
		return ")"
	case token.LBRACE:
		return "{"
	case token.RBRACE:
		return "}"
	}
	return "UNKNOWN"
}