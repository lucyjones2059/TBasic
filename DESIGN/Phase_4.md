# Phase 4: Relationships + IMPORT

## Overview

Add two features: **Relationships** between tables (one-to-many, many-to-one) and **IMPORT** for multi-file modules. Relationships enable dot-chain navigation across related records. IMPORT allows splitting a TBasic application across multiple `.tbs` files.

---

## 4a: Relationships

### New Syntax

```
field_decl     = ident type | ident type "MANY" ident ;
```

A field can reference another table directly (many-to-one) or declare a one-to-many relationship:

```tbs
MODULE Sales

TABLE Customer
    Name TEXT
    Email TEXT
    Orders MANY SalesOrder
END

TABLE SalesOrder
    Customer Customer        -- many-to-one reference
    Amount MONEY
END

END
```

### Dot-Chain Navigation

```tbs
order = SalesOrder.GET(1)
name = order.Customer.Name        -- follows Customer reference
LIST name

-- Reverse navigation (one-to-many)
customer = Customer.GET(1)
orders = customer.Orders           -- returns list of related SalesOrder records
LIST orders
```

### Relationship Implementation

#### Many-to-One (single reference)

- A field like `Customer Customer` stores the **ID** of the referenced record.
- At the SQLite level, `Customer` column stores `INTEGER` (the `_id` of the Customer row).
- In the interpreter, `order.Customer` performs a lazy lookup: `Customer.GET(order.Customer_id)`.
- Dot-chain `order.Customer.Name` resolves as: get `Customer` field → lookup record → access `Name` field.

#### One-to-Many (MANY)

- `Orders MANY SalesOrder` is a virtual field — no SQLite column.
- `customer.Orders` performs a query: `SELECT * FROM SalesOrder WHERE Customer = <customer._id>`.
- Returns a list of TRecord objects.

### SQLite Schema Changes

```sql
-- Many-to-one: reference stored as INTEGER (foreign key)
CREATE TABLE Sales_SalesOrder (
    _id INTEGER PRIMARY KEY AUTOINCREMENT,
    Customer INTEGER,       -- FK to Sales_Customer._id
    Amount INTEGER
);

-- One-to-many: no column, resolved via query at runtime
```

### Semantic Validation

- `MANY` target must be a table name in the same module.
- Reference field type must match a table name in the same module.
- Dot-chain path must be valid: each step resolves to a field that exists.
- Circular relationships are allowed (no infinite loop detection needed — lazy lookup handles it).

### Key Decisions

- **No foreign key constraints** in SQLite — relationship integrity is enforced by the interpreter at runtime, not the database layer.
- **Lazy loading** — `order.Customer` triggers a SQL query. No eager loading in Phase 4.
- **MANY returns a list** — `customer.Orders` returns a TList object. `LIST customer.Orders` displays all related orders.
- **Cascade delete is not automatic** — deleting a customer with orders produces an error unless orders are deleted first.

---

## 4b: IMPORT

### New Syntax

```
program        = { import_stmt } module_decl ;

import_stmt    = "IMPORT" ident ;
```

Example:

```tbs
-- main.tbs
IMPORT sales
IMPORT accounting

MODULE Main

ON Startup msg
    SEND Sales Start msg
END

END
```

```tbs
-- sales.tbs
MODULE Sales

TABLE Customer
    Name TEXT
    Email TEXT
END

ON Start msg
    LIST "Sales module started"
END

END
```

### Import Resolution

- `IMPORT sales` looks for `sales.tbs` in the same directory as the importing file.
- The imported file is parsed and its module is registered in the runtime.
- Imported modules are loaded before the importing module is parsed (so SEND targets are known).
- Circular imports produce a compile-time error.

### Implementation

| Step | File | Description |
|------|------|-------------|
| 1 | `internal/parser/parser.go` | Add `parseImportStmt()`. Track imported files to detect cycles. |
| 2 | `internal/ast/ast.go` | Add `ImportStmt` node (ModuleName string) |
| 3 | `internal/token/token.go` | Add IMPORT token |
| 4 | `internal/lexer/lexer.go` | Recognize `IMPORT` keyword |
| 5 | `cmd/tbasic/main.go` | Resolve imports: locate files, parse them, build module registry before interpretation |
| 6 | `internal/semantic/analyzer.go` | Validate imported module exists (file found + parsed successfully) |
| 7 | `internal/runtime/supervisor.go` | Start all modules from all imported files |

### Import Resolution Algorithm

