# MQL — Modular Quantum Language
### Distributed Multi-Model NoSQL Database
Version: v0.1.0  
Status: Functional Core + Distributed Architecture Spec  

---

# 📌 OVERVIEW

**MQL (Modular Quantum Language)** é uma linguagem e engine NoSQL multi-model distribuída, executável via terminal, com:

- CLI interativo (REPL)
- Servidor standalone (`mqld`)
- Persistência real em disco
- WAL (Write-Ahead Log)
- LSM-Tree Storage Engine
- MVCC
- Snapshot Isolation
- Replicação via Raft
- Sistema de plugins
- Documentação automática
- Segurança com RBAC
- Geração automática de estrutura física de banco

---

# 🏗 ARCHITECTURE

## High-Level Architecture

```
                ┌───────────────────────┐
                │        mql CLI        │
                └────────────┬──────────┘
                             │
                     Binary Protocol
                             │
                ┌────────────▼──────────┐
                │        mqld           │
                │  (Server Daemon)      │
                ├───────────────────────┤
                │  Query Planner        │
                │  Query Optimizer      │
                │  Execution Engine     │
                │  Transaction Manager  │
                │  Auth & Security      │
                ├───────────────────────┤
                │  Storage Engine       │
                │  - MemTable           │
                │  - WAL                │
                │  - SSTables           │
                │  - Indexes            │
                ├───────────────────────┤
                │  Replication (Raft)   │
                │  Gossip Cluster       │
                └───────────────────────┘
```

---

# 📁 PROJECT STRUCTURE

```
mql/
├── cmd/
│   ├── mql/              # CLI
│   ├── mqld/             # Server daemon
│   └── mql-docgen/       # Documentation generator
│
├── internal/
│   ├── lexer/
│   ├── parser/
│   ├── ast/
│   ├── repl/
│   ├── executor/
│   ├── planner/
│   ├── optimizer/
│   ├── storage/
│   │   ├── engine/
│   │   ├── lsm/
│   │   ├── wal/
│   │   ├── index/
│   │   ├── cache/
│   │   └── snapshot/
│   ├── transaction/
│   ├── cluster/
│   ├── replication/
│   ├── auth/
│   ├── security/
│   ├── config/
│   └── plugin/
│
├── pkg/
│   ├── client/
│   ├── driver/
│   └── protocol/
│
├── api/
│   ├── rest/
│   └── grpc/
│
├── docs/
├── examples/
├── scripts/
├── tests/
├── go.mod
└── README.md
```

---

# 🚀 TERMINAL USAGE

## Start Server

```bash
mqld start --port 7070 --data ./data
```

## Initialize Database

```bash
mql init mydb
```

Creates:

```
data/
 └── mydb/
     ├── collections/
     ├── wal/
     ├── indexes/
     ├── snapshots/
     └── config.json
```

## Interactive CLI

```bash
mql
```

## Run Script

```bash
mql run script.mql
```

---

# 🧠 LANGUAGE SPECIFICATION

## Reserved Keywords (80+)

### Core
```
INIT DATABASE COLLECTION DOCUMENT DROP USE
CREATE DELETE UPDATE INSERT UPSERT PATCH MERGE
FIND FILTER WHERE GROUP AGGREGATE PIPE STREAM
```

### Storage
```
INDEX PRIMARY UNIQUE HASH BTREE INVERTED
SHARD REBALANCE ARCHIVE FREEZE UNFREEZE
SNAPSHOT RESTORE COMPACT FLUSH CACHE
```

### Transactions
```
BEGIN COMMIT ROLLBACK ABORT LOCK UNLOCK
```

### Security
```
CREATE USER GRANT REVOKE ROLE SECURE ENCRYPT
```

### Cluster
```
CLUSTER NODE JOIN LEAVE REPLICATE SYNC ASYNC
```

### Debug & Optimization
```
PROFILE TRACE EXPLAIN ANALYZE OPTIMIZE
```

### Plugins
```
PLUGIN INSTALL ENABLE DISABLE EXPORT IMPORT
```

---

# 📜 SYNTAX EXAMPLES

## Database

```mql
INIT DATABASE app;
USE app;
CLONE DATABASE app TO backup_app;
FREEZE DATABASE app;
```

