# Tutorial Completo do MQL (Modular Quantum Language)

Este documento apresenta um guia completo e passo a passo para utilizar o MQL, um banco de dados NoSQL distribuído com sua própria linguagem de consulta.

## Índice

1. [Introdução](#introdução)
2. [Instalação e Configuração](#instalação-e-configuração)
3. [Primeiros Passos](#primeiros-passos)
4. [Comandos Básicos](#comandos-básicos)
5. [Inserção de Dados](#inserção-de-dados)
6. [Consulta de Dados (FIND)](#consulta-de-dados-find)
7. [Atualização de Dados](#atualização-de-dados)
8. [Exclusão de Dados](#exclusão-de-dados)
9. [Índices](#índices)
10. [Persistência de Dados](#persistência-de-dados)
11. [Exemplos Práticos](#exemplos-práticos)
12. [Solução de Problemas](#solução-de-problemas)

---

## Introdução

O MQL (Modular Quantum Language) é um banco de dados NoSQL que oferece:

- **Linguagem de consulta própria** - Sintaxe simples e intuitiva
- **Modelo de documentos** - Dados armazenados como documentos JSON
- **Persistência** - Dados salvos em disco e sobrevolem entre sessões
- **Collections** - Agrupamento lógico de documentos similar a tabelas
- **Índices** - Suporte para otimização de consultas

---

## Instalação e Configuração

### Pré-requisitos

- Go 1.18 ou superior instalado
- Sistema operacional macOS ou Linux

### Compilação

Para compilar o MQL, execute:

```bash
go build -o mql ./cmd/mql
```

Isso criará o executável `mql` no diretório atual.

### Executável Pré-compilado

O MQL já possui um executável chamado `shell` que pode ser usado diretamente:

```bash
./shell "seu_comando_aqui"
```

---

## Primeiros Passos

### Estrutura de Diretórios

O MQL organiza os dados no diretório `data/`:

```
data/
├── nome_do_banco/
│   ├── config.json
│   └── collections/
│       ├── nome_da_collection/
│       │   └── data.json
│       └── outra_collection/
│           └── data.json
```

### Criando seu Primeiro Banco de Dados

Para criar um novo banco de dados:

```bash
./shell "INIT DATABASE meubanco"
```

**Saída:**
```
Database 'meubanco' inicializada
```

### Selecionando um Banco de Dados

Para usar um banco de dados específico:

```bash
./shell "USE meubanco"
```

**Saída:**
```
Usando database 'meubanco'
```

### Executando Múltiplos Comandos

Você pode encadear vários comandos usando ponto e vírgula (`;`):

```bash
./shell "INIT DATABASE meubanco; USE meubanco; CREATE COLLECTION usuarios"
```

**Saída:**
```
Database 'meubanco' inicializada
Usando database 'meubanco'
Collection 'usuarios' criada
```

---

## Comandos Básicos

### INIT DATABASE

Cria um novo banco de dados.

```bash
INIT DATABASE nome_do_banco
```

**Exemplo:**
```bash
./shell "INIT DATABASE loja"
```

---

### USE

Seleciona um banco de dados para uso.

```bash
USE nome_do_banco
```

**Exemplo:**
```bash
./shell "USE loja"
```

---

### CREATE COLLECTION

Cria uma nova collection (equivalente a uma tabela).

```bash
CREATE COLLECTION nome_da_collection
```

**Exemplo:**
```bash
./shell "USE loja; CREATE COLLECTION produtos"
```

---

### DROP COLLECTION

Remove uma collection existente.

```bash
DROP COLLECTION nome_da_collection
```

**Exemplo:**
```bash
./shell "USE loja; DROP COLLECTION produtos_antigos"
```

---

## Inserção de Dados

### INSERT INTO

O comando INSERT é usado para inserir documentos em uma collection.

**Sintaxe:**
```bash
INSERT INTO nome_da_collection ({campo1: valor1, campo2: valor2})
```

**Observação:** Use parênteses ao redor das chaves: `({...})`

### Inserindo um Documento Simples

```bash
./shell "USE loja; INSERT INTO produtos ({nome: 'Notebook', preco: 3500.00, quantidade: 10})"
```

**Saída:**
```
1 documento(s) inserido(s)
```

### Inserindo Diferentes Tipos de Dados

**Strings:**
```bash
./shell "USE loja; INSERT INTO produtos ({nome: 'Mouse', descricao: 'Mouse sem fio'})"
```

**Números inteiros:**
```bash
./shell "USE loja; INSERT INTO produtos ({quantidade: 50})"
```

**Números decimais:**
```bash
./shell "USE loja; INSERT INTO produtos ({preco: 99.90})"
```

**Booleanos:**
```bash
./shell "USE loja; INSERT INTO produtos ({disponivel: true})"
```

**Nulos:**
```bash
./shell "USE loja; INSERT INTO produtos ({desconto: null})"
```

**Arrays (listas):**
```bash
./shell "USE loja; INSERT INTO produtos ({cores: ['preto', 'branco', 'azul']})"
```

**Objetos aninhados:**
```bash
./shell "USE loja; INSERT INTO produtos ({especificacoes: {peso: '1kg', dimensao: '30x20x10'}}})"
```

### Inserindo Múltiplos Documentos

Cada comando INSERT insere um documento. Para inserir vários:

```bash
./shell "USE loja; INSERT INTO produtos ({nome: 'Teclado', preco: 150}); INSERT INTO produtos ({nome: 'Monitor', preco: 800})"
```

---

## Consulta de Dados (FIND)

### FIND Básico

Para recuperar todos os documentos de uma collection:

```bash
FIND nome_da_collection
```

**Exemplo:**
```bash
./shell "USE loja; FIND produtos"
```

**Saída:**
```
3 documento(s) encontrado(s)
[map[disponivel:true nome:Mouse] map[nome:Notebook preco:3500 quantidade:10] ...]
```

### FIND com Condição (WHERE)

Para filtrar documentos usando uma condição:

```bash
FIND nome_da_collection WHERE campo = valor
```

**Operadores disponíveis:**
- `=` - Igual a
- `!=` - Diferente de
- `>` - Maior que
- `<` - Menor que
- `>=` - Maior ou igual a
- `<=` - Menor ou igual a

**Exemplos:**

Filtrar por nome igual:
```bash
./shell "USE loja; FIND produtos WHERE nome = 'Notebook'"
```

Filtrar por preço maior que:
```bash
./shell "USE loja; FIND produtos WHERE preco > 500"
```

Filtrar por quantidade menor ou igual:
```bash
./shell "USE loja; FIND produtos WHERE quantidade <= 5"
```

Filtrar por disponibilidade:
```bash
./shell "USE loja; FIND produtos WHERE disponivel = true"
```

### FIND com LIMIT

Limita o número de resultados:

```bash
FIND nome_da_collection LIMIT numero
```

**Exemplo:**
```bash
./shell "USE loja; FIND produtos LIMIT 2"
```

### FIND com OFFSET

Pula um número específico de documentos:

```bash
FIND nome_da_collection OFFSET numero
```

**Exemplo (pula os 2 primeiros):**
```bash
./shell "USE loja; FIND produtos OFFSET 2"
```

### Combinando WHERE, LIMIT e OFFSET

```bash
./shell "USE loja; FIND produtos WHERE preco > 100 LIMIT 5 OFFSET 10"
```

---

## Atualização de Dados

### UPDATE Básico

O comando UPDATE modifica documentos existentes.

**Sintaxe:**
```bash
UPDATE nome_da_collection SET ({campo1: novo_valor1, campo2: novo_valor2})
```

**Exemplo - atualizar todos os documentos:**
```bash
./shell "USE loja; UPDATE produtos SET ({disponivel: false})"
```

### UPDATE com WHERE

Para atualizar apenas documentos específicos:

```bash
UPDATE nome_da_collection SET ({campo: valor}) WHERE campo_condicao = valor_condicao
```

**Exemplo:**
```bash
./shell "USE loja; UPDATE produtos SET ({preco: 3000}) WHERE nome = 'Notebook'"
```

**Saída:**
```
1 documento(s) atualizado(s)
```

### Atualizando Múltiplos Campos

```bash
./shell "USE loja; UPDATE produtos SET ({preco: 2800, quantidade: 15}) WHERE nome = 'Notebook'"
```

---

## Exclusão de Dados

### DELETE Básico

Remove documentos de uma collection.

**Sintaxe:**
```bash
DELETE FROM nome_da_collection
```

**Aviso:** Este comando sem WHERE removes TODOS os documentos!

```bash
./shell "USE loja; DELETE FROM produtos"
```

### DELETE com WHERE

Remove apenas documentos que atendem à condição:

```bash
DELETE FROM nome_da_collection WHERE campo = valor
```

**Exemplos:**

Remover por nome:
```bash
./shell "USE loja; DELETE FROM produtos WHERE nome = 'Mouse'"
```

Remover por condição numérica:
```bash
./shell "USE loja; DELETE FROM produtos WHERE quantidade = 0"
```

---

## Índices

### CREATE INDEX

Cria um índice para otimizar consultas em campos específicos.

**Sintaxe:**
```bash
CREATE INDEX nome_do_indice ON nome_da_collection (campo1, campo2)
```

**Exemplo:**
```bash
./shell "USE loja; CREATE INDEX idx_nome ON produtos (nome)"
```

**Saída:**
```
Índice 'idx_nome' criado na collection 'produtos'
```

### CREATE UNIQUE INDEX

Cria um índice único (não permite valores duplicados):

```bash
./shell "USE loja; CREATE UNIQUE INDEX idx_codigo ON produtos (codigo)"
```

---

## Persistência de Dados

O MQL salva automaticamente todos os dados em disco. Os dados persistem entre sessões.

### Onde os Dados são Salvos?

Os dados são armazenados em:
```
data/nome_do_banco/collections/nome_da_collection/data.json
```

**Exemplo:**
```
data/loja/collections/produtos/data.json
```

### Estrutura do Arquivo JSON

Os documentos são salvos em formato JSON array:

```json
[
  {
    "nome": "Notebook",
    "preco": 3500,
    "quantidade": 10
  },
  {
    "nome": "Mouse",
    "preco": 99.90,
    "quantidade": 50
  }
]
```

### Carregamento Automático

Ao usar `USE`, o MQL carrega automaticamente todos os dados do banco de dados:

```bash
# Sessão 1: Inserir dados
./shell "USE loja; INSERT INTO produtos ({nome: 'Tablet', preco: 1200})"

# Sessão 2: Dados já estão disponíveis
./shell "USE loja; FIND produtos"
```

---

## Exemplos Práticos

### Exemplo 1: Sistema de Gestão de Produtos

```bash
# Criar banco de dados
INIT DATABASE catalogo

# Criar collections
USE catalogo
CREATE COLLECTION produtos

# Inserir produtos
INSERT INTO produtos ({nome: 'Notebook Dell', preco: 4500, categoria: 'informática', estoque: 10})
INSERT INTO produtos ({nome: 'Mouse Logitech', preco: 89, categoria: 'informática', estoque: 50})
INSERT INTO produtos ({nome: 'Teclado Mecânico', preco: 299, categoria: 'informática', estoque: 25})
INSERT INTO produtos ({nome: 'Cadeira Gamer', preco: 899, categoria: 'móveis', estoque: 5})

# Consultar produtos de informática
FIND produtos WHERE categoria = 'informática'

# Consultar produtos com estoque baixo
FIND produtos WHERE estoque < 10

# Atualizar preço
UPDATE produtos SET ({preco: 4200}) WHERE nome = 'Notebook Dell'

# Remover produto fora de estoque
DELETE FROM produtos WHERE estoque = 0
```

### Exemplo 2: Sistema de Cadastro de Clientes

```bash
# Criar banco
INIT DATABASE vendas

# Criar collections
USE vendas
CREATE COLLECTION clientes

# Inserir clientes
INSERT INTO clientes ({nome: 'João Silva', email: 'joao@email.com', telefone: '11999999999', cidade: 'São Paulo'})
INSERT INTO clientes ({nome: 'Maria Santos', email: 'maria@email.com', telefone: '11988888888', cidade: 'Rio de Janeiro'})
INSERT INTO clientes ({nome: 'Pedro Costa', email: 'pedro@email.com', telefone: '11977777777', cidade: 'São Paulo'})

# Listar todos os clientes
FIND clientes

# Buscar cliente por cidade
FIND clientes WHERE cidade = 'São Paulo'

# Atualizar telefone
UPDATE clientes SET ({telefone: '11966666666'}) WHERE nome = 'João Silva'
```

### Exemplo 3: Controle de Estoque Completo

```bash
# Setup inicial
INIT DATABASE estoque
USE estoque
CREATE COLLECTION produtos

# Inserção em massa
INSERT INTO produtos ({codigo: 'P001', nome: 'Caneta', preco: 2.50, quantidade: 100})
INSERT INTO produtos ({codigo: 'P002', nome: 'Caderno', preco: 15.00, quantidade: 50})
INSERT INTO produtos ({codigo: 'P003', nome: 'Borracha', preco: 1.00, quantidade: 200})

# Verificar produtos com pouca quantidade
FIND produtos WHERE quantidade < 20

# Atualizar estoque após venda
UPDATE produtos SET ({quantidade: 95}) WHERE codigo = 'P001'

# Remover produto
DELETE FROM produtos WHERE codigo = 'P003'

# Listar estoque atual
FIND produtos
```

---

## Solução de Problemas

### Erro: "nenhuma database selecionada"

**Causa:** Você esqueceu de usar `USE` antes de executar operações.

**Solução:**
```bash
./shell "USE meubanco; CREATE COLLECTION usuarios"
```

### Erro: "expected { or ( after collection name"

**Causa:** Sintaxe incorreta no INSERT.

**Solução:** Use parênteses ao redor das chaves:
```bash
# Errado
INSERT INTO usuarios {nome: 'João'}

# Correto
INSERT INTO usuarios ({nome: 'João'})
```

### Dados não aparecem no FIND

**Causa:** O banco de dados não foi iniciado corretamente ou uso indevido do shell.

**Solução:** Use um único comando com ponto e vírgula:
```bash
./shell "USE banco; INSERT INTO usuarios ({nome: 'João'}); FIND usuarios"
```

### Banco de dados não persiste

**Causa:** Os dados são salvos por sessão. Cada execução do shell cria uma nova instância.

**Solução:** Use `USE` para carregar dados existentes ao iniciar uma nova sessão:
```bash
./shell "USE meubanco; FIND minha_collection"
```

### Erro: "expected DATABASE"

**Causa:** Sintaxe incorreta no INIT DATABASE.

**Solução:** Use:
```bash
INIT DATABASE nomedobanco
```

Não:
```bash
CREATE DATABASE nomedobanco  # Errado!
```

---

## Comandos Resumo

| Comando | Descrição |
|---------|-----------|
| `INIT DATABASE nome` | Cria um novo banco de dados |
| `USE nome` | Seleciona um banco de dados |
| `CREATE COLLECTION nome` | Cria uma nova collection |
| `DROP COLLECTION nome` | Remove uma collection |
| `INSERT INTO colecao ({...})` | Insere um documento |
| `FIND colecao` | Lista todos os documentos |
| `FIND colecao WHERE campo = valor` | Filtra documentos |
| `UPDATE colecao SET ({...})` | Atualiza documentos |
| `DELETE FROM colecao WHERE ...` | Remove documentos |
| `CREATE INDEX nome ON colecao (campo)` | Cria um índice |

---

## Próximos Passos

Agora que você aprendeu o básico do MQL, você pode:

1. **Explorar projetos de exemplo** - Veja a pasta `projects/` para exemplos práticos
2. **Implementar suas aplicações** - Use o MQL como backend para seus sistemas
3. **Contribuir para o desenvolvimento** - Adicione novas funcionalidades

Para mais informações, consulte os outros documentos em `/docs`.
