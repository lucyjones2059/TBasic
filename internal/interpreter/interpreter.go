package interpreter

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/kiserp/tbasic/internal/ast"
	"github.com/kiserp/tbasic/internal/object"
	"github.com/kiserp/tbasic/internal/persist"
	"github.com/kiserp/tbasic/internal/semantic"
)

type Interpreter struct {
	store  *persist.Store
	env    *Environment
	tables map[string]*semantic.TableInfo
	out    *strings.Builder
}

type Environment struct {
	store  map[string]object.Object
	parent *Environment
}

func NewEnvironment() *Environment {
	return &Environment{store: map[string]object.Object{}}
}

func NewEnclosedEnvironment(parent *Environment) *Environment {
	return &Environment{store: map[string]object.Object{}, parent: parent}
}

func (e *Environment) Get(name string) (object.Object, bool) {
	obj, ok := e.store[name]
	if !ok && e.parent != nil {
		return e.parent.Get(name)
	}
	return obj, ok
}

func (e *Environment) Set(name string, val object.Object) {
	e.store[name] = val
}

func New(store *persist.Store, tables map[string]*semantic.TableInfo) *Interpreter {
	return &Interpreter{
		store:  store,
		env:    NewEnvironment(),
		tables: tables,
		out:    &strings.Builder{},
	}
}

func (i *Interpreter) Output() string {
	return i.out.String()
}

func (i *Interpreter) ResetOutput() {
	i.out.Reset()
}

