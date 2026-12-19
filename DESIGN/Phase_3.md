# Phase 3: SEND / ON — Message-Based Runtime Concurrency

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
│   └── main.go                  # Supervisor bootstrap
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
│   │   └── analyzer.go          # Cross-module validation: target modules exist, message names are valid
│   ├── persist/
│   │   └── persist.go           # No changes from Phase 2a
│   ├── runtime/                  # NEW package
│   │   ├── runtime.go           # Module struct: Name, Tables, Mailbox (chan Message), Handlers, Interpreter, Ctx, Cancel
│   │   ├── message.go           # Message struct: Sender, Receiver, Type, Payload, ID
│   │   └── supervisor.go        # Start/stop/monitor modules, restart on crash, graceful shutdown
│   ├── object/
│   │   └── object.go            # +TMessage type
│   └── interpreter/
│       └── interpreter.go       # SEND → enqueue message to target mailbox, ON handlers are dispatch targets
└── examples/
    ├── hello.tbs
    ├── crud.tbs
    └── multi-module.tbs         # Multiple modules, SEND/ON message chain
```

---

## Implementation Order

| Step | File | Description |
|------|------|-------------|
| 1 | `internal/token/token.go` | Add SEND, ON tokens |
| 2 | `internal/lexer/lexer.go` | Recognize `SEND`, `ON` keywords |
| 3 | `internal/ast/ast.go` | Add `SendStmt` (Target, MessageName, Value) and `OnHandler` (MessageName, Param, Body) nodes |
| 4 | `internal/parser/parser.go` | Add `parseSendStmt()`, `parseOnHandler()`. Module body can contain statements + on_handlers. |
| 5 | `internal/semantic/analyzer.go` | Cross-module validation: target module exists, message handlers are unique per module, parameter is valid identifier |
| 6 | `internal/runtime/message.go` | Message struct (Sender, Receiver, Type string, Payload Object, ID string). NewMessageID() generates UUID. |
| 7 | `internal/runtime/runtime.go` | Module struct: Name, Mailbox chan Message, Handlers map[string]OnHandler, Interpreter, Ctx, Cancel. Module.Run() event loop: select on mailbox or ctx.Done(). |
| 8 | `internal/runtime/supervisor.go` | Supervisor: starts all modules as goroutines, monitors via error channel, supports restart strategies, graceful shutdown via signal handling |
| 9 | `internal/interpreter/interpreter.go` | `SEND` evaluates args, looks up target module in registry, enqueues Message on target's mailbox. `ON` handlers are registered at startup. When a message arrives, the event loop dispatches to the matching handler. |
| 10 | `cmd/tbasic/main.go` | Bootstrap: parse all modules → create runtime.Module for each → start supervisor → wait for shutdown signal |
| 11 | `examples/multi-module.tbs` | Sales + Accounting modules communicating via SEND/ON |

---

## Module Event Loop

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

---

## Message Delivery Flow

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
| `permanent` | Module is always restarted on failure (default) |
| `temporary` | Module is not restarted on failure (expected to exit) |
| `transient` | Restarted only if exited abnormally |

- Exponential backoff: 100ms, 200ms, 400ms, ... max 5s, reset on success.

---

## Key Design Decisions

- **Synchronous SEND** — enqueues message and returns immediately (non-blocking). No reply-wait.
- **No built-in request/reply** — If a reply is needed, the receiver must explicitly `SEND` a response message.
- **Mailbox channels are buffered** — Default buffer size of 100.
- **FIFO per channel** — Messages from the same sender arrive in order. Cross-module timing is non-deterministic.
- **ON handlers run to completion** — A handler finishes before the next message is processed.
- **Global module registry** — `runtime.Registry` (sync.Map) maps module names to runtime.Module pointers.
- **No networking** — All modules run in the same process.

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

---

## Dependencies

- Go standard library only (concurrency via goroutines + channels).
- `modernc.org/sqlite` from Phase 2a.

---

## Testing Strategy

- **Unit tests**: SendStmt parsing, OnHandler parsing, semantic validation (missing target module, duplicate handler names).
- **Unit tests**: Message struct, mailbox enqueue/dequeue.
- **Unit tests**: Supervisor restart logic.
- **Integration test**: Multi-module `.tbs` file with SEND/ON message chain, verify output.
- **Integration test**: Module crash + supervisor restart, verify module recovers and continues processing.
- **Integration test**: Message routing across 3+ modules.