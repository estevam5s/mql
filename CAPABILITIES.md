# MQL — O Que o MQL Pode Fazer?

**Modular Quantum Language** é um banco de dados NoSQL multi-model distribuído e production-ready, completo com transações ACID, cluster distribuído, segurança enterprise e múltiplos storage engines.

---

## Índice

1. [Banco de Dados NoSQL](#banco-de-dados-nosql)
2. [Linguagem de Consulta](#linguagem-de-consulta)
3. [Transações ACID](#transações-acid)
4. [Cluster Distribuído](#cluster-distribuído)
5. [Segurança Enterprise](#segurança-enterprise)
6. [Storage Engines](#storage-engines)
7. [Plugins e Funções](#plugins-e-funções)
8. [Otimização de Queries](#otimização-de-queries)
9. [Casos de Uso](#casos-de-uso)
10. [Quick Start](#quick-start)

---

## Banco de Dados NoSQL

O MQL oferece um modelo de dados flexível e poderoso:

### Características
- **Schema dinâmico** — Documentos JSON-like sem schema fixo
- **Collections** — Agrupamento logical de documentos
- **Índices** — B-Tree com suporte a índices únicos
- **Persistência** — Arquivos JSON com backup automático

### Exemplo de Documento
```json
{
  "id": 1,
  "nome": "João Silva",
  "email": "joao@email.com",
  "endereco": {
    "rua": "Av. Paulista",
    "cidade": "São Paulo",
    "cep": "01310-100"
  },
  "telefones": ["11999999999", "1133339999"],
  "ativo": true,
  "credito": 500.00
}
```

---

## Linguagem de Consulta

A linguagem MQL é intuitiva e semelhante a SQL, mas otimizada para NoSQL:

### Comandos Básicos

#### Bancos de Dados
```mql
-- Criar banco de dados
INIT DATABASE minha_loja;

-- Usar banco
USE minha_loja;

-- Listar bancos (futuro)
SHOW DATABASES;
```

#### Collections
```mql
-- Criar collection
CREATE COLLECTION produtos;

-- Criar collection com schema (futuro)
CREATE COLLECTION usuarios SCHEMA (
  nome: string,
  email: string,
  idade: integer
);

-- Remover collection
DROP COLLECTION produtos;
```

#### INSERT — Inserção
```mql
-- Inserir documento único
INSERT INTO produtos ({nome: 'Notebook', preco: 3500, categoria: 'eletronicos'});

-- Inserir múltiplos documentos
INSERT INTO produtos (
  {nome: 'Mouse', preco: 89, categoria: 'acessorios'},
  {nome: 'Teclado', preco: 199, categoria: 'acessorios'},
  {nome: 'Monitor', preco: 899, categoria: 'perifericos'}
);

-- Inserir com array
INSERT INTO usuarios ({nome: 'João', tags: ['admin', 'vip']});

-- Inserir com objeto aninhado
INSERT INTO pedidos (
  {id: 1, cliente: 'João', endereco: {rua: 'Av. Paulista', cidade: 'SP'}}
);
```

#### FIND — Consulta
```mql
-- Listar todos os documentos
FIND produtos;

-- Filtrar com WHERE
FIND produtos WHERE categoria = 'eletronicos';
FIND produtos WHERE preco > 500;
FIND usuarios WHERE idade >= 18 AND cidade = 'São Paulo';

-- Operadores
FIND produtos WHERE preco >= 100 AND preco <= 500;
FIND usuarios WHERE nome != 'Maria';
FIND produtos WHERE categoria IN ('eletronicos', 'acessorios');

-- Ordenação (futuro)
FIND produtos ORDER BY preco DESC;
FIND produtos ORDER BY nome ASC;

-- Limite e paginação
FIND produtos LIMIT 10;
FIND produtos OFFSET 20 LIMIT 10;

-- Projeção de campos (futuro)
FIND usuarios SELECT nome, email;
```

#### UPDATE — Atualização
```mql
-- Atualizar todos os documentos
UPDATE produtos SET ({estoque: 100});

-- Atualizar com filtro
UPDATE produtos SET ({preco: 2999}) WHERE nome = 'Notebook';
UPDATE usuarios SET ({ativo: false}) WHERE ultima_compra < '2024-01-01';
```

#### DELETE — Remoção
```mql
-- Remover com filtro
DELETE FROM produtos WHERE estoque = 0;
DELETE FROM usuarios WHERE ativo = false;

-- CUIDADO: Remove tudo
DELETE FROM logs;
```

#### Índices
```mql
-- Criar índice
CREATE INDEX idx_categoria ON produtos (categoria);

-- Criar índice único
CREATE UNIQUE INDEX idx_email ON usuarios (email);

-- Criar índice composto
CREATE INDEX idx_nome_cidade ON usuarios (nome, cidade);

-- Remover índice
DROP INDEX idx_categoria;
```

---

## Transações ACID

O MQL suporta transações completas com as propriedades ACID:

### Comandos de Transação
```mql
-- Iniciar transação
BEGIN;

-- Operações dentro da transação
INSERT INTO contas ({id: 1, saldo: 1000});
INSERT INTO contas ({id: 2, saldo: 500});
UPDATE contas SET ({saldo: 800}) WHERE id = 1;

-- Confirmar transação
COMMIT;

-- ou Reverter transação
ROLLBACK;
```

### Propriedades ACID

| Propriedade | Descrição |
|-------------|-----------|
| **Atomicidade** | Todas as operações passam ou nenhuma passa |
| **Consistência** | Isolamento de Snapshot garante dados consistentes |
| **Durabilidade** | Dados persistidos automaticamente no COMMIT |
| **Concorrência** | Múltiplas transações simultâneas |

### Recursos Avançados

- **MVCC** — Multiversion Concurrency Control
- **Snapshot Isolation** — Cada transação vê uma visão consistente
- **Write Locks** — Bloqueio de documentos para evitar conflitos
- **Rollback** — Reversão completa de operações

---

## Cluster Distribuído

O MQL implementa o algoritmo Raft para consensus e replicação:

### Comandos de Cluster
```mql
-- Iniciar cluster (nó único)
CLUSTER START node1 cluster1 8080 node1;

-- Iniciar cluster (múltiplos nós)
CLUSTER START node1 mycluster 8080 node1 node2 node3;

-- Verificar status
CLUSTER STATUS;

-- Adicionar nó
CLUSTER ADD node2 localhost:8081;

-- Remover nó
CLUSTER REMOVE node2;
```

### Arquitetura do Cluster

```
┌─────────────────────────────────────────┐
│              Cluster Raft                │
│                                          │
│  ┌─────────┐    ┌─────────┐    ┌───────┐│
│  │  Node 1 │◄──►│  Node 2 │◄──►│Node 3 ││
│  │ Leader  │    │ Follower│    │Follower││
│  └─────────┘    └─────────┘    └───────┘│
│       │                                  │
│       ▼                                  │
│  ┌─────────────────────────────┐        │
│  │    Log Replication          │        │
│  │  [1] CREATE │ [2] INSERT  │        │
│  └─────────────────────────────┘        │
└─────────────────────────────────────────┘
```

### Recursos

- **Leader Election** — Eleição automática quando não há líder
- **Log Replication** — Replicação síncrona de operações
- **Heartbeat** — Monitoramento de nós ativos
- **Quorum** — Decisões baseadas em maioria

---

## Segurança Enterprise

Sistema completo de autenticação e autorização:

### Autenticação
```go
// Criar usuário
security.CreateUser("admin", "senha123", "admin@email.com", []string{"admin"});

// Autenticar
user, err := security.Authenticate("admin", "senha123");
```

### Roles e Permissões

| Role | Permissões |
|------|-----------|
| **admin** | Todas as permissões |
| **writer** | read, write, execute |
| **reader** | read |
| **auditor** | read, audit |

### Políticas de Segurança
```go
// Criar política
security.CreatePolicy("default", []PolicyRule{
  {Effect: "allow", Principals: ["role:admin"], Resources: ["*"], Actions: ["*"]},
  {Effect: "allow", Principals: ["role:writer"], Resources: ["db:*"], Actions: ["read", "write"]},
}, "Política padrão");
```

### Auditoria
```go
// Registrar ação
security.Audit("INSERT", "usuarios", "usuarios", "teste_db", "success", "Novo usuário criado", "", 50);

// Consultar logs
logs := security.GetAuditLog(map[string]interface{}{
  "user": "admin",
  "action": "INSERT",
});
```

---

## Storage Engines

O MQL suporta múltiplos storage engines:

### 1. InMemoryDB
```go
engine, _ := factory.Create(MultiEngineMemory, nil)
// Armazenamento puramente em memória
// Ideal para cache e testes
```

**Características:**
- O(1) para leitura/escrita
- Persistência opcional
- Baixa latência

### 2. TieredDB
```go
engine, _ := factory.Create(MultiEngineRocksDB, map[string]interface{}{
  "num_levels": 3,
})
// Engine com múltiplos níveis (como RocksDB)
```

**Características:**
- MemTable + múltiplos níveis
- Compactação automática
- Ideal para produção

### 3. LSM-Tree
```go
// Engine completo com:
// - WAL (Write-Ahead Log)
// - MemTable (SkipList)
// - SSTable (multi-level)
// - Bloom Filters
// - Block Cache
```

**Características:**
- Alta performance de escrita
- Compactação em background
- Otimizado para workloads intensos

---

## Plugins e Funções

Sistema extensível de plugins:

### Funções Built-in

```mql
-- String
upper("hello")  -- "HELLO"
lower("HELLO")  -- "hello"
length("hello") -- 5

-- JSON
json_parse('{"a": 1}')    -- map[a:1]
json_stringify({a: 1})    -- '{"a":1}'

-- Encoding
base64_encode("hello") -- "aGVsbG8="
base64_decode("aGVsbG8=") -- "hello"
```

### Agregações

```mql
-- Estatísticas
sum([1, 2, 3, 4, 5])     -- 15
avg([1, 2, 3, 4, 5])      -- 3
min([1, 2, 3, 4, 5])      -- 1
max([1, 2, 3, 4, 5])      -- 5
count([1, 2, 3])           -- 3
```

### Sistema de Plugins Personalizados

```go
// Registrar função customizada
pm.RegisterBuiltIn("my_function", "1.0.0", func(ctx *PluginContext) (*PluginResult, error) {
    // Implementação
    return &PluginResult{Output: "result"}, nil
});

// Carregar plugin WASM
pm.LoadPlugin("./my_plugin.so");
```

---

## Otimização de Queries

O MQL inclui um otimizador de queries:

### Recursos

- **Index Selection** — Escolha automática do melhor índice
- **Cost Estimation** — Estimativa de custo por operação
- **Query Planning** — Plano de execução otimizado

### Exemplo de Plano

```
Plan for collection 'produtos':
  Operations: INDEX_SEEK -> FETCH
  Estimated Cost: 0.10
  Index Used: idx_categoria
  Optimizations:
    - Using index 'idx_categoria' on field 'categoria'
```

### Sharding

```go
// Configurar sharding
planner := NewDistributedPlanner(4) // 4 shards
planner.SetShardKey("categoria")

// O planner determina automaticamente
// em qual shard cada documento será armazenado
```

---

## Casos de Uso

O MQL é versátil e pode ser usado em diversos cenários:

### 1. E-commerce
```
- Catálogo de produtos
- Gestão de pedidos
- Cadastro de clientes
- Controle de estoque
- Histórico de transações
```

### 2. IoT e Sensors
```
- Dados de sensores em tempo real
- Alta velocidade de gravação
- Time-series data
- Agregações em janelas temporais
```

### 3. Cache Distribuído
```
- Armazenamento em memória
- Sessões de usuários
- Dados frequentemente acessados
- Rate limiting
```

### 4. Analytics
```
- Agregações complexas
- Queries ad-hoc
- Relatórios
- Data warehousing leve
```

### 5. Microservices
```
- Banco de dados leve
- Schema flexível
- Cluster distribuído
- Alta disponibilidade
```

### 6. Edge Computing
```
- Banco local em edge devices
- Replicação para cloud
- Baixo consumo de recursos
- Offline-first
```

---

## Quick Start

### Instalação

```bash
# Clone o repositório
git clone https://github.com/estevam5s/mql.git
cd mql

# Compile
go build -o shell ./cmd/shell
```

### Primeiros Passos

```bash
# Criar banco de dados
./shell "INIT DATABASE minha_loja"

# Criar collection
./shell "USE minha_loja; CREATE COLLECTION produtos"

# Inserir dados
./shell "USE minha_loja; INSERT INTO produtos ({nome: 'Notebook', preco: 3500, categoria: 'informatica'})"

# Consultar
./shell "USE minha_loja; FIND produtos"

# Filtrar
./shell "USE minha_loja; FIND produtos WHERE preco > 1000"
```

### Executar Exemplo Completo

```bash
# Sistema de cafeteria completo
bash examples/projects/cafeteria/run_cafeteria.sh
```

### Usar Transações

```bash
./shell "USE minha_loja; BEGIN; INSERT INTO vendas ({produto: 'Café', valor: 5}); COMMIT"
```

### Iniciar Cluster

```bash
./shell "CLUSTER START node1 mycluster 8080 node1"
./shell "CLUSTER STATUS"
```

---

## Comparação com Outros Bancos

| Característica | MQL | MongoDB | Redis | PostgreSQL |
|----------------|-----|---------|-------|------------|
| Modelo | Document | Document | Key-Value | Relational |
| Transactions | ACID | ACID* | ACID | ACID |
| Cluster | Raft | Replica Set | Sentinel | Streaming |
| Storage | LSM + Tiered | WiredTiger | Mem/Disk | B-Tree |
| Licença | Apache 2.0 | SSPL | BSD | PostgreSQL |

---

## Próximos Passos

### Em Desenvolvimento
- Interface REST API
- Interface GraphQL
- Ferramentas de administração
- Drivers para diversas linguagens

### Roadmap
- v1.1.0 — API REST/GraphQL
- v1.2.0 — More drivers (Python, Java, Node.js)
- v1.3.0 — Ferramentas de admin GUI
- v2.0.0 — Graph database support

---

## Conclusão

O **MQL** é um banco de dados NoSQL moderno e completo, ideal para:

✅ **Desenvolvedores** — API simples e intuitiva  
✅ ** startups** — Solução leve e escalável  
✅ **Empresas** — Segurança enterprise e alta disponibilidade  
✅ **Edge** — Cluster distribuído com baixo consumo  

É production-ready e pronto para uso em produção!

---

<p align="center">
  <strong>MQL — Modular Quantum Language</strong><br>
  Banco de dados NoSQL moderno e production-ready
</p>
```
