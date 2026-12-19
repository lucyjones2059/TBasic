package object

import "fmt"

type Type string

const (
	TEXT_OBJ    Type = "TEXT"
	INTEGER_OBJ Type = "INTEGER"
	NUMBER_OBJ  Type = "NUMBER"
	MONEY_OBJ   Type = "MONEY"
	BOOLEAN_OBJ Type = "BOOLEAN"
	RECORD_OBJ  Type = "RECORD"
	TABLE_OBJ   Type = "TABLE"
	LIST_OBJ    Type = "LIST"
	NULL_OBJ    Type = "NULL"
	ERROR_OBJ   Type = "ERROR"
)

type Object interface {
	Type() Type
	String() string
}

type TString struct {
	Value string
}

func (o *TString) Type() Type  { return TEXT_OBJ }
func (o *TString) String() string { return o.Value }

type TInteger struct {
	Value int64
}

func (o *TInteger) Type() Type  { return INTEGER_OBJ }
func (o *TInteger) String() string { return fmt.Sprintf("%d", o.Value) }

type TNumber struct {
	Value float64
}

func (o *TNumber) Type() Type  { return NUMBER_OBJ }
func (o *TNumber) String() string { return fmt.Sprintf("%g", o.Value) }

type TMoney struct {
	Cents int64
}

func (o *TMoney) Type() Type  { return MONEY_OBJ }
func (o *TMoney) String() string {
	whole := o.Cents / 100
	frac := o.Cents % 100
	if frac < 0 {
		frac = -frac
	}
	return fmt.Sprintf("$%d.%02d", whole, frac)
}

type TBoolean struct {
	Value bool
}

func (o *TBoolean) Type() Type  { return BOOLEAN_OBJ }
func (o *TBoolean) String() string {
	if o.Value {
		return "true"
	}
	return "false"
}

type TRecord struct {
	Fields map[string]Object
	Order  []string
	Table  string
	ID     int64
}

func (o *TRecord) Type() Type  { return RECORD_OBJ }
func (o *TRecord) String() string {
	s := "{"
	for i, k := range o.Order {
		if i > 0 {
			s += ", "
		}
		if v, ok := o.Fields[k]; ok {
			s += fmt.Sprintf("%s: %s", k, v.String())
		}
	}
	s += "}"
	return s
}

func (o *TRecord) Get(key string) Object {
	if key == "_id" {
		return &TInteger{Value: o.ID}
	}
	if v, ok := o.Fields[key]; ok {
		return v
	}
	return &TNull{}
}

func (o *TRecord) Set(key string, val Object) {
	o.Fields[key] = val
}

type TTable struct {
	Name   string
	Fields []FieldInfo
}

type FieldInfo struct {
	Name string
	Type Type
}

func (o *TTable) Type() Type  { return TABLE_OBJ }
func (o *TTable) String() string { return "TABLE " + o.Name }

type TList struct {
	Elements []Object
}

func (o *TList) Type() Type  { return LIST_OBJ }
func (o *TList) String() string {
	s := "["
	for i, e := range o.Elements {
		if i > 0 {
			s += ", "
		}
		s += e.String()
	}
	s += "]"
	return s
}

type TNull struct{}

func (o *TNull) Type() Type  { return NULL_OBJ }
func (o *TNull) String() string { return "null" }

type TError struct {
	Message string
}

func (o *TError) Type() Type  { return ERROR_OBJ }
func (o *TError) String() string { return "ERROR: " + o.Message }