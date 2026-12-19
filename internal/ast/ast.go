package ast

import "github.com/kiserp/tbasic/internal/token"

type Node interface {
	TokenLiteral() string
	String() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

func (p *Program) String() string {
	var s string
	for _, stmt := range p.Statements {
		s += stmt.String() + "\n"
	}
	return s
}

type TableDecl struct {
	Token  token.Token
	Name   string
	Fields []*FieldDecl
}

func (t *TableDecl) statementNode() {}
func (t *TableDecl) TokenLiteral() string { return t.Token.Literal }
func (t *TableDecl) String() string {
	s := "TABLE " + t.Name + "\n"
	for _, f := range t.Fields {
		s += "    " + f.String() + "\n"
	}
	s += "END"
	return s
}

type FieldDecl struct {
	Token token.Token
	Name  string
	Type  token.TokenType
}

func (f *FieldDecl) String() string {
	return f.Name + " " + tokenTypeName(f.Type)
}

type AssignStmt struct {
	Token token.Token
	Left  Expression
	Right Expression
}

func (a *AssignStmt) statementNode() {}
func (a *AssignStmt) TokenLiteral() string { return a.Token.Literal }
func (a *AssignStmt) String() string {
	return a.Left.String() + " = " + a.Right.String()
}

type IfStmt struct {
	Token    token.Token
	Cond     Expression
	Body     *Program
	ElseBody *Program
}

func (i *IfStmt) statementNode() {}
func (i *IfStmt) TokenLiteral() string { return i.Token.Literal }
func (i *IfStmt) String() string {
	s := "IF " + i.Cond.String() + " " + i.Body.String() + " END"
	if i.ElseBody != nil {
		s += " ELSE " + i.ElseBody.String() + " END"
	}
	return s
}

type ReturnStmt struct {
	Token token.Token
	Value Expression
}

func (r *ReturnStmt) statementNode() {}
func (r *ReturnStmt) TokenLiteral() string { return r.Token.Literal }
func (r *ReturnStmt) String() string {
	return "RETURN " + r.Value.String()
}

type ListStmt struct {
	Token token.Token
	Value Expression
}

func (l *ListStmt) statementNode() {}
func (l *ListStmt) TokenLiteral() string { return l.Token.Literal }
func (l *ListStmt) String() string {
	return "LIST " + l.Value.String()
}

type ExpressionStmt struct {
	Token token.Token
	Expr  Expression
}

func (e *ExpressionStmt) statementNode() {}
func (e *ExpressionStmt) TokenLiteral() string { return e.Token.Literal }
func (e *ExpressionStmt) String() string {
	return e.Expr.String()
}

type BinaryExpr struct {
	Token token.Token
	Left  Expression
	Op    string
	Right Expression
}

func (b *BinaryExpr) expressionNode() {}
func (b *BinaryExpr) TokenLiteral() string { return b.Token.Literal }
func (b *BinaryExpr) String() string {
	return "(" + b.Left.String() + " " + b.Op + " " + b.Right.String() + ")"
}

type UnaryExpr struct {
	Token token.Token
	Op    string
	Right Expression
}

func (u *UnaryExpr) expressionNode() {}
func (u *UnaryExpr) TokenLiteral() string { return u.Token.Literal }
func (u *UnaryExpr) String() string {
	return "(" + u.Op + u.Right.String() + ")"
}

type IdentExpr struct {
	Token token.Token
	Name  string
}

func (i *IdentExpr) expressionNode() {}
func (i *IdentExpr) TokenLiteral() string { return i.Token.Literal }
func (i *IdentExpr) String() string { return i.Name }

type DotExpr struct {
	Token token.Token
	Left  Expression
	Name  string
}

func (d *DotExpr) expressionNode() {}
func (d *DotExpr) TokenLiteral() string { return d.Token.Literal }
func (d *DotExpr) String() string {
	return d.Left.String() + "." + d.Name
}

type CallExpr struct {
	Token token.Token
	Func  Expression
	Args  []Expression
}

func (c *CallExpr) expressionNode() {}
func (c *CallExpr) TokenLiteral() string { return c.Token.Literal }
func (c *CallExpr) String() string {
	s := c.Func.String() + "("
	for i, a := range c.Args {
		if i > 0 {
			s += ", "
		}
		s += a.String()
	}
	s += ")"
	return s
}

type LiteralExpr struct {
	Token token.Token
	Value interface{}
}

func (l *LiteralExpr) expressionNode() {}
func (l *LiteralExpr) TokenLiteral() string { return l.Token.Literal }
func (l *LiteralExpr) String() string {
	return l.Token.Literal
}

type RecordLiteral struct {
	Token  token.Token
	Fields map[string]Expression
	Order  []string
}

func (r *RecordLiteral) expressionNode() {}
func (r *RecordLiteral) TokenLiteral() string { return r.Token.Literal }
func (r *RecordLiteral) String() string {
	s := "{"
	for i, k := range r.Order {
		if i > 0 {
			s += ", "
		}
		s += k + ": " + r.Fields[k].String()
	}
	s += "}"
	return s
}

func tokenTypeName(t token.TokenType) string {
	switch t {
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
	}
	return "UNKNOWN"
}

type FieldType struct {
	Name string
	Type token.TokenType
}