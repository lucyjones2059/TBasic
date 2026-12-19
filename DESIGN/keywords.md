# TBasic Keywords

| Keyword | Phase | Description |
|---------|-------|-------------|
| `TABLE` | 1 | Declare a table schema |
| `AS` | — | Aliasing / type casting (not yet planned) |
| `MANY` | 4 | One-to-many relationship field |
| `END` | 1 | Close a block (`TABLE ... END`, `IF ... END`, etc.) |
| `RECORD` | — | Named record type definition (not yet planned) |
| `{ }` | 1 | Record literal: `{Name: "Alice", Age: 30}` |
| `[ ]` | — | List/array literal syntax (not yet planned) |
| `FIND` | — | Query/search records (not yet planned) |
| `SAVE` | 1 | Insert or update a record |
| `DELETE` | 1 | Delete a record |
| `LIST` | 1 | Display tabular data |
| `PRINT` | — | Simple text output (not yet planned) |
| `INPUT` | — | User input from console (not yet planned) |
| `IF` | 1 | Conditional branch |
| `ELSE` | 1 | Alternative branch in IF |
| `FOR` | — | Loop construct (not yet planned) |
| `FUNC` | — | Function/routine definition (not yet planned) |
| `RETURN` | 1 | Return a value from a function |
| `IMPORT` | 4 | Import another `.tbs` module file |
| `MODULE` | 2a | Declare a module |
| `MODULEON` | — | Combined module + ON handler? (not yet planned) |
| `ON` | 3 | Message handler: `ON MessageName param ... END` |
| `SEND` | 3 | Send a message to another module |
| `START` | — | Module entry point / init block (not yet planned) |
| `SCHEDULE` | — | Scheduled/cron job (not yet planned) |
| `TRY` | — | Begin error handling block (not yet planned) |
| `CATCH` | — | Handle error from TRY block (not yet planned) |

## Data Types

| Type | Phase | Description |
|------|-------|-------------|
| `TEXT` | 1 | UTF-8 string |
| `INTEGER` | 1 | 64-bit signed integer |
| `NUMBER` | 1 | 64-bit float |
| `MONEY` | 1 | Fixed-point currency (int64 cents) |
| `BOOLEAN` | 1 | true / false |

## Coverage Summary

| Phase | Keywords Introduced |
|-------|-------------------|
| **Phase 1** | `TABLE`, `END`, `{ }`, `SAVE`, `DELETE`, `LIST`, `IF`, `ELSE`, `RETURN` |
| **Phase 2a** | `MODULE` |
| **Phase 3** | `ON`, `SEND` |
| **Phase 4** | `MANY`, `IMPORT` |
| **Not yet planned** | `AS`, `RECORD`, `[ ]`, `FIND`, `PRINT`, `INPUT`, `FOR`, `FUNC`, `MODULEON`, `START`, `SCHEDULE`, `TRY`, `CATCH` |