# Phase 2b: SEND/ON Message Passing + Mailbox Runtime + Supervisor

## Overview

Add message-based concurrency to TBasic. Modules communicate via `SEND`/`ON` message passing. Each module runs as a Go goroutine with a channel-based mailbox. A supervisor manages module lifecycle (start, stop, monitor, restart).

---

## New Syntax

```
program        = { module_decl } ;

module_decl    = "MODULE" ident { statement | on_handler } "END" ;

statement      = table_decl | assignment | if_stmt | return_stmt | list_stmt | send_stmt | expr_stmt ;

send_stmt      = "SEND" ident ident ;

on_handler     = "ON" ident ident statement_list "END" ;

statement_list = { statement } ;
```

A `.tbs` file can now declare multiple modules. Each module can have `ON` handlers that respond to messages.

Example:

```tbs
MODULE Sales

TABLE Customer
    Name TEXT
    Email TEXT
    Balance MONEY
END

ON OrderPlaced order
    c = Customer.GET(order.CustomerId)
    LIST c
    SEND Accounting InvoiceRequest order
END

END

MODULE Accounting

TABLE Invoice
    CustomerName TEXT
    Amount MONEY
END

ON InvoiceRequest order
    inv = Invoice.CREATE({CustomerName: order.CustomerName, Amount: order.Amount})
    inv.SAVE()
    SEND Sales InvoiceCreated inv
END

END
```

---

## Project Structure Changes

```
tbasic/
├── go.mod
├── cmd/tbasic/
│   └── main.go                  # Updated: supervisor bootstrap
├── internal/
│   ├── token/
│   │   └── token.go             # +SEND, ON keywords
│   ├── lexer/
│   │   └── lexer.go             # Recognize SEND, ON
│   ├── ast/
│   │   └── ast.go               # +SendStmt, OnHandler nodes
│   ├── parser/
│   │   └── parser.go            # +parseSendStmt(), +parseOnHandler()
│   ├── semantic/
│   │   └── analyzer.go          # Cross-module validation: message types, target modules exist
│   ├── persist/
│   │   └── persist.go           # No changes
│   ├── runtime/                  # EXPANDED package
│   │   ├── runtime.go           # Module struct: Name, Tables, Mailbox (chan Message), Handlers, Interpreter
│   │   ├── message.go           # Message struct: Sender, Receiver, Type, Payload, ID
│   │   └── supervisor.go        # NEW: start/stop/monitor modules, restart on crash
│   ├── object/
│   │   └── object.go            # +TMessage type (message value)
│   └── interpreter/
│       └── interpreter.go       # Module-aware: SEND enqueues message to target mailbox, ON handlers are callable
└── examples/
    ├── hello.tbs
    ├── crud.tbs
    └── multi-module.tbs         # NEW: multiple modules, sends messages
```

---

## Implementation Order (Phase 2b)

| Step | File | Description |
|------|------|-------------|
| 1 | `internal/token/token.go` | Add SEND, ON tokens |
| 2 | `internal/lexer/lexer.go` | Recognize `SEND`, `ON` keywords |
| 3 | `internal/ast/ast.go` | Add `SendStmt` (Target, MessageName, Value) and `OnHandler` (MessageName, Param, Body) nodes |
| 4 | `internal/parser/parser.go` | Add `parseSendStmt()`, `parseOnHandler()`. Module body can contain statements + on_handlers. |
| 5 | `internal/semantic/analyzer.go` | Cross-module validation: target module exists, message handlers are unique per module, message parameters are valid identifiers |
| 6 | `internal/runtime/message.go` | Message struct (Sender, Receiver, Type string, Payload Object, ID string). NewMessageID() generates UUID. |
| 7 | `internal/runtime/runtime.go` | Module struct: Name string, Mailbox chan Message, Tables TableStore, Handlers map[string]OnHandler, Interpreter, Ctx context.Context, Cancel. Module.Run() event loop: select on mailbox or ctx.Done(). |
| 8 | `internal/runtime/supervisor.go` | Supervisor struct: starts all modules as goroutines, monitors via error channel, supports restart strategies (one-for-one, one-for-all, temporary), graceful shutdown via signal handling. |
| 9 | `internal/interpreter/interpreter.go` | `SEND` evaluates to enqueue message on target module's mailbox. `ON` handlers are registered in the runtime.Module. When a message arrives, the module's event loop dispatches to the matching handler. Each handler runs in the module's interpreter context. |
| 10 | `cmd/tbasic/main.go` | Bootstrap: parse all modules → create runtime.Module for each → start supervisor → wait for shutdown signal |
| 11 | `examples/multi-module.tbs` | Example with Sales + Accounting modules communicating via SEND/ON |

---

## Runtime Architecture

```
tbasic run app.tbs
         |
         v
    Supervisor
         |
    +----+----+
    |         |
Module A  Module B
 goroutine  goroutine
    |         |
 mailbox    mailbox
    |         |
  tables    tables
    |         |
 handlers   handlers
```

### Module Event Loop

```
for {
    select {
    case msg := <-module.Mailbox:
        handler, ok := module.Handlers[msg.Type]
        if ok {
            env.Set(handler.Param, msg.Payload)
            module.Interpreter.Exec(handler.Body)
        }
    case <-module.Ctx.Done():
        return
    }
}
```

### Message Delivery

```
SEND Accounting InvoiceRequest order
  → Interpreter looks up "Accounting" module in runtime registry
  → Creates Message{Type: "InvoiceRequest", Payload: order, Sender: "Sales"}
  → Enqueues on Accounting.Mailbox channel
  → Accounting's event loop receives it, dispatches to ON InvoiceRequest handler
```

---

## Supervisor Restart Strategies

| Strategy | Behavior |
|----------|----------|
| `temporary` | Module is not restarted on failure (expected to exit) |
| `permanent` | Module is always restarted on failure |
| `transient` | Module is restarted only if it exited abnormally (non-zero) |

Default strategy: `permanent` for all modules.

---

## Key Design Decisions

- **Synchronous SEND** — `SEND` enqueues the message and returns immediately (non-blocking). The sender does not wait for a reply.
- **No built-in request/reply** — Modules communicate via fire-and-forget messages. If a reply is needed, the receiver must explicitly `SEND` a response message.
- **Mailbox channels are buffered** — Default buffer size of 100 to prevent slow producers from blocking.
- **No message ordering guarantees** — Messages are delivered in FIFO order per channel, but cross-module timing is non-deterministic.
- **ON handlers are not interruptible** — A handler runs to completion before the next message is processed.
- **Global module registry** — A `runtime.Registry` (sync.Map) maps module names to runtime.Module pointers for SEND lookup.
- **Supervisor restarts with exponential backoff** — 100ms, 200ms, 400ms, ... max 5s, reset on successful handling.

---

## Dependencies

- No new external dependencies (Go standard library only for concurrency).
- `modernc.org/sqlite` from Phase 2a.

---

## Testing Strategy

- **Unit tests**: SendStmt parsing, OnHandler parsing, semantic validation (missing target module, duplicate handler names).
- **Unit tests**: Message struct, mailbox enqueue/dequeue.
- **Unit tests**: Supervisor restart logic.
- **Integration test**: Multi-module `.tbs` file that sends a message chain, verify output is correct.
- **Integration test**: Module crash + supervisor restart, verify module recovers and continues processing.