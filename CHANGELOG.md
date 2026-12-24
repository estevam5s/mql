# Changelog - MQL (Modular Quantum Language)

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [0.2.0] - 2026-02-16

### Added
- **LSM-Tree Storage Engine Completo**
  - Implementação completa de MemTable com SkipList
  - Multi-level SSTable com compactação automática
  - Bloom Filters para otimização de reads
  - Block Cache para dados frequentemente acessados
  - Compactação em background automática

- **Sistema de Índices Otimizados**
  - Implementação de B-Tree para índices
  - Suporte a índices únicos
  - Index Manager para gerenciar múltiplos índices
  - Range scans eficientes
  - Busca indexada rápida

- **Melhorias no Storage Engine**
  - WAL (Write-Ahead Log) para durability
  - Flush automático da MemTable quando cheia
  - Estatísticas de storage (cache hits/misses, latência)
  - Níveis de SSTable para compactação eficiente

### Fixed
- Parser: INIT DATABASE agora reconhece corretamente o nome do banco
- Parser: INSERT com objetos `({...})` funcionando corretamente
- Executor: FIND agora retorna dados corretamente
- Executor: Persistência de dados funcionando entre sessões

---

## [0.1.0] - 2026-02-15

### Added
- Lexer com 80+ palavras reservadas
- Parser com AST completo
- REPL e CLI básico
- Executor para queries
- Storage engine básico (WAL, MemTable, SSTable)
- Sistema de autenticação e RBAC
- Sistema de plugins básico
- Comandos: INIT DATABASE, USE, CREATE/DROP COLLECTION, INSERT, FIND, UPDATE, DELETE
- Suporte a tipos: strings, números, booleanos, nulos, arrays, objetos aninhados

---

## Próximas Versões Planejadas

### v0.3.0
- Transações ACID completas
- MVCC com Snapshot Isolation
- Suporte a múltiplas transações concorrentes

### v0.4.0
- Replicação Raft
- Cluster básico
- Leader election

### v0.5.0
- Cluster estável
- Otimizador de queries avançado
- Particionamento de dados

### v1.0.0
- Cluster production-ready
- Plugins WASM
- Segurança enterprise
- Suporte a múltiplosstorage engines

---

## Notas de Instalação

### Compilando o MQL

```bash
# Compilar o shell
go build -o shell ./cmd/shell

# Compilar o servidor
go build -o mqld ./cmd/mqld
```

### Usando o Shell

```bash
# Criar banco de dados
./shell "INIT DATABASE meubanco"

# Usar banco
./shell "USE meubanco"

# Criar collection
./shell "USE meubanco; CREATE COLLECTION usuarios"

# Inserir dados
./shell "USE meubanco; INSERT INTO usuarios ({nome: 'João', idade: 30})"

# Buscar dados
./shell "USE meubanco; FIND usuarios"
```

### Estrutura de Dados

Os dados são armazenados em:
```
data/
└── nome_do_banco/
    ├── config.json
    ├── collections/
    │   └── nome_da_collection/
    │       └── data.json
    ├── wal/           # Write-Ahead Log
    └── sst/           # SSTable files
```

---

## Contribuindo

Para contribuir com o desenvolvimento do MQL:

1. Fork o repositório
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -m 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Crie um Pull Request
