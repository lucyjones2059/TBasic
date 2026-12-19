package persist

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/kiserp/tbasic/internal/object"
	"github.com/kiserp/tbasic/internal/token"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.init(); err != nil {
		return nil, fmt.Errorf("init db: %w", err)
	}
	return s, nil
}

func (s *Store) init() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS __schema (
		table_name TEXT PRIMARY KEY,
		module TEXT DEFAULT 'main',
		fields TEXT NOT NULL
	)`)
	return err
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CreateTable(name string, fields []object.FieldInfo) error {
	var cols []string
	cols = append(cols, "_id INTEGER PRIMARY KEY AUTOINCREMENT")
	for _, f := range fields {
		cols = append(cols, fmt.Sprintf("\"%s\" %s", f.Name, sqlType(f.Type)))
	}
	query := fmt.Sprintf("CREATE TABLE IF NOT EXISTS \"%s\" (%s)", name, strings.Join(cols, ", "))
	if _, err := s.db.Exec(query); err != nil {
		return fmt.Errorf("create table %s: %w", name, err)
	}
	var fieldStrs []string
	for _, f := range fields {
		fieldStrs = append(fieldStrs, f.Name+":"+string(f.Type))
	}
	_, err := s.db.Exec("INSERT OR REPLACE INTO __schema (table_name, fields) VALUES (?, ?)",
		name, strings.Join(fieldStrs, ","))
	return err
}

func (s *Store) GetSchema(tableName string) ([]object.FieldInfo, error) {
	row := s.db.QueryRow("SELECT fields FROM __schema WHERE table_name = ?", tableName)
	var fieldStr string
	if err := row.Scan(&fieldStr); err != nil {
		return nil, err
	}
	var fields []object.FieldInfo
	for _, f := range strings.Split(fieldStr, ",") {
		parts := strings.SplitN(f, ":", 2)
		if len(parts) == 2 {
			fields = append(fields, object.FieldInfo{Name: parts[0], Type: object.Type(parts[1])})
		}
	}
	return fields, nil
}

func (s *Store) Insert(table string, record map[string]object.Object) (int64, error) {
	fields, err := s.GetSchema(table)
	if err != nil {
		return 0, fmt.Errorf("get schema: %w", err)
	}

	var colNames []string
	var placeholders []string
	var values []interface{}

	for _, f := range fields {
		if v, ok := record[f.Name]; ok && v.Type() != object.NULL_OBJ {
			colNames = append(colNames, "\""+f.Name+"\"")
			placeholders = append(placeholders, "?")
			values = append(values, toSQLValue(f.Type, v))
		}
	}

	if len(colNames) == 0 {
		query := fmt.Sprintf("INSERT INTO \"%s\" DEFAULT VALUES", table)
		res, err := s.db.Exec(query)
		if err != nil {
			return 0, fmt.Errorf("insert: %w", err)
		}
		return res.LastInsertId()
	}

	query := fmt.Sprintf("INSERT INTO \"%s\" (%s) VALUES (%s)",
		table, strings.Join(colNames, ", "), strings.Join(placeholders, ", "))
	res, err := s.db.Exec(query, values...)
	if err != nil {
		return 0, fmt.Errorf("insert: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) Update(table string, id int64, record map[string]object.Object) error {
	fields, err := s.GetSchema(table)
	if err != nil {
		return fmt.Errorf("get schema: %w", err)
	}

	var setClauses []string
	var values []interface{}

	for _, f := range fields {
		if v, ok := record[f.Name]; ok && v.Type() != object.NULL_OBJ {
			setClauses = append(setClauses, "\""+f.Name+"\" = ?")
			values = append(values, toSQLValue(f.Type, v))
		}
	}

	if len(setClauses) == 0 {
		return nil
	}

	values = append(values, id)
	query := fmt.Sprintf("UPDATE \"%s\" SET %s WHERE _id = ?",
		table, strings.Join(setClauses, ", "))
	_, err = s.db.Exec(query, values...)
	return err
}

func (s *Store) GetByID(table string, id int64) (map[string]object.Object, error) {
	fields, err := s.GetSchema(table)
	if err != nil {
		return nil, err
	}

	var colNames []string
	for _, f := range fields {
		colNames = append(colNames, "\""+f.Name+"\"")
	}

	query := fmt.Sprintf("SELECT _id, %s FROM \"%s\" WHERE _id = ?",
		strings.Join(colNames, ", "), table)
	row := s.db.QueryRow(query, id)

	scanTargets := []interface{}{}
	var recordID int64
	scanTargets = append(scanTargets, &recordID)
	colPtrs := make([]interface{}, len(fields))
	for i := range fields {
		colPtrs[i] = new(sql.NullString)
		scanTargets = append(scanTargets, colPtrs[i])
	}

	if err := row.Scan(scanTargets...); err != nil {
		return nil, err
	}

	result := map[string]object.Object{}
	for i, f := range fields {
		ns := colPtrs[i].(*sql.NullString)
		if ns.Valid {
			result[f.Name] = fromSQLValue(f.Type, ns.String)
		}
	}
	result["_id"] = &object.TInteger{Value: recordID}
	return result, nil
}

func (s *Store) Delete(table string, id int64) error {
	_, err := s.db.Exec(fmt.Sprintf("DELETE FROM \"%s\" WHERE _id = ?", table), id)
	return err
}

func (s *Store) List(table string) ([]map[string]object.Object, error) {
	fields, err := s.GetSchema(table)
	if err != nil {
		return nil, err
	}

	var colNames []string
	for _, f := range fields {
		colNames = append(colNames, "\""+f.Name+"\"")
	}

	query := fmt.Sprintf("SELECT _id, %s FROM \"%s\"", strings.Join(colNames, ", "), table)
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]object.Object
	for rows.Next() {
		scanTargets := []interface{}{}
		var recordID int64
		scanTargets = append(scanTargets, &recordID)
		colPtrs := make([]interface{}, len(fields))
		for i := range fields {
			colPtrs[i] = new(sql.NullString)
			scanTargets = append(scanTargets, colPtrs[i])
		}

		if err := rows.Scan(scanTargets...); err != nil {
			return nil, err
		}

		record := map[string]object.Object{}
		for i, f := range fields {
			ns := colPtrs[i].(*sql.NullString)
			if ns.Valid {
				record[f.Name] = fromSQLValue(f.Type, ns.String)
			}
		}
		record["_id"] = &object.TInteger{Value: recordID}
		results = append(results, record)
	}
	return results, nil
}

func sqlType(t object.Type) string {
	switch t {
	case object.TEXT_OBJ:
		return "TEXT"
	case object.INTEGER_OBJ:
		return "INTEGER"
	case object.NUMBER_OBJ:
		return "REAL"
	case object.MONEY_OBJ:
		return "INTEGER"
	case object.BOOLEAN_OBJ:
		return "INTEGER"
	}
	return "TEXT"
}

func toSQLValue(t object.Type, obj object.Object) interface{} {
	switch t {
	case object.TEXT_OBJ:
		if s, ok := obj.(*object.TString); ok {
			return s.Value
		}
		return obj.String()
	case object.INTEGER_OBJ:
		switch v := obj.(type) {
		case *object.TInteger:
			return v.Value
		}
		return 0
	case object.NUMBER_OBJ:
		switch v := obj.(type) {
		case *object.TNumber:
			return v.Value
		case *object.TInteger:
			return float64(v.Value)
		}
		return 0.0
	case object.MONEY_OBJ:
		switch v := obj.(type) {
		case *object.TMoney:
			return v.Cents
		}
		return 0
	case object.BOOLEAN_OBJ:
		switch v := obj.(type) {
		case *object.TBoolean:
			if v.Value {
				return 1
			}
			return 0
		}
		return 0
	}
	return obj.String()
}

func fromSQLValue(t object.Type, val string) object.Object {
	switch t {
	case object.TEXT_OBJ:
		return &object.TString{Value: val}
	case object.INTEGER_OBJ:
		var v int64
		fmt.Sscanf(val, "%d", &v)
		return &object.TInteger{Value: v}
	case object.NUMBER_OBJ:
		var v float64
		fmt.Sscanf(val, "%f", &v)
		return &object.TNumber{Value: v}
	case object.MONEY_OBJ:
		var v int64
		fmt.Sscanf(val, "%d", &v)
		return &object.TMoney{Cents: v}
	case object.BOOLEAN_OBJ:
		return &object.TBoolean{Value: val == "1"}
	}
	return &object.TNull{}
}

func TokenTypeToObjectType(tok token.TokenType) object.Type {
	switch tok {
	case token.TEXT:
		return object.TEXT_OBJ
	case token.INTEGER:
		return object.INTEGER_OBJ
	case token.NUMBER:
		return object.NUMBER_OBJ
	case token.MONEY_TYPE:
		return object.MONEY_OBJ
	case token.BOOLEAN:
		return object.BOOLEAN_OBJ
	}
	return object.TEXT_OBJ
}