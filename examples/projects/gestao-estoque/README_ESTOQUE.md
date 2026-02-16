# Projeto: Gestão de Estoque - MQL

## Visão Geral

Este é um projeto completo de sistema de gestão de estoque desenvolvido em **MQL (Modular Quantum Language)**, uma linguagem de banco de dados NoSQL multi-model desenvolvida como parte deste projeto.

## Estrutura do Projeto

```
project/
├── README_ESTOQUE.md          # Este arquivo
├── init_estoque.mql          # Script completo de inicialização
├── movimentacoes.mql         # Script de movimentações
├── consultas.mql             # Consultas e relatórios
├── operacoes.mql             # Operações CRUD
├── menu.mql                   # Menu de opções
├── setup.mql                 # Script de configuração
├── 01_use.mql                - Comandos USE
├── 02_categorias.mql         - Inserção categorias
├── 03_fornecedores.mql        - Inserção fornecedores  
├── 04_produtos.mql           - Inserção produtos
├── 05_movimentacoes.mql      - Movimentações
└── 06_consultas.mql          - Consultas
```

## Bancos de Dados Criados

### gestao_estoque

Banco de dados principal com as seguintes coleções:

| Coleção | Descrição |
|---------|-----------|
| **categorias** | Classificação de produtos |
| **fornecedores** | Cadastro de fornecedores |
| **produtos** | Catálogo de produtos |
| **movimentacoes** | Histórico de entradas/saídas |

## Dados Iniciais

### Categorias (5)
1. Eletrônicos
2. Informática
3. Escritório
4. Móveis
5. Papelaria

### Fornecedores (3)
1. Tech Distribuidora Ltda - CNPJ: 12.345.678/0001-90
2. Office Brasil - CNPJ: 23.456.789/0001-01
3. Papel & Cia - CNPJ: 34.567.890/0001-12

### Produtos (10)

| Código | Nome | Preço Venda | Estoque |
|--------|------|--------------|---------|
| ELEC001 | Notebook Dell 15 | R$ 3.499,00 | 15 un |
| ELEC002 | Mouse Wireless Logitech | R$ 49,90 | 150 un |
| ELEC003 | Teclado Mecânico HyperX | R$ 299,00 | 25 un |
| ESCR001 | Cadeira Executiva | R$ 599,00 | 8 un |
| ESCR002 | Mesa Retangular 1.2m | R$ 299,00 | 12 un |
| ESCR003 | Monitor LED 24 pol | R$ 699,00 | 3 un |
| PAPEL001 | Resma Papel A4 | R$ 24,90 | 200 un |
| PAPEL002 | Caneta Kit 50 cores | R$ 45,00 | 80 un |
| PAPEL003 | Caderno 200 folhas | R$ 15,90 | 300 un |
| PAPEL004 | Grampeador 30 fl | R$ 24,90 | 45 un |

### Movimentações (8)
- 5 entradas (compras)
- 3 saídas (vendas)

## Como Executar

### 1. Criar banco de dados
```bash
./mql init gestao_estoque
```

### 2. Criar coleções (via shell)
```bash
./shell2 "USE gestao_estoque; CREATE COLLECTION categorias"
./shell2 "USE gestao_estoque; CREATE COLLECTION fornecedores"
./shell2 "USE gestao_estoque; CREATE COLLECTION produtos"
./shell2 "USE gestao_estoque; CREATE COLLECTION movimentacoes"
```

### 3. Consultar dados
```bash
./shell2 "USE gestao_estoque; FIND categorias"
./shell2 "USE gestao_estoque; FIND fornecedores"
./shell2 "USE gestao_estoque; FIND produtos"
```

## Exemplos de Comandos MQL

### Criar banco e coleções
```mql
INIT DATABASE minha_loja;
USE minha_loja;
CREATE COLLECTION produtos;
CREATE COLLECTION vendas;
```

### Buscar produtos
```mql
FIND produtos;
FIND produtos WHERE quantidade_estoque < 10;
```

### Atualizar estoque
```mql
UPDATE produtos SET { quantidade_estoque: 50 } WHERE codigo = "ELEC001";
```

## Arquitetura do Sistema

```
┌─────────────────────────────────────────────┐
│            MQL CLI / Shell                   │
│         (shell2, mql, run)                  │
└─────────────────┬───────────────────────────┘
                  │
┌─────────────────▼───────────────────────────┐
│         Storage Engine                       │
│    (WAL, MemTable, SSTable, LSM-Tree)      │
└─────────────────────────────────────────────┘
```

## Características do Banco MQL

- **Modelo de Dados**: Documentos JSON
- **Índices**: Hash, B-Tree, Inverted
- **Transações**: MVCC com Snapshot Isolation
- **Replicação**: Algoritmo Raft
- **Segurança**: JWT + RBAC

## Observações

O parser MQL está em desenvolvimento. Alguns comandos complexos (como INSERT com objetos) podem necessitar de ajustes. Os comandos básicos como USE, CREATE COLLECTION e FIND estão funcionando.

## Binários Disponíveis

- **mql** - CLI interativo
- **mqld** - Servidor daemon  
- **shell2** - Shell de teste com persistência em memória

---

**Data de criação**: Fevereiro 2026
**Versão**: MQL v0.1.0
