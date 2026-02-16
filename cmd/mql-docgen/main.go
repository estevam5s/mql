package main

import (
	"fmt"
	"os"
	"path"
	"time"
)

func main() {
	docsDir := "docs"
	if len(os.Args) > 1 {
		docsDir = os.Args[1]
	}

	if err := os.MkdirAll(docsDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao criar diretorio: %v\n", err)
		os.Exit(1)
	}

	writeFile(path.Join(docsDir, "syntax.md"), syntaxDoc)
	writeFile(path.Join(docsDir, "commands.md"), commandsDoc)
	writeFile(path.Join(docsDir, "architecture.md"), architectureDoc)
	writeFile(path.Join(docsDir, "security.md"), securityDoc)
	writeFile(path.Join(docsDir, "types.md"), typesDoc)
	generateIndex(docsDir)
}

func writeFile(filepath, content string) {
	if err := os.WriteFile(filepath, []byte(content), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao escrever %s: %v\n", filepath, err)
		return
	}
	fmt.Printf("Gerado: %s\n", filepath)
}

func generateIndex(docsDir string) {
	index := fmt.Sprintf(`# Documentacao MQL

**Modular Quantum Language** - v0.1.0

Gerado em: %s

## Guias

- [Sintaxe](syntax.md)
- [Comandos](commands.md)
- [Arquitetura](architecture.md)
- [Seguranca](security.md)
- [Tipos](types.md)

## Quick Start

    # Iniciar servidor
    mqld start --port 7070 --data ./data

    # Iniciar CLI
    mql

    # Criar banco de dados
    INIT DATABASE minha_app;
    USE minha_app;

    # Criar colecao
    CREATE COLLECTION usuarios;

    # Inserir dados
    INSERT INTO usuarios { nome: "Joao", idade: 30 };
`, time.Now().Format("2006-01-02 15:04:05"))

	filepath := path.Join(docsDir, "README.md")
	writeFile(filepath, index)
}

var syntaxDoc = `# Sintaxe MQL

## Comandos Basicos

### Inicializacao de Banco de Dados

    INIT DATABASE nome_do_banco;
    USE nome_do_banco;

### Colecoes

    CREATE COLLECTION nome_da_colecao;
    DROP COLLECTION nome_da_colecao;

### Insercao

    INSERT INTO usuarios {
      id: uuid(),
      nome: "Joao",
      idade: 30,
      habilidades: ["go", "rust"]
    };

### Consulta

    FIND usuarios
    WHERE idade > 18
    SELECT nome, idade
    ORDER BY idade DESC
    LIMIT 10;

### Atualizacao

    UPDATE usuarios
    WHERE id = "123"
    SET { nome: "Maria" };

### Remocao

    DELETE FROM usuarios
    WHERE idade < 18;

### Transacoes

    BEGIN;
    COMMIT;
    ROLLBACK;

### Indices

    CREATE INDEX idx_usuarios_nome ON usuarios (nome) TYPE HASH;
    CREATE INDEX idx_usuarios_email ON usuarios (email) UNIQUE;
`

var commandsDoc = `# Comandos MQL

## Palavras Reservadas

### Core
INIT, DATABASE, COLLECTION, DOCUMENT, DROP, USE
CREATE, DELETE, UPDATE, INSERT, UPSERT, PATCH, MERGE
FIND, FILTER, WHERE, GROUP, AGGREGATE, PIPE, STREAM

### Armazenamento
INDEX, PRIMARY, UNIQUE, HASH, BTREE, INVERTED
SHARD, REBALANCE, ARCHIVE, FREEZE, UNFREEZE
SNAPSHOT, RESTORE, COMPACT, FLUSH, CACHE

### Transacoes
BEGIN, COMMIT, ROLLBACK, ABORT, LOCK, UNLOCK

### Seguranca
CREATE USER, GRANT, REVOKE, ROLE, SECURE, ENCRYPT

### Cluster
CLUSTER, NODE, JOIN, LEAVE, REPLICATE, SYNC, ASYNC

## Operadores

### Comparacao
=  - Atribuicao
== - Igual
!= - Diferente
<  - Menor que
>  - Maior que
<= - Menor ou igual
>= - Maior ou igual

### Logicos
AND, OR, NOT
IN, LIKE, REGEX

### Aritmeticos
+, -, *, /, %
`

var architectureDoc = `# Arquitetura MQL

## Visao Geral

MQL e uma linguagem e engine NoSQL multi-model distribuda.

## Componentes

### CLI (mql)
- REPL interativo
- Execucao de scripts
- Inicializacao de banco de dados

### Servidor (mqld)
- Protocolo binario TCP
- Engine de armazenamento
- Replicacao Raft

### Engine de Armazenamento

#### Write-Ahead Log (WAL)
- Persistencia de operacoes
- Recuperacao apos falha

#### MemTable
- Armazenamento em memoria
- Skip List para indexacao

#### SSTable
- Arquivos imutaveis
- Bloom filters
- Compactacao

### Transacoes
- MVCC (Multi-Version Concurrency Control)
- Snapshot Isolation
- Bloqueio otimista

### Replicacao
- Algoritmo Raft
- Eleicao de lider
- Replicacao de log
`

var securityDoc = `# Seguranca MQL

## Autenticacao

### Criacao de Usuario

    CREATE USER admin IDENTIFIED BY "senha123";

### Login

    AUTHENTICATE usuario WITH senha;

## Autorizacao (RBAC)

### Papeis (Roles)
- admin: Acesso total
- read: Apenas leitura
- write: Leitura e escrita
- delete: Remocao de dados

### Permissoes

    GRANT WRITE ON usuarios TO admin;
    GRANT READ ON produtos TO usuario;
    REVOKE DELETE ON vendas FROM usuario;

## Criptografia
- TLS para comunicacao
- Senhas hasheadas com SHA-256
- Tokens JWT
`

var typesDoc = `# Sistema de Tipos MQL

## Tipos Primitivos

| Tipo   | Descricao | Exemplo    |
|--------|-----------|------------|
| string | Texto     | "hello"    |
| int    | Inteiro   | 42         |
| float  | Decimal   | 3.14       |
| boolean| Logico    | true/false |
| null   | Nulo      | null       |

## Tipos Compostos

| Tipo   | Descricao    | Exemplo                  |
|--------|--------------|--------------------------|
| array  | Lista        | [1, 2, 3]              |
| object | Objeto       | {a: 1, b: 2}           |
| uuid   | Identificador| uuid()                  |
| timestamp| Data/Hora  | timestamp()              |
| binary | Dados binarios| binary("...")          |
| geo    | Coordenadas  | {lat: 0, lng: 0}       |
| vector | Embedding    | [0.1, 0.2, ...]        |

## Funcoes de Tipo

    TYPEOF campo
    ISNULL campo
    COALESCE(campo1, campo2)
    CAST(valor AS tipo)
`
