# MQL — Modular Quantum Language

**Versão:** v0.2.0  
**Status:** Storage Engine Completo + Distributed Architecture  
**Licença:** Apache 2.0

---

<p align="center">
  <img src="https://img.shields.io/badge/MQL-v0.2.0-blue?style=for-the-badge" alt="MQL Version">
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/License-Apache%202.0-green?style=for-the-badge" alt="License">
</p>

---

## Índice

1. [O que é o MQL?](#o-que-é-o-mql)
2. [Características Principais](#características-principais)
3. [Instalação](#instalação)
4. [Quick Start](#quick-start)
5. [Linguagem MQL](#linguagem-mql)
   - [Comandos Básicos](#comandos-básicos)
   - [Tipos de Dados](#tipos-de-dados)
   - [Exemplos Práticos](#exemplos-práticos)
6. [Arquitetura](#arquitetura)
   - [Lexer e Parser](#lexer-e-parser)
   - [Executor](#executor)
   - [Motor de Armazenamento](#motor-de-armazenamento-lsm-tree)
7. [Sistema de Índices](#sistema-de-índices)
8. [Transações](#transações)
9. [Segurança](#segurança)
10. [Estrutura de Arquivos](#estrutura-de-arquivos)
11. [Roadmap](#roadmap)
12. [Contribuição](#contribuição)

---

## O que é o MQL?

MQL (Modular Quantum Language) é uma **linguagem de consulta e banco de dados NoSQL multi-model distribuído**, projetado para combinar:

- **Flexibilidade NoSQL** — Schema dinâmico, documentos aninhados, arrays
- **Legibilidade** — Sintaxe declarativa intuitiva e fácil de aprender
- **Performance** — Storage engine LSM-Tree com compactação automática
- **Resiliência** — Sistema de replicação e transações
- **Extensibilidade** — Sistema de plugins

> 💡 **Nota:** O MQL é um projeto em desenvolvimento ativo. A versão atual (v0.2.0) inclui um storage engine LSM-Tree completo com índices B-Tree e compactação automática.

---

## Características Principais

| Característica | Descrição |
|----------------|-----------|
| **Modelo de Dados** | Documentos JSON-like, collections, índices |
| **Linguagem** | Sintaxe própria, similar a SQL mas para NoSQL |
| **Storage** | LSM-Tree com WAL, MemTable, SSTables multi-level |
| **Índices** | B-Tree com suporte a índices únicos |
| **Cache** | Block Cache para otimização de reads |
| **Compaction** | Compactação automática em background |
| **Bloom Filters** | Otimização probabilistic para buscas |
| **Transações** | MVCC básico com timestamps |

---

## Instalação

### Pré-requisitos

- **Go 1.21+** — Para compilação
- **macOS ou Linux** — Sistema operacional
- **256MB RAM mínimo** — Para desenvolvimento

### Compilação

```bash
# Clone o repositório
git clone https://github.com/mql/mql.git
cd mql

# Compile o shell (CLI)
go build -o shell ./cmd/shell

# Compile o servidor
go build -o mqld ./cmd/mqld

# Compile o interpretador
go build -o mql ./cmd/mql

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

## Quick Start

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

### 6. Executar Múltiplos Comandos

```bash
./shell "INIT DATABASE ecommerce; USE ecommerce; CREATE COLLECTION clientes; CREATE COLLECTION pedidos; INSERT INTO clientes ({nome: 'João', email: 'joao@email.com'}); FIND clientes"
```

---

## Linguagem MQL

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

#### Exemplos de Tipos

```mql
-- String
INSERT INTO usuarios ({nome: 'João Silva'});

-- Número inteiro
INSERT INTO produtos ({quantidade: 50});

-- Número decimal
INSERT INTO produtos ({preco: 99.90});

-- Boolean
INSERT INTO produtos ({disponivel: true});

-- Null
INSERT INTO produtos ({desconto: null});

-- Array
INSERT INTO usuarios ({tags: ['admin', 'vip', 'ativo']});

-- Objeto aninhado
INSERT INTO usuarios ({endereco: {rua: 'Av. Paulista', cidade: 'São Paulo'}});
```

---

### Exemplos Práticos

#### Exemplo 1: Sistema de Produtos

```mql
INIT DATABASE loja;
USE loja;
CREATE COLLECTION produtos;

-- Inserir produtos
INSERT INTO produtos ({nome: 'Notebook Dell', preco: 4500, categoria: 'informatica', estoque: 10});
INSERT INTO produtos ({nome: 'Mouse Logitech', preco: 89, categoria: 'informatica', estoque: 50});
INSERT INTO produtos ({nome: 'Cadeira Gamer', preco: 899, categoria: 'moveis', estoque: 5});

-- Listar todos
FIND produtos;

-- Filtrar por categoria
FIND produtos WHERE categoria = 'informatica';

-- Filtrar por preço
FIND produtos WHERE preco > 100;

-- Atualizar estoque
UPDATE produtos SET ({estoque: 8}) WHERE nome = 'Notebook Dell';

-- Remover produto
DELETE FROM produtos WHERE estoque = 0;
```

#### Exemplo 2: Sistema de Cadastro

```mql
INIT DATABASE cadastro;
USE cadastro;
CREATE COLLECTION clientes;

-- Inserir clientes
INSERT INTO clientes ({nome: 'João Silva', email: 'joao@email.com', telefone: '11999999999', cidade: 'São Paulo'});
INSERT INTO clientes ({nome: 'Maria Santos', email: 'maria@email.com', telefone: '11888888888', cidade: 'Rio de Janeiro'});
INSERT INTO clientes ({nome: 'Pedro Costa', email: 'pedro@email.com', telefone: '11777777777', cidade: 'São Paulo'});

-- Buscar clientes de São Paulo
FIND clientes WHERE cidade = 'São Paulo';

-- Atualizar telefone
UPDATE clientes SET ({telefone: '11966666666'}) WHERE nome = 'João Silva';
```

#### Exemplo 3: Controle de Estoque

```mql
INIT DATABASE estoque;
USE estoque;
CREATE COLLECTION itens;

-- Inserção em massa
INSERT INTO itens ({codigo: 'A001', nome: 'Caneta', preco: 2.50, quantidade: 100});
INSERT INTO itens ({codigo: 'A002', nome: 'Caderno', preco: 15.00, quantidade: 50});
INSERT INTO itens ({codigo: 'A003', nome: 'Borracha', preco: 1.00, quantidade: 200});

-- Verificar estoque baixo
FIND itens WHERE quantidade < 20;

-- Atualizar após venda
UPDATE itens SET ({quantidade: 95}) WHERE codigo = 'A001';

-- Listar estoque atual
FIND itens;
```

---

## Arquitetura

### Visão Geral

```
┌─────────────────────────────────────────────────────────────┐
│                         CLI (shell)                          │
│                    (Interface de Comando)                    │
└─────────────────────────┬───────────────────────────────────┘
                          │
                    Parse & Execute
                          │
┌─────────────────────────▼───────────────────────────────────┐
│                      Executor                                │
│  (Interpretador de queries e gerenciador de collections)   │
├─────────────────────────────────────────────────────────────┤
│                   Storage Engine                             │
│  ┌─────────────┐  ┌─────────────┐  ┌────────────────────┐  │
│  │     WAL     │  │  MemTable   │  │   Leveled SSTable  │  │
│  │ (Append)    │  │  (SkipList) │  │  (Multi-Level)     │  │
│  └─────────────┘  └─────────────┘  └────────────────────┘  │
│                            │                                 │
│                    Compactação                               │
│                            │                                 │
│  ┌─────────────────────────▼────────────────────────────┐    │
│  │              Block Cache + Bloom Filters             │    │
│  └─────────────────────────────────────────────────────┘    │
├─────────────────────────────────────────────────────────────┤
│                     Index Manager                            │
│              (B-Tree Indexes com Unique Support)            │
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
- Statements: `INIT DATABASE`, `USE`, `CREATE COLLECTION`, `DROP COLLECTION`, `INSERT`, `FIND`, `UPDATE`, `DELETE`
- Expressions: Infix, Prefix, ObjectLiteral, ArrayLiteral
- Clauses: `WHERE`, `LIMIT`, `OFFSET`

---

### Executor

O executor (`internal/executor/executor.go`) é responsável por:

1. **Interpretar o AST** — Converte nós AST em operações
2. **Gerenciar collections** — Armazena documentos em memória
3. **Persistir dados** — Salva automaticamente em JSON
4. **Executar queries** — Processa INSERT, FIND, UPDATE, DELETE

---

### Motor de Armazenamento (LSM-Tree)

O MQL v0.2.0 implementa um storage engine LSM-Tree completo:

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
                          │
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

#### Características

- **WAL**: Append-only log para recuperação
- **MemTable**: SkipList com O(log n) complexidade
- **SSTable**: Arquivos sorted, imutáveis
- **Níveis**: Progressiva redução de níveis
- **Bloom Filter**: Evita leituras desnecessárias
- **Block Cache**: Cache LRU para dados frequentes
- **Compaction**: Automática a cada 60 segundos

---

## Sistema de Índices

O MQL implementa índices B-Tree para otimização de consultas:

### B-Tree Index (`internal/storage/index/btree.go`)

```go
type BTreeIndex struct {
    root       *btreeNode
    degree     int
    unique     bool
    field      string
    collection string
}
```

**Características:**
- Árvore balanceada
- O(log n) para busca, inserção e delete
- Suporte a índices únicos
- Range scans eficientes

### Index Manager (`internal/storage/index/manager.go`)

Gerencia múltiplos índices por collection:

```go
type IndexManager struct {
    indexes     map[string]map[string]*BTreeIndex  // collection -> field -> index
    collections map[string][]string
}
```

**Funcionalidades:**
- Criar/dropar índices
- Insert/delete indexado automático
- Busca por índice
- Range scans

---

## Transações

O MQL suporta transações com MVCC básico:

### MemTable com MVCC

```go
type MVCCEntry struct {
    Key        []byte
    Value      []byte
    Timestamp  int64    // Timestamp da versão
    TxnID      uint64   // ID da transação
    Deleted    bool     // Tombstone
}
```

### Comandos de Transação

```mql
BEGIN;

-- Operações...

COMMIT;
-- ou
ROLLBACK;
```

---

## Segurança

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

## Estrutura de Arquivos

```
data/
└── nome_do_banco/
    ├── config.json              # Configuração do banco
    ├── collections/
    │   └── nome_da_collection/
    │       └── data.json        # Documentos (JSON array)
    ├── wal/                    # Write-Ahead Log
    │   └── wal_*.log
    └── sst/                    # SSTable files
        └── sstable_L*.sst
```

### Exemplo de data.json

```json
[
  {
    "nome": "João Silva",
    "idade": 30,
    "email": "joao@email.com"
  },
  {
    "nome": "Maria Santos",
    "idade": 25,
    "email": "maria@email.com"
  }
]
```

---

## Roadmap

### v0.1.0 ✅ (15/02/2026)
- [x] Lexer com 80+ palavras reservadas
- [x] Parser com AST completo
- [x] REPL e CLI básico
- [x] Executor para queries
- [x] Storage engine básico
- [x] Sistema de autenticação e RBAC

### v0.2.0 ✅ (16/02/2026)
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
- [x] Bug fixes
  - [x] INIT DATABASE reconhecendo nome corretamente
  - [x] INSERT com objetos funcionando
  - [x] FIND retornando dados
  - [x] Persistência entre sessões

### v0.3.0
- [ ] Transações ACID completas
- [ ] MVCC com Snapshot Isolation
- [ ] Suporte a múltiplas transações concorrentes
- [ ] Write locks por documento

### v0.4.0
- [ ] Replicação Raft
- [ ] Cluster básico
- [ ] Leader election
- [ ] Log replication

### v0.5.0
- [ ] Cluster estável
- [ ] Otimizador de queries
- [ ] Particionamento de dados

### v1.0.0
- [ ] Cluster production-ready
- [ ] Plugins WASM
- [ ] Segurança enterprise
- [ ] Múltiplos storage engines

---

## Contribuição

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

## Links Úteis

- **Documentação Completa**: [docs/tutorial.md](docs/tutorial.md)
- **Changelog**: [CHANGELOG.md](CHANGELOG.md)
- **Documentos**: [docs/](docs/)

---

## Licença

Apache License 2.0 — See [LICENSE](LICENSE)

---

## Contato

- **GitHub**: https://github.com/mql/mql
- **Issues**: https://github.com/mql/mql/issues

---

<p align="center">
  <strong>MQL — Modular Quantum Language</strong><br>
  Banco de dados NoSQL moderno para aplicações contemporâneas
</p>