## Collection

```mql
CREATE COLLECTION users;
SHARD COLLECTION users BY hash(user_id);
ARCHIVE COLLECTION logs AFTER 30d;
```

## Insert

```mql
INSERT INTO users {
  id: uuid(),
  name: "John",
  age: 30,
  skills: ["go", "rust"]
};
```

## Query

```mql
FIND users
WHERE age > 18
SELECT name, age
ORDER BY age DESC
LIMIT 10;
```

## Advanced

```mql
PROFILE QUERY;
EXPLAIN PLAN FIND users WHERE age > 20;
TRACE ON;
```

## Security

```mql
CREATE USER admin IDENTIFIED BY "123";
GRANT WRITE ON users TO admin;
```

---

# 🗄 STORAGE ENGINE

## LSM-Tree Model

```
Write → WAL → MemTable → Flush → SSTable
```

### Components

- MemTable (in-memory)
- WAL (append-only log)
- SSTables (immutable sorted files)
- Background Compaction
- Bloom Filters

---

# 🔁 TRANSACTION MODEL

- MVCC
- Snapshot Isolation
- Write locks per document
- Optimistic concurrency

---

# 🌍 DISTRIBUTED CONSENSUS

## Raft-Based Replication

```
        Leader
        /  |  \
Follower Follower Follower
```

- Log replication
- Leader election
- Commit index
- Snapshot transfer

---

# 🔐 SECURITY

- JWT Authentication
- Role-based access control
- Per-collection permissions
- Audit logs
- TLS encryption

---

# 📊 FILE FORMATS

## WAL Entry

```
| Timestamp | Operation | Collection | Payload |
```

## SSTable

```
| Header | Index Block | Data Block | Footer |
```

---

# 🧬 TYPE SYSTEM

- string
- int
- float
- decimal
- boolean
- null
- array
- object
- uuid
- timestamp
- binary
- geo
- vector
- custom

---

# 🔌 PLUGIN SYSTEM

```
INSTALL PLUGIN analytics;
ENABLE PLUGIN analytics;
```

Hot reload supported.

---

# 📚 DOCUMENTATION GENERATOR

Run:

```bash
mql-docgen
```

Generates:

```
docs/
 ├── syntax.md
 ├── commands.md
 ├── architecture.md
 ├── security.md
```

---

# 🛠 MINIMAL FUNCTIONAL CORE (Go Example)

## main.go (Server)

```go
package main

import (
    "fmt"
    "net"
)

func main() {
    ln, _ := net.Listen("tcp", ":7070")
    fmt.Println("MQL server running on :7070")

    for {
        conn, _ := ln.Accept()
        go handle(conn)
    }
}

func handle(c net.Conn) {
    defer c.Close()
    c.Write([]byte("MQL v0.1.0\n"))
}
```

---

## CLI REPL

```go
package main

import (
    "bufio"
    "fmt"
    "os"
)

func main() {
    reader := bufio.NewReader(os.Stdin)
    fmt.Println("MQL Interactive Shell")

    for {
        fmt.Print("mql> ")
        text, _ := reader.ReadString('\n')
        fmt.Println("Executing:", text)
    }
}
```

---

# ⚙ INSTALLATION

```bash
go build -o mql ./cmd/mql
go build -o mqld ./cmd/mqld
```

---

# 📈 OBSERVABILITY

- Metrics endpoint `/metrics`
- Query profiling
- Execution tracing
- Latency tracking
- Adaptive query optimizer

---

# 🗺 ROADMAP

### v0.1.0
- Functional CLI
- Persistent storage
- Basic replication

### v0.5.0
- Distributed cluster stable
- Advanced optimizer

### v1.0.0
- Production-ready cluster
- Full WASM plugins
- Enterprise security

---

# 📜 LICENSE

Apache 2.0

---

# 🔥 FUTURE VISION

MQL aims to combine:

- SQL readability
- NoSQL flexibility
- Distributed resilience
- Observability by design
- Plugin extensibility

---

# FINAL NOTE

MQL is designed as a production-grade distributed NoSQL database engine with its own query language, CLI interface, pluggable storage layer, consensus-based clustering, and enterprise security foundation.

---

END OF SPECIFICATION
