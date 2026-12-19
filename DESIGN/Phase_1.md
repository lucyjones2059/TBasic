# Phase 1: TBasic Core Language

## Overview

Build the TBasic programming language interpreter in Go with SQLite persistence (future), source extension `.tbs`. Phase 1 covers: syntax definition, lexer, parser, AST, semantic analysis, in-memory table storage, and a tree-walking interpreter.

---

## Project Structure

```
tbasic/
├── go.mod
├── cmd/tbasic/
│   └── main.go               # CLI: tbasic run <file.tbs>
├── internal/
│   ├── token/
│   │   └── token.go          # Token type definitions
│   ├── lexer/
│   │   └── lexer.go          # Source → tokens
│   ├── ast/
│   │   └── ast.go            # AST node types
│   ├── parser/
│   │   └── parser.go         # Tokens → AST
│   ├── semantic/
│   │   └── analyzer.go       # Type checking + symbol resolution
│   ├── object/
│   │   └── object.go         # Runtime values
│   ├── table/
│   │   └── table.go          # In-memory table store
│   └── interpreter/
│       └── interpreter.go    # Tree-walking AST interpreter
└── examples/
    ├── hello.tbs
    └── crud.tbs
```

---

## Language Syntax (EBNF)

```
program        = { statement } ;

statement      = table_decl | assignment | if_stmt | return_stmt | list_stmt | expr_stmt ;

table_decl     = "TABLE" ident field_list "END" ;
field_list     = { ident type } ;
type           = "TEXT" | "INTEGER" | "NUMBER" | "MONEY" | "BOOLEAN" ;

assignment     = expr "=" expr ;

if_stmt        = "IF" expr statement { "ELSE" statement } "END" ;

return_stmt    = "RETURN" expr ;

list_stmt      = "LIST" expr ;

expr_stmt      = expr ;

expr           = comparison ;
comparison     = addition { ("==" | "!=" | "<" | ">" | "<=" | ">=") addition } ;
addition       = term { ("+" | "-") term } ;
term           = unary { ("*" | "/") unary } ;
unary          = ["-"] primary ;
primary        = literal | ident { "." ident } [ "(" [ expr { "," expr } ] ")" ] | "(" expr ")" ;

literal        = string | integer | number | money | boolean | record_literal ;
string         = '"' { char } '"' ;
integer        = digit { digit } ;
number         = digit { digit } "." digit { digit } ;
money          = "$" integer [ "." digit digit ] ;
boolean        = "true" | "false" ;
record_literal = type_name "{" [ ident ":" expr { "," ident ":" expr } ] "}" ;
```

---

## Comments

- Line comments: `//`
- Block comments: `/* */`
- Comments are stripped during lexing (not preserved in AST).

---

## String Literals

- Double-quoted: `"hello"`
- No escape sequences in Phase 1.

---

## Block Delimiters

- `END` keyword closes blocks (e.g., `TABLE ... END`, `IF ... END`).

---

## Implementation Order

| Step | File | Description |
|------|------|-------------|
| 1 | `go.mod` | Init Go module (`github.com/kiserp/tbasic`) |
| 2 | `internal/token/token.go` | TokenType enum + Token struct (Type, Literal, Line, Col) |
| 3 | `internal/lexer/lexer.go` | Lexer: NextToken(), skip comments, recognize identifiers/keywords/numbers/strings/operators |
| 4 | `internal/ast/ast.go` | Node interface + all AST nodes for statements and expressions |
| 5 | `internal/parser/parser.go` | Recursive descent parser, ParseProgram(), error collection |
| 6 | `internal/semantic/analyzer.go` | Register tables + fields, validate types, type compatibility, collect errors |
| 7 | `internal/object/object.go` | Object interface + TString, TInteger, TNumber, TMoney, TBoolean, TRecord, TTable, TNull |
| 8 | `internal/table/table.go` | TableStore: Insert/Update/GetByID/Delete/List, auto-generated IDs, column type enforcement |
| 9 | `internal/interpreter/interpreter.go` | Walk AST, execute statements, environment, built-in CRUD (`GET`, `CREATE`, `SAVE`, `DELETE`), `LIST` |
| 10 | `cmd/tbasic/main.go` | CLI entry point: read file → lex → parse → semantic analyze → interpret, print errors |
| 11 | `examples/hello.tbs` | Hello world example |
| 12 | `examples/crud.tbs` | CRUD example |

---

## Key Design Decisions

- **No explicit variable declarations** — `x = 5` declares on first use (type is inferred and fixed after first assignment).
- **MONEY stored as int64 cents** — avoids floating-point rounding errors in business math.
- **NUMBER is float64** — for general numeric computation.
- **Table IDs auto-generated** — `Customer.GET(1)` retrieves by auto-incremented ID.
- **SAVE is insert or update** — new record = INSERT, existing (tracked by `_id`) = UPDATE.
- **LIST without argument lists table name** — `LIST Customer` displays all records.
- **Errors are collected, not fail-fast** — semantic analyzer reports all issues at once.

---

## Testing Strategy

- **Lexer**: Unit tests for token-by-token output.
- **Parser**: Unit tests for AST structure (round-trip).
- **Semantic Analyzer**: Unit tests for type error detection.
- **Interpreter**: Unit tests for expression evaluation and statement execution.
- **Integration**: Run `.tbs` example files and verify stdout output.

---

## Dependencies

- Go standard library only (no external dependencies in Phase 1).
- SQLite dependency will be added in a later phase.