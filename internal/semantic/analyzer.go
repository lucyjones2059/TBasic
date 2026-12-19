package semantic

import (
	"fmt"

	"github.com/kiserp/tbasic/internal/ast"
	"github.com/kiserp/tbasic/internal/object"
	"github.com/kiserp/tbasic/internal/persist"
)

type Analyzer struct {
	errors []string
	tables map[string]*TableInfo
}

type TableInfo struct {
	Name   string
	Fields []object.FieldInfo
}

func New() *Analyzer {
	return &Analyzer{tables: map[string]*TableInfo{}}
}

func (a *Analyzer) Errors() []string { return a.errors }

func (a *Analyzer) Analyze(prog *ast.Program) {
	a.collectTables(prog)
	a.checkTypes(prog)
}

func (a *Analyzer) TableInfos() map[string]*TableInfo {
	return a.tables
}

func (a *Analyzer) collectTables(prog *ast.Program) {
	for _, stmt := range prog.Statements {
		if td, ok := stmt.(*ast.TableDecl); ok {
			if _, exists := a.tables[td.Name]; exists {
				a.errors = append(a.errors, fmt.Sprintf("line %d: duplicate table %s", td.Token.Line, td.Name))
				continue
			}
			info := &TableInfo{Name: td.Name}
			for _, f := range td.Fields {
				info.Fields = append(info.Fields, object.FieldInfo{
					Name: f.Name,
					Type: persist.TokenTypeToObjectType(f.Type),
				})
			}
			a.tables[td.Name] = info
		}
	}
}

func (a *Analyzer) checkTypes(prog *ast.Program) {
	for _, stmt := range prog.Statements {
		a.checkStmt(stmt)
	}
}

func (a *Analyzer) checkStmt(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.TableDecl:
	case *ast.ExpressionStmt:
		a.checkExpr(s.Expr)
	case *ast.AssignStmt:
		a.checkExpr(s.Left)
		a.checkExpr(s.Right)
	case *ast.IfStmt:
		a.checkExpr(s.Cond)
		if s.Body != nil {
			a.checkTypes(s.Body)
		}
		if s.ElseBody != nil {
			a.checkTypes(s.ElseBody)
		}
	case *ast.ReturnStmt:
		a.checkExpr(s.Value)
	case *ast.ListStmt:
		a.checkExpr(s.Value)
	}
}

func (a *Analyzer) checkExpr(expr ast.Expression) {
	switch e := expr.(type) {
	case *ast.BinaryExpr:
		a.checkExpr(e.Left)
		a.checkExpr(e.Right)
	case *ast.UnaryExpr:
		a.checkExpr(e.Right)
	case *ast.IdentExpr:
	case *ast.DotExpr:
		a.checkExpr(e.Left)
	case *ast.CallExpr:
		a.checkExpr(e.Func)
		for _, arg := range e.Args {
			a.checkExpr(arg)
		}
		a.checkCall(e)
	case *ast.LiteralExpr:
	case *ast.RecordLiteral:
		for _, val := range e.Fields {
			a.checkExpr(val)
		}
	}
}

func (a *Analyzer) checkCall(call *ast.CallExpr) {
	// Check table methods
	if dot, ok := call.Func.(*ast.DotExpr); ok {
		if ident, ok := dot.Left.(*ast.IdentExpr); ok {
			if _, exists := a.tables[ident.Name]; exists {
				// It's a table method call like Customer.GET(1)
				return
			}
		}
	}
}