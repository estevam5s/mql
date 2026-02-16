# Arquitetura MQL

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
