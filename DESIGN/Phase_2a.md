# Phase 2a: MODULE System + SQLite Persistence

## Overview

Add MODULE as a scoping construct and replace the in-memory table store with SQLite. Tables are owned by modules. No messaging yet — this phase establishes the persistence and module boundary foundation.

---

## New Syntax

```
program        = module_decl ;

module_decl    = "MODULE" ident { statement } "END" ;

statement      = table_decl | assignment | if_stmt | return_stmt | list_stmt | expr_stmt ;
```

A `.tbs` file declares exactly one module (multi-module files come in Phase 2b).

Example:

```tbs
MODULE Sales

TABLE Customer
    Name TEXT
    Email TEXT
    Balance MONEY
END

TABLE SalesOrder
    CustomerName TEXT
    Amount MONEY
END

c = Customer.GET(1)
LIST Customer

END
```

---

## Project Structure Changes

```
tbasic/
├── go.mod
├── cmd/tbasic/
│   └── main.go                  # Updated: module-aware execution
├── internal/
│   ├── token/
│   │   └── token.go             # +MODULE keyword
│   ├── lexer/
│   │   └── lexer.go             # +MODULE token recognition
│   ├── ast/
│   │   └── ast.go               # +Module node (wraps program)
│   ├── parser/
│   │   └── parser.go            # +parseModule()
│   ├── semantic/
│   │   └── analyzer.go          # Module-scoped symbol tables
│   ├── object/
│   │   └── object.go            # No changes
│   ├── table/
│   │   └── table.go             # REPLACED by SQLite-backed store
│   ├── interpreter/
│   │   └── interpreter.go       # Module-aware environment
│   ├── persist/                  # NEW package
│   │   ├── persist.go           # SQLite connection, migrations, query builder
│   │   └── persist_test.go
│   └── runtime/                  # NEW package (shared runtime types)
│       └── runtime.go           # Module runtime descriptor (Name, Tables, Mailbox chan — mailbox for 2b)
└── examples/
    ├── hello.tbs
    └── crud.tbs
```

---

## Implementation Order (Phase 2a)

| Step | File | Description |
|------|------|-------------|
| 1 | `go.mod` | Add SQLite driver dependency (`modernc.org/sqlite`) |
| 2 | `internal/token/token.go` | Add MODULE token |
| 3 | `internal/lexer/lexer.go` | Recognize `MODULE` keyword |
| 4 | `internal/ast/ast.go` | Add `Module` node (Name string, Statements []Statement) |
| 5 | `internal/parser/parser.go` | Add `parseModule()` — top level is now MODULE ... END |
| 6 | `internal/semantic/analyzer.go` | Module-scoped environments; validate table names don't collide across modules (once multi-module arrives) |
| 7 | `internal/persist/persist.go` | New package: Open/close SQLite DB, auto-create tables from TABLE decls (CREATE TABLE IF NOT EXISTS), map TBasic types to SQLite types (TEXT→TEXT, INTEGER→INTEGER, NUMBER→REAL, MONEY→INTEGER, BOOLEAN→INTEGER), basic CRUD: Insert(module, table, record) → id, Update(module, table, id, record), Get(module, table, id) → record, Delete(module, table, id), List(module, table) → []records |
| 8 | `internal/interpreter/interpreter.go` | Replace in-memory table ops with SQLite-backed calls via persist package. Module-aware environment. Built-in CRUD methods now go through SQLite. |
| 9 | `cmd/tbasic/main.go` | Init SQLite DB on startup, pass to interpreter, close on exit |
| 10 | `examples/` | Update examples to use MODULE wrapper |

---

## SQLite Schema Mapping

| TBasic Type | SQLite Type | Notes |
|-------------|-------------|-------|
| TEXT | TEXT | UTF-8 |
| INTEGER | INTEGER | 64-bit signed |
| NUMBER | REAL | 8-byte float |
| MONEY | INTEGER | Stored as cents (int64) |
| BOOLEAN | INTEGER | 0 or 1 |

Each TBasic table becomes a SQLite table with name `{module}_{table}` to avoid collisions. Auto-column `_id INTEGER PRIMARY KEY AUTOINCREMENT`.

---

## Key Design Decisions

- **One DB file per application** — `tbasic.db` in the working directory.
- **Tables are auto-created** — When a MODULE is loaded, all its TABLES are created in SQLite (CREATE TABLE IF NOT EXISTS).
- **Records are stored as rows** — Field names map to column names, values map to cells.
- **No migrations** — Table schema is fixed at compile time (cannot ALTER TABLE from TBasic code in Phase 2a).
- **Module name prefixes tables** — Table `Customer` in module `Sales` becomes SQLite table `Sales_Customer`.
- **No SEND/ON yet** — Single-module files only. SEND and ON keywords are not yet added.

---

## Dependencies

- `modernc.org/sqlite` — Pure Go SQLite driver (no CGO required).

---

## Testing Strategy

- Unit tests for persist package (CRUD operations, type mapping).
- Integration test: write a `.tbs` file with TABLE + CRUD, run it, verify SQLite DB contains correct data.
- Verify data persists across interpreter restarts.