<div align="center">

<img src="docs/marca/logo.svg" alt="Logo: MQL" width="120" />

# MQL: linguagem de consulta e banco NoSQL em Go

**Um banco de documentos com linguagem própria, do lexer ao disco, escrito do zero em Go.**

Modular Quantum Language: servidor, shell interativo e API sobre um armazenamento LSM-Tree, com transações, índices, plugins e replicação com Raft. A sintaxe é declarativa: `CREATE COLLECTION`, `INSERT INTO`, `FIND`, `UPDATE`.

🔗 **Capacidades:** [CAPABILITIES.md](CAPABILITIES.md) · **Histórico:** [CHANGELOG.md](CHANGELOG.md) · **Documentação:** [docs/](docs/)

> 🤝 **Vai continuar o projeto (você ou outro agente/dev)?** O núcleo está em `internal/`. As pastas `cmd/debug*` são utilitários de depuração. Há um arquivo de teste automático só: antes de guardar dados importantes aqui, amplie os testes.

<br/>

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![LSM-Tree](https://img.shields.io/badge/LSM--Tree-0B2545?style=for-the-badge&logoColor=white)
![Raft](https://img.shields.io/badge/Raft-46B8A6?style=for-the-badge&logoColor=white)
![gRPC](https://img.shields.io/badge/gRPC-244C5A?style=for-the-badge&logoColor=white)
![Apache 2.0](https://img.shields.io/badge/Apache_2.0-D22128?style=for-the-badge&logo=apache&logoColor=white)

</div>

---

## 📑 Sumário

1. [O que é](#-o-que-é)
2. [É um SaaS ou Micro-SaaS?](#-é-um-saas-ou-micro-saas)
3. [Em números](#-em-números)
4. [Como funciona em 30 segundos](#-como-funciona-em-30-segundos)
5. [O que é o MQL?](#-o-que-é-o-mql)
6. [Características Principais](#-características-principais)
7. [Instalação](#-instalação)
8. [Quick Start](#-quick-start)
9. [Linguagem MQL](#-linguagem-mql)
10. [Arquitetura](#-arquitetura)
11. [Transações ACID](#-transações-acid)
12. [Cluster e Replicação](#-cluster-e-replicação)
13. [Segurança](#-segurança)
14. [Estrutura de Arquivos](#-estrutura-de-arquivos)
15. [Roadmap](#-roadmap)
16. [Exemplos de Projetos](#-exemplos-de-projetos)
17. [Contribuição](#-contribuição)
18. [Links Úteis](#-links-úteis)
19. [Contato](#-contato)
20. [Perguntas frequentes](#-perguntas-frequentes)
21. [Licença](#-licença)

---

## 🎯 O que é

MQL (Modular Quantum Language): linguagem de consulta e banco de dados NoSQL multi-modelo e distribuído, escrito em Go, com servidor (mqld), shell interativo, API, cluster, plugins e segurança enterprise.

---

## 🏷 É um SaaS ou Micro-SaaS?

Projeto de engenharia de banco de dados e linguagem. Não é um serviço contratável.

---

## 📊 Em números

| Item | Quantidade |
|---|---|
| Arquivos Go | 58 |
| Pacotes internos | 14 (ast, auth, cluster, config, executor, lexer, optimizer, parser, planner, plugin, repl, replication, security, storage, transaction) |
| Exemplos em `.mql` | 30 |
| Binários principais | `mqld` (servidor), `mql` (shell) e `mql-docgen` |
| Linhas de código | ~13 mil |

---

## ⚡ Como funciona em 30 segundos

1. Você escreve uma consulta MQL no shell (`mql`) ou manda pela API.
2. O lexer e o parser montam a AST; o planner e o optimizer escolhem o caminho e os índices.
3. O executor lê e grava no LSM-Tree dentro de uma transação ACID.
4. Em cluster, as escritas são replicadas com Raft entre os nós.

---

## 📌 O que é o MQL?

MQL (Modular Quantum Language) é uma **linguagem de consulta e banco de dados NoSQL multi-model distribuído**, projetado para combinar:

- **Flexibilidade NoSQL**: Schema dinâmico, documentos aninhados, arrays
- **Legibilidade**: Sintaxe declarativa intuitiva e fácil de aprender
- **Performance**: Storage engine LSM-Tree com compactação automática
- **Resiliência**: Sistema de replicação Raft e transações ACID
- **Extensibilidade**: Sistema de clusters distribuídos

> **Nota:** O MQL é um projeto em desenvolvimento ativo. A versão atual (v1.0.0) reúne cluster de alta disponibilidade, plugins extensíveis e segurança enterprise.

---

## 📌 Características Principais

| Característica | Descrição |
|----------------|-----------|
| **Modelo de Dados** | Documentos JSON-like, collections, índices |
| **Linguagem** | Sintaxe própria, similar a SQL mas para NoSQL |
| **Storage** | LSM-Tree com WAL, MemTable, SSTables multi-level |
| **Índices** | B-Tree com suporte a índices únicos |
| **Cache** | Block Cache para otimização de reads |
| **Compaction** | Compactação automática em background |
| **Bloom Filters** | Otimização probabilistic para buscas |
| **Transações** | ACID completo com MVCC e Snapshot Isolation |
| **Cluster** | Replicação Raft com Leader Election |
| **Concorrência** | Múltiplas transações simultâneas com locks |
| **Sharding** | Particionamento de dados com hash-based distribution |
| **Otimização** | Query optimizer com index selection e cost estimation |
| **Cluster HA** | Cluster production-ready com alta disponibilidade |
| **Plugins** | Sistema de plugins com funções, agregações e transformações |
| **Segurança** | RBAC avançado, auditoria completa, políticas de segurança |
| **Storage** | Múltiplos storage engines (In-Memory, Tiered) |

---

## 💻 Instalação

### Pré-requisitos

- **Go 1.21+**: Para compilação
- **macOS ou Linux**: Sistema operacional
- **256MB RAM mínimo**: Para desenvolvimento

### Compilação

```bash
# Clone o repositório
git clone https://github.com/mql/mql.git
cd mql

# Compile o shell (CLI)
go build -o shell ./cmd/shell

# Compile o servidor
go build -o mqld ./cmd/mqld

# Compile todos os binários
go build ./...
```

### Verificação

```bash
./shell "INIT DATABASE test; USE test; CREATE COLLECTION hello; INSERT INTO hello ({message: 'Hello MQL!'})"
```

**Output esperado:**
```
Database 'test' inicializada
Usando database 'test'
Collection 'hello' criada
1 documento(s) inserido(s)
```

---

## 💻 Quick Start

### 1. Criar um Banco de Dados

```bash
./shell "INIT DATABASE minha_loja"
```

### 2. Selecionar o Banco

```bash
./shell "USE minha_loja"
```

### 3. Criar Collections

```bash
./shell "USE minha_loja; CREATE COLLECTION produtos"
```

### 4. Inserir Dados

```bash
./shell "USE minha_loja; INSERT INTO produtos ({nome: 'Notebook', preco: 3500, categoria: 'eletronicos'})"
```

### 5. Consultar Dados

```bash
./shell "USE minha_loja; FIND produtos"
```

### 6. Usar Transações

```bash
./shell "USE minha_loja; BEGIN; INSERT INTO produtos ({nome: 'Mouse', preco: 50}); COMMIT"
```

### 7. Iniciar Cluster

```bash
./shell "CLUSTER START node1 cluster1 8080 node1"
./shell "CLUSTER STATUS"
```

---

## 📌 Linguagem MQL

### Comandos Básicos

#### Bancos de Dados

```mql
-- Criar banco de dados
INIT DATABASE nome_do_banco;

-- Usar banco de dados
USE nome_do_banco;
```

#### Collections

```mql
-- Criar collection
CREATE COLLECTION nome_da_collection;

-- Remover collection
DROP COLLECTION nome_da_collection;
```

#### Inserção (INSERT)

```mql
-- Sintaxe básica
INSERT INTO nome_da_collection ({campo1: valor1, campo2: valor2});

-- Exemplo completo
INSERT INTO usuarios ({nome: 'João Silva', idade: 30, email: 'joao@email.com'});
```

#### Consulta (FIND)

```mql
-- Listar todos os documentos
FIND nome_da_collection;

-- Com filtro WHERE
FIND nome_da_collection WHERE campo = valor;

-- Com operadores
FIND nome_da_collection WHERE idade > 18;
FIND nome_da_collection WHERE nome != 'Maria';
FIND nome_da_collection WHERE preco >= 100 AND preco <= 500;

-- Com limite
FIND nome_da_collection LIMIT 10;

-- Com offset (para paginação)
FIND nome_da_collection OFFSET 20 LIMIT 10;
```

#### Atualização (UPDATE)

```mql
-- Atualizar todos os documentos
UPDATE nome_da_collection SET ({campo: novo_valor});

-- Atualizar com filtro
UPDATE nome_da_collection SET ({campo: novo_valor}) WHERE id = 'abc123';
```

#### Remoção (DELETE)

```mql
-- Remover com filtro
DELETE FROM nome_da_collection WHERE campo = valor;

-- CUIDADO: Remove todos os documentos
DELETE FROM nome_da_collection;
```

#### Índices

```mql
-- Criar índice
CREATE INDEX nome_do_indice ON nome_da_collection (campo);

-- Criar índice único
CREATE UNIQUE INDEX idx_email ON usuarios (email);
```

---

### Tipos de Dados

O MQL suporta os seguintes tipos de dados:

| Tipo | Exemplo | Descrição |
|------|---------|-----------|
| **String** | `'João'`, `"Texto"` | Texto unicode |
| **Inteiro** | `25`, `1000` | Números inteiros |
| **Float** | `3.14`, `99.90` | Números decimais |
| **Boolean** | `true`, `false` | Valores lógicos |
| **Null** | `null` | Valor nulo |
| **Array** | `['a', 'b', 'c']` | Lista de valores |
| **Object** | `{chave: valor}` | Objeto aninhado |

---

### Transações

O MQL suporta transações ACID completas:

```mql
-- Iniciar transação
BEGIN;

-- Operações dentro da transação
INSERT INTO contas ({id: 1, saldo: 1000});
INSERT INTO contas ({id: 2, saldo: 500});
UPDATE contas SET ({saldo: 500}) WHERE id = 1;

-- Confirmar transação
COMMIT;

-- ou Reverter transação
ROLLBACK;
```

**Características:**
- Atomicidade: Todas as operações ou nenhuma
- Consistência: Isolamento de Snapshot
- Durabilidade: Persistência automática no commit
- Concorrência: Múltiplas transações simultâneas

---

### Cluster

O MQL suporta cluster distribuído com replicação Raft:

```mql
-- Iniciar cluster (nó único)
CLUSTER START node1 cluster1 8080 node1;

-- Verificar status do cluster
CLUSTER STATUS;

-- Adicionar nó ao cluster
CLUSTER ADD node2 localhost:8081;

-- Remover nó do cluster
CLUSTER REMOVE node2;
```

---

### Exemplos Práticos

#### Exemplo 1: Sistema de Produtos com Transações

```mql
INIT DATABASE loja;
USE loja;
CREATE COLLECTION produtos;

-- Inserir produtos
INSERT INTO produtos ({nome: 'Notebook Dell', preco: 4500, categoria: 'informatica', estoque: 10});
INSERT INTO produtos ({nome: 'Mouse Logitech', preco: 89, categoria: 'informatica', estoque: 50});

-- Transação: Atualizar estoque com atomicidade
BEGIN;
UPDATE produtos SET ({estoque: 9}) WHERE nome = 'Notebook Dell';
UPDATE produtos SET ({estoque: 49}) WHERE nome = 'Mouse Logitech';
COMMIT;

-- Listar todos
FIND produtos;
```

#### Exemplo 2: Sistema de Cadastro com Cluster

```mql
-- Iniciar cluster
CLUSTER START node1 mycluster 8080 node1;

-- Criar banco
INIT DATABASE cadastro;
USE cadastro;
CREATE COLLECTION clientes;

-- Inserir clientes
INSERT INTO clientes ({nome: 'João Silva', email: 'joao@email.com', telefone: '11999999999', cidade: 'São Paulo'});
INSERT INTO clientes ({nome: 'Maria Santos', email: 'maria@email.com', telefone: '11888888888', cidade: 'Rio de Janeiro'});

-- Verificar status
CLUSTER STATUS;
```

#### Exemplo 3: Controle de Estoque com Transações

```mql
INIT DATABASE estoque;
USE estoque;
CREATE COLLECTION itens;

-- Inserção em massa
INSERT INTO itens ({codigo: 'A001', nome: 'Caneta', preco: 2.50, quantidade: 100});
INSERT INTO itens ({codigo: 'A002', nome: 'Caderno', preco: 15.00, quantidade: 50});

-- Transação para venda
BEGIN;
UPDATE itens SET ({quantidade: 99}) WHERE codigo = 'A001';
COMMIT;

-- Verificar estoque
FIND itens WHERE quantidade < 20;
```

---

## 🧠 Arquitetura

### Visão Geral

```
┌─────────────────────────────────────────────────────────────┐
│                         CLI (shell)                          │
│                    (Interface de Comando)                   │
└─────────────────────────┬───────────────────────────────────┘
                          │
                    Parse & Execute
                          │
┌─────────────────────────▼───────────────────────────────────┐
│                      Executor                               │
│  (Interpretador de queries e gerenciador de collections)   │
├─────────────────────────────────────────────────────────────┤
│               Transaction Manager (ACID)                    │
│  ┌─────────────┐  ┌─────────────┐  ┌────────────────────┐ │
│  │   MVCC      │  │  Snapshot   │  │   Lock Manager     │ │
│  │  Manager    │  │   Manager   │  │  (Write Locks)    │ │
│  └─────────────┘  └─────────────┘  └────────────────────┘ │
├─────────────────────────────────────────────────────────────┤
│                   Storage Engine                            │
│  ┌─────────────┐  ┌─────────────┐  ┌────────────────────┐ │
│  │     WAL     │  │  MemTable   │  │   Leveled SSTable  │ │
│  │ (Append)    │  │  (SkipList) │  │  (Multi-Level)     │ │
│  └─────────────┘  └─────────────┘  └────────────────────┘ │
│                            │                                │
│                    Compactação                              │
│                            │                                │
│  ┌─────────────────────────▼────────────────────────────┐    │
│  │              Block Cache + Bloom Filters             │    │
│  └─────────────────────────────────────────────────────┘    │
├─────────────────────────────────────────────────────────────┤
│                     Index Manager                            │
│              (B-Tree Indexes com Unique Support)             │
├─────────────────────────────────────────────────────────────┤
│                     Cluster Manager                         │
│  ┌─────────────┐  ┌─────────────┐  ┌────────────────────┐ │
│  │    Raft     │  │   Leader    │  │   Log Replication  │ │
│  │  Consensus  │  │  Election   │  │                    │ │
│  └─────────────┘  └─────────────┘  └────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### Lexer e Parser

#### Lexer (`internal/lexer/lexer.go`)

O analisador léxico tokeniza o código MQL:
- **80+ palavras reservadas**
- Suporte a comentários (`//` e `/* */`)
- Strings com escape
- Números (int, float)

#### Parser (`internal/parser/parser.go`)

Parser descendente recursivo que:
- Constrói a Árvore de Sintaxe Abstrata (AST)
- Valida a sintaxe
- Fornece erros detalhados

#### AST (`internal/ast/ast.go`)

Nós suportados:
- Statements: `INIT DATABASE`, `USE`, `CREATE COLLECTION`, `DROP COLLECTION`, `INSERT`, `FIND`, `UPDATE`, `DELETE`, `BEGIN`, `COMMIT`, `ROLLBACK`, `CLUSTER`
- Expressions: Infix, Prefix, ObjectLiteral, ArrayLiteral
- Clauses: `WHERE`, `LIMIT`, `OFFSET`

---

### Executor

O executor (`internal/executor/executor.go`) é responsável por:

1. **Interpretar o AST**: Converte nós AST em operações
2. **Gerenciar transactions**: BEGIN, COMMIT, ROLLBACK
3. **Gerenciar collections**: Armazena documentos em memória
4. **Persistir dados**: Salva automaticamente em JSON
5. **Executar queries**: Processa INSERT, FIND, UPDATE, DELETE

---

### Motor de Armazenamento (LSM-Tree)

O MQL implementa um storage engine LSM-Tree completo:

```
┌─────────────────────────────────────────────────────────────┐
│                         Write                                │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│              WAL (Write-Ahead Log)                           │
│   │ Timestamp │ Operation │ Collection │ Key │ Value │ TxnID│
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                      MemTable                                │
│              Skip List em memória                            │
│          (O(log n) para inserção e busca)                   │
└─────────────────────────┬───────────────────────────────────┘
              (quando cheia)
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                   Leveled SSTable                            │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐              │
│  │Level 0 │ │Level 1 │ │Level 2 │ │Level N │              │
│  │(flush) │ │(merge) │ │(merge) │ │(merge) │              │
│  └────────┘ └────────┘ └────────┘ └────────┘              │
│                                                             │
│  + Bloom Filters para busca rápida                         │
│  + Block Cache para reads frequentes                        │
└─────────────────────────────────────────────────────────────┘
```

#### Componentes

| Componente | Arquivo | Descrição |
|------------|---------|-----------|
| **WAL** | `internal/storage/wal/wal.go` | Write-Ahead Log para durability |
| **MemTable** | `internal/storage/lsm/memtable.go` | SkipList em memória |
| **SSTable** | `internal/storage/lsm/sstable.go` | Arquivos imutáveis no disco |
| **Leveled SSTable** | `internal/storage/lsm/leveled.go` | SSTable multi-level |
| **Engine** | `internal/storage/engine/engine.go` | Coordenador de storage |
| **Engine (Leveled)** | `internal/storage/engine/leveled_engine.go` | Engine com levels |

---

## 📌 Transações ACID

### MVCC (Multiversion Concurrency Control)

O MQL implementa MVCC para controle de concorrência:

```go
type VersionedDocument struct {
    Value     map[string]interface{}
    Version   int64
    CreatedAt int64
    Deleted   bool
}
```

**Características:**
- Cada documento possui versão
- Leituras não bloqueiam escritas
- Escritas não bloqueiam leituras
- Snapshots consistentes por transação

### Snapshot Isolation

Cada transação recebe um snapshot do banco:

```go
type Snapshot struct {
    ID            uint64
    Data          map[string]interface{}
    Committed     bool
    CreatedAt     time.Time
    GlobalVersion uint64
}
```

**Características:**
- Transação vê dados committed no início
- Visualização consistente durante toda transação
- Write-skew detection
- Conflitos resolvidos no commit

### Write Locks

Sistema de locks para evitar conflitos:

```go
type LockManager struct {
    locks map[string]*Lock
}

type Lock struct {
    Holder    uint64
    Exclusive bool
    Count     int
}
```

**Características:**
- Locks exclusivos por documento
- Detecção de deadlock
- Timeout para operações longas
- Unlock automático no commit/rollback

---

## 📌 Cluster e Replicação

### Raft Consensus

O MQL implementa o algoritmo Raft para consenso distribuído:

```
┌─────────────────────────────────────────────────────────────┐
│                      Cluster Raft                            │
│                                                             │
│  ┌─────────┐     ┌─────────┐     ┌─────────┐              │
│  │  Node 1 │◄───►│  Node 2 │◄───►│  Node 3 │              │
│  │ Leader  │     │ Follower│     │ Follower│              │
│  └─────────┘     └─────────┘     └─────────┘              │
│       │                                                  │
│       ▼                                                  │
│  ┌─────────────────────────────────────────────────┐     │
│  │              Log Replication                     │     │
│  │  [1] CREATE │ [2] INSERT │ [3] UPDATE │ [4]... │     │
│  └─────────────────────────────────────────────────┘     │
└─────────────────────────────────────────────────────────────┘
```

### Leader Election

Eleição automática de líder:

- **Election Timeout**: 150-300ms aleatório
- **Term-based**: Cada eleição incrementa termo
- **Majority**: Líder precisa de maioria de votos

### Log Replication

Replicação de operações:

- **AppendEntries**: RPC para replicar logs
- **Heartbeats**: Mensagens periódicas do líder
- **Commit Index**: Coordenação de commit
- **Consistency Check**: Verificação de integridade

---

## 🔒 Segurança

### Autenticação (`internal/auth/auth.go`)

Sistema JWT com:
- Password hashing SHA-256
- Tokens com expiração
- Claims customizadas

### RBAC

Permissões granulares:
- **admin**: Todas as permissões
- **write**: find, select, insert, update, delete
- **read**: find, select

---

## 🧠 Estrutura de Arquivos

```
data/
└── nome_do_banco/
    ├── config.json              # Configuração do banco
    ├── collections/
    │   └── nome_da_collection/
    │       └── data.json        # Documentos (JSON array)
    ├── wal/                    # Write-Ahead Log
    │   └── wal_*.log
    ├── sst/                    # SSTable files
    │   └── sstable_L*.sst
    └── raft/                   # Raft logs
        ├── raft.log
        └── state.json
```

---

## 🔭 Roadmap

### v0.1.0  (15/02/2026)
- [x] Lexer com 80+ palavras reservadas
- [x] Parser com AST completo
- [x] REPL e CLI básico
- [x] Executor para queries
- [x] Storage engine básico
- [x] Sistema de autenticação e RBAC

### v0.2.0  (16/02/2026)
- [x] **LSM-Tree Storage Completo**
  - [x] MemTable com SkipList
  - [x] Multi-level SSTable
  - [x] Bloom Filters
  - [x] Block Cache
  - [x] Compactação automática
- [x] **Índices Otimizados**
  - [x] Implementação B-Tree
  - [x] Suporte a índices únicos
  - [x] Index Manager

### v0.3.0  (16/02/2026)
- [x] **Transações ACID completas**
  - [x] BEGIN/COMMIT/ROLLBACK
  - [x] Persistência automática no commit
- [x] **MVCC com Snapshot Isolation**
  - [x] Snapshot por transação
  - [x] Versionamento de documentos
  - [x] Global version counter
- [x] **Suporte a múltiplas transações concorrentes**
  - [x] Multiple readers simultâneos
  - [x] Write set tracking
- [x] **Write locks por documento**
  - [x] LockManager com locks exclusivos
  - [x] Prevenção de write-write conflicts

### v0.4.0  (16/02/2026)
- [x] **Replicação Raft**
  - [x] Implementação completa do algoritmo Raft
  - [x] Log de replicação persistente
  - [x] Term-based consistency
- [x] **Cluster básico**
  - [x] ClusterManager para gerenciar nós
  - [x] HTTP transport para comunicação
  - [x] Membership tracking
- [x] **Leader Election**
  - [x] Eleição automática quando sem líder
  - [x] Random election timeout
  - [x] Vote request/response
- [x] **Log Replication**
  - [x] AppendEntries para replicar logs
  - [x] Heartbeat do líder
  - [x] Commit index tracking

### v0.5.0  (16/02/2026)
- [x] **Otimizador de Queries**
  - [x] QueryPlanner com análise de custo
  - [x] Index tracking e seleção automática
  - [x] Estimativa de custo por operação
  - [x] Plano de execução otimizado
- [x] **Particionamento de Dados (Sharding)**
  - [x] ShardPlanner com hash-based distribution
  - [x] Shard key configuration
  - [x] Replicação entre shards
  - [x] Rebalanceamento automático
- [x] **Cluster Estável**
  - [x] Failover automático
  - [x] Health checks
  - [x] Membership dinâmico

### v0.5.0  (16/02/2026)
- [x] **Otimizador de Queries**
  - [x] QueryPlanner com análise de custo
  - [x] Index tracking e seleção automática
  - [x] Estimativa de custo por operação
  - [x] Plano de execução otimizado
- [x] **Particionamento de Dados (Sharding)**
  - [x] ShardPlanner com hash-based distribution
  - [x] Shard key configuration
  - [x] Replicação entre shards
  - [x] Rebalanceamento automático
- [x] **Cluster Estável**
  - [x] Failover automático
  - [x] Health checks
  - [x] Membership dinâmico

### v1.0.0  (16/02/2026)
- [x] **Cluster Production-Ready**
  - [x] ClusterManagerV2 com alta disponibilidade
  - [x] Health monitoring contínuo
  - [x] Métricas de cluster
  - [x] Quorum e fail-safe
- [x] **Plugins System**
  - [x] PluginManager com carregamento dinâmico
  - [x] Funções built-in (upper, lower, length, json)
  - [x] Agregações (sum, avg, min, max, count)
  - [x] Transformações (base64 encode/decode)
  - [x] Sistema de registry para descoberta
- [x] **Enterprise Security**
  - [x] Sistema avançado de roles e permissões
  - [x] Autenticação com salt e hash
  - [x] Gerenciamento de sessões
  - [x] Políticas de segurança (allow/deny)
  - [x] Sistema de auditoria completo
- [x] **Múltiplos Storage Engines**
  - [x] InMemoryDB - Engine puramente em memória
  - [x] TieredDB - Engine com múltiplos níveis (como RocksDB)
  - [x] Factory para criação de engines

---

## 📝 Exemplos de Projetos

O MQL inclui vários exemplos práticos:

### Exemplos de Scripts

| Projeto | Descrição | Local |
|---------|-----------|-------|
| **Faculdade** | Sistema de gestão universitária | `examples/scripts/faculdade/` |
| **Restaurante** | Controle de pedidos | `examples/scripts/restaurante/` |
| **Notas** | Registro de notas escolares | `examples/scripts/notas/` |
| **Formulário** | Sistema de formulários | `examples/scripts/formulario/` |
| **Loja** | Catálogo de produtos | `examples/scripts/loja/` |

### Projetos Completos

| Projeto | Descrição | Local |
|---------|-----------|-------|
| **Cafeteria** | Sistema completo de cafeteria | `examples/projects/cafeteria/` |

#### Executar Exemplo da Cafeteria

```bash
bash examples/projects/cafeteria/run_cafeteria.sh
```

---

## 🤝 Contribuição

### Como Contribuir

1. **Fork** o repositório
2. **Clone** localmente: `git clone https://github.com/mql/mql.git`
3. **Crie** uma branch: `git checkout -b feature/nova-feature`
4. **Commit** suas mudanças: `git commit -m 'feat: adiciona nova feature'`
5. **Push** para a branch: `git push origin feature/nova-feature`
6. **Abra** um Pull Request

### Padrões de Código

- Use `go fmt` para formatar
- Use `go vet` para verificar erros
- Adicione testes para novas funcionalidades
- Documente novas features

### Commits

Siga o padrão Conventional Commits:

```
feat: adicionar novo índice
fix: corrigir bug no parser
docs: atualizar documentação
refactor: melhorar performance
test: adicionar testes
```

---

## 📌 Links Úteis

- **Documentação Completa**: [docs/tutorial.md](docs/tutorial.md)
- **Changelog**: [CHANGELOG.md](CHANGELOG.md)
- **Documentos**: [docs/](docs/)

---

## 📌 Contato

- **GitHub**: https://github.com/mql/mql
- **Issues**: https://github.com/mql/mql/issues

---

<p align="center">
  <strong>MQL, Modular Quantum Language</strong><br>
  Banco de dados NoSQL moderno com transações ACID e cluster distribuído
</p>

---

## ❓ Perguntas frequentes

**Tem relação com computação quântica?**
Não. "Quantum" é só o nome do projeto.

**Posso trocar meu MongoDB por ele?**
Não é o recomendado hoje. Use para estudo e testes até haver mais cobertura de testes.

**Por onde começo a ler o código?**
Siga a ordem de uma consulta: `lexer`, `parser`, `planner`, `optimizer`, `executor` e `storage`.

---

## 📄 Licença

Apache 2.0, conforme declarado pelo autor. O arquivo `LICENSE` ainda não foi incluído no repositório.

---

<div align="center">

Feito por [Estevam Souza](https://www.estevamsouza.com.br)

</div>