func (i *Interpreter) Interpret(prog *ast.Program) (object.Object, error) {
	var result object.Object = &object.TNull{}
	for _, stmt := range prog.Statements {
		var err error
		result, err = i.execStmt(stmt)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (i *Interpreter) execStmt(stmt ast.Statement) (object.Object, error) {
	switch s := stmt.(type) {
	case *ast.TableDecl:
		return i.execTableDecl(s)
	case *ast.AssignStmt:
		return i.execAssign(s)
	case *ast.IfStmt:
		return i.execIf(s)
	case *ast.ReturnStmt:
		return i.eval(s.Value)
	case *ast.ListStmt:
		return i.execList(s)
	case *ast.ExpressionStmt:
		return i.eval(s.Expr)
	}
	return &object.TNull{}, nil
}

func (i *Interpreter) execTableDecl(td *ast.TableDecl) (object.Object, error) {
	tableInfo, ok := i.tables[td.Name]
	if !ok {
		return nil, fmt.Errorf("table %s not registered", td.Name)
	}
	err := i.store.CreateTable(td.Name, tableInfo.Fields)
	if err != nil {
		return nil, fmt.Errorf("create table %s: %w", td.Name, err)
	}
	return &object.TNull{}, nil
}

func (i *Interpreter) execAssign(stmt *ast.AssignStmt) (object.Object, error) {
	val, err := i.eval(stmt.Right)
	if err != nil {
		return nil, err
	}
	switch left := stmt.Left.(type) {
	case *ast.IdentExpr:
		i.env.Set(left.Name, val)
		return val, nil
	case *ast.DotExpr:
		obj, err := i.eval(left.Left)
		if err != nil {
			return nil, err
		}
		rec, ok := obj.(*object.TRecord)
		if !ok {
			return nil, fmt.Errorf("cannot set field on non-record")
		}
		rec.Set(left.Name, val)
		return val, nil
	}
	return nil, fmt.Errorf("invalid assignment target")
}

func (i *Interpreter) execIf(stmt *ast.IfStmt) (object.Object, error) {
	cond, err := i.eval(stmt.Cond)
	if err != nil {
		return nil, err
	}
	if isTruthy(cond) {
		return i.Interpret(stmt.Body)
	} else if stmt.ElseBody != nil {
		return i.Interpret(stmt.ElseBody)
	}
	return &object.TNull{}, nil
}

func (i *Interpreter) execList(stmt *ast.ListStmt) (object.Object, error) {
	val, err := i.eval(stmt.Value)
	if err != nil {
		return nil, err
	}
	i.displayValue(val)
	return val, nil
}

func (i *Interpreter) displayValue(val object.Object) {
	switch v := val.(type) {
	case *object.TTable:
		rows, err := i.store.List(v.Name)
		if err != nil {
			i.out.WriteString(fmt.Sprintf("ERROR: %s\n", err))
			return
		}
		schema, err := i.store.GetSchema(v.Name)
		if err != nil {
			i.out.WriteString(fmt.Sprintf("ERROR: %s\n", err))
			return
		}
		headers := []string{"_id"}
		for _, f := range schema {
			headers = append(headers, f.Name)
		}
		i.out.WriteString(strings.Join(headers, "\t") + "\n")
		for _, row := range rows {
			var cells []string
			if id, ok := row["_id"]; ok {
				cells = append(cells, id.String())
			}
			for _, f := range schema {
				if v, ok := row[f.Name]; ok && v.Type() != object.NULL_OBJ {
					cells = append(cells, v.String())
				} else {
					cells = append(cells, "")
				}
			}
			i.out.WriteString(strings.Join(cells, "\t") + "\n")
		}
	case *object.TList:
		for _, elem := range v.Elements {
			i.displayValue(elem)
		}
	default:
		i.out.WriteString(val.String() + "\n")
	}
}

func (i *Interpreter) eval(expr ast.Expression) (object.Object, error) {
	switch e := expr.(type) {
	case *ast.LiteralExpr:
		return i.evalLiteral(e)
	case *ast.IdentExpr:
		return i.evalIdent(e)
	case *ast.DotExpr:
		return i.evalDot(e)
	case *ast.CallExpr:
		return i.evalCall(e)
	case *ast.BinaryExpr:
		return i.evalBinary(e)
	case *ast.UnaryExpr:
		return i.evalUnary(e)
	case *ast.RecordLiteral:
		return i.evalRecord(e)
	}
	return nil, fmt.Errorf("unknown expression type")
}

func (i *Interpreter) evalLiteral(lit *ast.LiteralExpr) (object.Object, error) {
	switch v := lit.Value.(type) {
	case string:
		return &object.TString{Value: v}, nil
	case int64:
		return &object.TInteger{Value: v}, nil
	case float64:
		return &object.TNumber{Value: v}, nil
	case bool:
		return &object.TBoolean{Value: v}, nil
	}
	return nil, fmt.Errorf("unknown literal type")
}

func (i *Interpreter) evalIdent(ident *ast.IdentExpr) (object.Object, error) {
	// Check if it's a table name
	if info, ok := i.tables[ident.Name]; ok {
		return &object.TTable{Name: ident.Name, Fields: info.Fields}, nil
	}
	// Check environment
	obj, ok := i.env.Get(ident.Name)
	if !ok {
		return nil, fmt.Errorf("line %d: undefined variable %s", ident.Token.Line, ident.Name)
	}
	return obj, nil
}

func (i *Interpreter) evalDot(dot *ast.DotExpr) (object.Object, error) {
	left, err := i.eval(dot.Left)
	if err != nil {
		return nil, err
	}
	switch v := left.(type) {
	case *object.TRecord:
		return v.Get(dot.Name), nil
	case *object.TTable:
		// Return a table method reference
		return &object.TTable{Name: v.Name, Fields: v.Fields}, nil
	}
	return nil, fmt.Errorf("cannot access field %s on %s", dot.Name, left.Type())
}

func (i *Interpreter) evalCall(call *ast.CallExpr) (object.Object, error) {
	// Check for table methods: TableName.Method(args)
	if dot, ok := call.Func.(*ast.DotExpr); ok {
		if ident, ok := dot.Left.(*ast.IdentExpr); ok {
			if info, exists := i.tables[ident.Name]; exists {
				return i.evalTableMethod(ident.Name, info, dot.Name, call.Args)
			}
		}
		// Record method: record.Method(args)
		left, err := i.eval(dot.Left)
		if err != nil {
			return nil, err
		}
		if rec, ok := left.(*object.TRecord); ok {
			return i.evalRecordMethod(rec, dot.Name, call.Args)
		}
	}
	// Regular function call
	return nil, fmt.Errorf("function calls not yet supported")
}

func (i *Interpreter) evalTableMethod(tableName string, info *semantic.TableInfo, method string, args []ast.Expression) (object.Object, error) {
	switch method {
	case "GET":
		if len(args) != 1 {
			return nil, fmt.Errorf("GET requires 1 argument (id)")
		}
		idObj, err := i.eval(args[0])
		if err != nil {
			return nil, err
		}
		id, ok := idObj.(*object.TInteger)
		if !ok {
			return nil, fmt.Errorf("GET requires integer argument")
		}
		row, err := i.store.GetByID(tableName, id.Value)
		if err != nil {
			return nil, fmt.Errorf("GET %s(%d): %w", tableName, id.Value, err)
		}
		rec := &object.TRecord{
			Fields: row,
			Table:  tableName,
			ID:     id.Value,
		}
		// Build Order from schema
		for _, f := range info.Fields {
			rec.Order = append(rec.Order, f.Name)
		}
		rec.Order = append([]string{"_id"}, rec.Order...)
		return rec, nil

	case "CREATE":
		if len(args) != 1 {
			return nil, fmt.Errorf("CREATE requires 1 argument (record)")
		}
		recObj, err := i.eval(args[0])
		if err != nil {
			return nil, err
		}
		recLit, ok := recObj.(*object.TRecord)
		if !ok {
			return nil, fmt.Errorf("CREATE requires a record literal")
		}
		rec := &object.TRecord{
			Fields: map[string]object.Object{},
			Table:  tableName,
		}
		for _, f := range info.Fields {
			if v := recLit.Get(f.Name); v.Type() != object.NULL_OBJ {
				rec.Fields[f.Name] = v
			}
		}
		rec.Order = recLit.Order
		return rec, nil

	default:
		return nil, fmt.Errorf("unknown table method: %s", method)
	}
}

func (i *Interpreter) evalRecordMethod(rec *object.TRecord, method string, args []ast.Expression) (object.Object, error) {
	switch method {
	case "SAVE":
		if rec.ID > 0 {
			err := i.store.Update(rec.Table, rec.ID, rec.Fields)
			if err != nil {
				return nil, fmt.Errorf("SAVE %s(%d): %w", rec.Table, rec.ID, err)
			}
		} else {
			id, err := i.store.Insert(rec.Table, rec.Fields)
			if err != nil {
				return nil, fmt.Errorf("SAVE %s: %w", rec.Table, err)
			}
			rec.ID = id
			rec.Fields["_id"] = &object.TInteger{Value: id}
		}
		return rec, nil

	case "DELETE":
		if rec.ID <= 0 {
			return nil, fmt.Errorf("cannot DELETE unsaved record")
		}
		err := i.store.Delete(rec.Table, rec.ID)
		if err != nil {
			return nil, fmt.Errorf("DELETE %s(%d): %w", rec.Table, rec.ID, err)
		}
		return &object.TNull{}, nil

	default:
		return nil, fmt.Errorf("unknown record method: %s", method)
	}
}

func (i *Interpreter) evalBinary(bin *ast.BinaryExpr) (object.Object, error) {
	left, err := i.eval(bin.Left)
	if err != nil {
		return nil, err
	}
	right, err := i.eval(bin.Right)
	if err != nil {
		return nil, err
	}

	switch bin.Op {
	case "+":
		return i.evalAdd(left, right)
	case "-":
		return i.evalSub(left, right)
	case "*":
		return i.evalMul(left, right)
	case "/":
		return i.evalDiv(left, right)
	case "==":
		return &object.TBoolean{Value: objectsEqual(left, right)}, nil
	case "!=":
		return &object.TBoolean{Value: !objectsEqual(left, right)}, nil
	case "<":
		return i.evalCompare(left, right, func(a, b float64) bool { return a < b })
	case ">":
		return i.evalCompare(left, right, func(a, b float64) bool { return a > b })
	case "<=":
		return i.evalCompare(left, right, func(a, b float64) bool { return a <= b })
	case ">=":
		return i.evalCompare(left, right, func(a, b float64) bool { return a >= b })
	}
	return nil, fmt.Errorf("unknown operator: %s", bin.Op)
}

func (i *Interpreter) evalAdd(a, b object.Object) (object.Object, error) {
	switch va := a.(type) {
	case *object.TString:
		if vb, ok := b.(*object.TString); ok {
			return &object.TString{Value: va.Value + vb.Value}, nil
		}
		return &object.TString{Value: va.Value + b.String()}, nil
	case *object.TInteger:
		switch vb := b.(type) {
		case *object.TInteger:
			return &object.TInteger{Value: va.Value + vb.Value}, nil
		case *object.TNumber:
			return &object.TNumber{Value: float64(va.Value) + vb.Value}, nil
		}
	case *object.TNumber:
		switch vb := b.(type) {
		case *object.TNumber:
			return &object.TNumber{Value: va.Value + vb.Value}, nil
		case *object.TInteger:
			return &object.TNumber{Value: va.Value + float64(vb.Value)}, nil
		case *object.TMoney:
			return &object.TNumber{Value: va.Value + float64(vb.Cents)/100.0}, nil
		}
	case *object.TMoney:
		switch vb := b.(type) {
		case *object.TMoney:
			return &object.TMoney{Cents: va.Cents + vb.Cents}, nil
		case *object.TInteger:
			return &object.TMoney{Cents: va.Cents + vb.Value*100}, nil
		case *object.TNumber:
			return &object.TMoney{Cents: va.Cents + int64(math.Round(vb.Value*100))}, nil
		}
	}
	return nil, fmt.Errorf("type mismatch: cannot add %s and %s", a.Type(), b.Type())
}

func (i *Interpreter) evalSub(a, b object.Object) (object.Object, error) {
	switch va := a.(type) {
	case *object.TInteger:
		switch vb := b.(type) {
		case *object.TInteger:
			return &object.TInteger{Value: va.Value - vb.Value}, nil
		case *object.TNumber:
			return &object.TNumber{Value: float64(va.Value) - vb.Value}, nil
		}
	case *object.TNumber:
		switch vb := b.(type) {
		case *object.TNumber:
			return &object.TNumber{Value: va.Value - vb.Value}, nil
		case *object.TInteger:
			return &object.TNumber{Value: va.Value - float64(vb.Value)}, nil
		}
	case *object.TMoney:
		switch vb := b.(type) {
		case *object.TMoney:
			return &object.TMoney{Cents: va.Cents - vb.Cents}, nil
		case *object.TInteger:
			return &object.TMoney{Cents: va.Cents - vb.Value*100}, nil
		}
	}
	return nil, fmt.Errorf("type mismatch: cannot subtract %s and %s", a.Type(), b.Type())
}

func (i *Interpreter) evalMul(a, b object.Object) (object.Object, error) {
	switch va := a.(type) {
	case *object.TInteger:
		switch vb := b.(type) {
		case *object.TInteger:
			return &object.TInteger{Value: va.Value * vb.Value}, nil
		case *object.TNumber:
			return &object.TNumber{Value: float64(va.Value) * vb.Value}, nil
		}
	case *object.TNumber:
		switch vb := b.(type) {
		case *object.TNumber:
			return &object.TNumber{Value: va.Value * vb.Value}, nil
		case *object.TInteger:
			return &object.TNumber{Value: va.Value * float64(vb.Value)}, nil
		}
	case *object.TMoney:
		switch vb := b.(type) {
		case *object.TInteger:
			return &object.TMoney{Cents: va.Cents * vb.Value}, nil
		case *object.TNumber:
			return &object.TMoney{Cents: int64(math.Round(float64(va.Cents) * vb.Value))}, nil
		}
	}
	return nil, fmt.Errorf("type mismatch: cannot multiply %s and %s", a.Type(), b.Type())
}

func (i *Interpreter) evalDiv(a, b object.Object) (object.Object, error) {
	switch va := a.(type) {
	case *object.TInteger:
		switch vb := b.(type) {
		case *object.TInteger:
			if vb.Value == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return &object.TInteger{Value: va.Value / vb.Value}, nil
		case *object.TNumber:
			if vb.Value == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return &object.TNumber{Value: float64(va.Value) / vb.Value}, nil
		}
	case *object.TNumber:
		switch vb := b.(type) {
		case *object.TNumber:
			if vb.Value == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return &object.TNumber{Value: va.Value / vb.Value}, nil
		case *object.TInteger:
			if vb.Value == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return &object.TNumber{Value: va.Value / float64(vb.Value)}, nil
		}
	case *object.TMoney:
		switch vb := b.(type) {
		case *object.TInteger:
			if vb.Value == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return &object.TMoney{Cents: va.Cents / vb.Value}, nil
		case *object.TNumber:
			if vb.Value == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return &object.TMoney{Cents: int64(math.Round(float64(va.Cents) / vb.Value))}, nil
		}
	}
	return nil, fmt.Errorf("type mismatch: cannot divide %s by %s", a.Type(), b.Type())
}

func (i *Interpreter) evalCompare(a, b object.Object, cmp func(float64, float64) bool) (object.Object, error) {
	af, err := toFloat(a)
	if err != nil {
		return nil, err
	}
	bf, err := toFloat(b)
	if err != nil {
		return nil, err
	}
	return &object.TBoolean{Value: cmp(af, bf)}, nil
}

func (i *Interpreter) evalUnary(un *ast.UnaryExpr) (object.Object, error) {
	right, err := i.eval(un.Right)
	if err != nil {
		return nil, err
	}
	switch un.Op {
	case "-":
		switch v := right.(type) {
		case *object.TInteger:
			return &object.TInteger{Value: -v.Value}, nil
		case *object.TNumber:
			return &object.TNumber{Value: -v.Value}, nil
		case *object.TMoney:
			return &object.TMoney{Cents: -v.Cents}, nil
		}
		return nil, fmt.Errorf("cannot negate %s", right.Type())
	}
	return nil, fmt.Errorf("unknown unary operator: %s", un.Op)
}

func (i *Interpreter) evalRecord(rlit *ast.RecordLiteral) (object.Object, error) {
	fields := map[string]object.Object{}
	order := []string{}
	for _, key := range rlit.Order {
		val, err := i.eval(rlit.Fields[key])
		if err != nil {
			return nil, err
		}
		fields[key] = val
		order = append(order, key)
	}
	return &object.TRecord{Fields: fields, Order: order}, nil
}

func isTruthy(obj object.Object) bool {
	switch v := obj.(type) {
	case *object.TBoolean:
		return v.Value
	case *object.TNull:
		return false
	default:
		return true
	}
}

func objectsEqual(a, b object.Object) bool {
	switch va := a.(type) {
	case *object.TString:
		vb, ok := b.(*object.TString)
		return ok && va.Value == vb.Value
	case *object.TInteger:
		vb, ok := b.(*object.TInteger)
		return ok && va.Value == vb.Value
	case *object.TNumber:
		vb, ok := b.(*object.TNumber)
		return ok && va.Value == vb.Value
	case *object.TBoolean:
		vb, ok := b.(*object.TBoolean)
		return ok && va.Value == vb.Value
	case *object.TNull:
		_, ok := b.(*object.TNull)
		return ok
	}
	return false
}

func toFloat(obj object.Object) (float64, error) {
	switch v := obj.(type) {
	case *object.TInteger:
		return float64(v.Value), nil
	case *object.TNumber:
		return v.Value, nil
	case *object.TMoney:
		return float64(v.Cents) / 100.0, nil
	}
	return 0, fmt.Errorf("cannot convert %s to number", obj.Type())
}

func ParseMoney(s string) (int64, error) {
	s = strings.TrimPrefix(s, "$")
	if strings.Contains(s, ".") {
		var whole, frac int64
		n, err := fmt.Sscanf(s, "%d.%d", &whole, &frac)
		if err != nil || n < 1 {
			return 0, fmt.Errorf("invalid money format: %s", s)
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

func (i *Interpreter) Eval(expr ast.Expression) (object.Object, error) {
	return i.eval(expr)
}