```
1. Start with the entry point file (e.g., main.tbs)
2. Parse file, collecting IMPORT statements
3. For each IMPORT:
   a. If already resolved, skip
   b. If in current resolution stack, error: circular import
   c. Resolve file path: <importing_dir>/<name>.tbs
   d. If file doesn't exist, error
   e. Recursively resolve its imports
   f. Parse and register the module
4. Parse the importing file with all imports resolved
```

---

## Project Structure Changes

```
tbasic/
├── internal/
│   ├── token/
│   │   └── token.go             # +IMPORT, MANY tokens
│   ├── lexer/
│   │   └── lexer.go             # Recognize IMPORT, MANY
│   ├── ast/
│   │   └── ast.go               # +ImportStmt, ManyFieldDecl nodes
│   ├── parser/
│   │   └── parser.go            # +parseImportStmt(), MANY in field parsing
│   ├── semantic/
│   │   └── analyzer.go          # Relationship validation, import resolution, cross-module table references
│   ├── persist/
│   │   └── persist.go           # Relationship-aware queries (lookup by FK, query by MANY)
│   ├── runtime/
│   │   ├── runtime.go           # Multi-file module registry
│   │   ├── message.go
│   │   └── supervisor.go        # Import-aware module startup
│   ├── object/
│   │   └── object.go            # +TList type (for MANY results)
│   └── interpreter/
│       └── interpreter.go       # Dot-chain with relationship resolution, IMPORT handling
└── examples/
    ├── main.tbs                 # Entry point with IMPORTs
    ├── sales.tbs                # Imported module
    └── accounting.tbs           # Imported module
```

---

## Implementation Order

| Step | File | Description |
|------|------|-------------|
| 1 | `internal/token/token.go` | Add IMPORT, MANY tokens |
| 2 | `internal/lexer/lexer.go` | Recognize `IMPORT`, `MANY` |
| 3 | `internal/ast/ast.go` | Add `ImportStmt`, `ManyFieldDecl`, `TList` object type |
| 4 | `internal/parser/parser.go` | Parse `IMPORT`, `MANY` in field declarations |
| 5 | `internal/semantic/analyzer.go` | Validate relationship targets (table exists, field exists), detect circular imports, cross-module table references |
| 6 | `internal/persist/persist.go` | Add `LookupByFK(module, table, fkColumn, fkValue) → TRecord`, `QueryByFK(module, table, fkColumn, fkValue) → []TRecord` |
| 7 | `internal/object/object.go` | Add `TList` (wrapper around `[]Object` with `String()` and `Type()` methods) |
| 8 | `internal/interpreter/interpreter.go` | Dot-chain resolution: detect relationship fields, perform lazy lookup. `MANY` fields return TList. Import handling: resolve files, chain parsing. |
| 9 | `cmd/tbasic/main.go` | Import resolution: locate files, recursively parse, detect cycles, build module registry |
| 10 | `examples/` | Multi-file example with relationships |

---

## Example: Full Feature Demo

### main.tbs

```tbs
IMPORT sales

MODULE Main

ON Startup msg
    SEND Sales CreateSampleData msg
END

END
```

### sales.tbs

```tbs
MODULE Sales

TABLE Customer
    Name TEXT
    Email TEXT
    Orders MANY SalesOrder
END

TABLE SalesOrder
    Customer Customer
    Amount MONEY
END

ON CreateSampleData msg
    c = Customer.CREATE({Name: "Alice", Email: "alice@example.com"})
    c.SAVE()

    o1 = SalesOrder.CREATE({Customer: c._id, Amount: $100.00})
    o1.SAVE()

    o2 = SalesOrder.CREATE({Customer: c._id, Amount: $250.00})
    o2.SAVE()

    -- Dot-chain navigation
    o = SalesOrder.GET(1)
    LIST o.Customer.Name        -- prints "Alice"

    -- Reverse one-to-many
    orders = c.Orders
    LIST orders                 -- prints both orders
END

END
```

---

## Dependencies

- Go standard library only.
- `modernc.org/sqlite` from Phase 2a.

---

## Testing Strategy

- **Unit tests**: MANY field parsing, IMPORT statement parsing.
- **Unit tests**: Semantic validation — invalid relationship target, circular import detection.
- **Unit tests**: Relationship lazy lookup — many-to-one resolves correctly.
- **Unit tests**: MANY reverse lookup — queries by FK, returns correct list.
- **Integration test**: Multi-file `.tbs` application with IMPORTs.
- **Integration test**: Dot-chain navigation across 3 levels (e.g., `order.Customer.Address.City`).
- **Integration test**: Error on circular import.
- **Integration test**: Error on delete customer with existing orders.