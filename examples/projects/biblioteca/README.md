# Projeto Biblioteca - MQL

## Visão Geral

Sistema completo de gerenciamento de biblioteca desenvolvido em **MQL (Modular Quantum Language)**.

## Estrutura do Projeto

```
biblioteca/
├── 00_iniciar.mql      # Inicializar banco e coleções
├── 01_categorias.mql  # Inserir categorias
├── 02_editoras.mql    # Inserir editoras
├── 03_autores.mql      # Inserir autores
├── 04_livros.mql      # Inserir livros
├── 05_usuarios.mql    # Inserir usuários/leitores
├── 06_emprestimos.mql # Inserir empréstimos
├── 07_consultas.mql   # Consultas e relatórios
├── 08_operacoes.mql   # Operações CRUD
└── README.md          # Este arquivo
```

## Como Executar

```bash
# 1. Iniciar banco
./mql init biblioteca

# 2. Executar scripts
./shell2 "USE biblioteca; CREATE COLLECTION categorias"
./shell2 "USE biblioteca; CREATE COLLECTION editoras"
./shell2 "USE biblioteca; CREATE COLLECTION autores"
./shell2 "USE biblioteca; CREATE COLLECTION livros"
./shell2 "USE biblioteca; CREATE COLLECTION usuarios"
./shell2 "USE biblioteca; CREATE COLLECTION emprestimos"
```

## Dados do Projeto

### Categorias (8)
- Ficção
- Não-Ficção
- Ciências
- História
- Tecnologia
- Arte
- Infantil
- Didáticos

### Editoras (6)
- Companhia das Letras
- Editora Intrínseca
- Editora Saraiva
- Editora Atlas
- Editora Novatec
- Editora Pearson

### Autores (10)
- Machado de Assis
- Jorge Amado
- Clarice Lispector
- Paulo Coelho
- Stephen Hawking
- Isaac Asimov
- George Orwell
- Fernando Pessoa
- J.R.R. Tolkien
- Robert C. Martin

### Livros (25)
Diversos títulos incluindo:
- Dom Casmurro
- Memórias Póstumas de Brás Cubas
- Grande Sertão: Veredas
- O Alquimista
- 1984
- O Hobbit
- O Senhor dos Anéis
- Clean Code
- E muitos outros...

### Usuários/Leitores (10)
- 6 alunos
- 2 professores
- 2 funcionários

### Empréstimos (10)
- 6 ativos
- 4 devolvidos

## Comandos MQL

### Consultar livros
```mql
USE biblioteca;
FIND livros;
```

### Buscar por categoria
```mql
FIND livros WHERE categoria_nome = "Ficção";
```

### Ver empréstimos ativos
```mql
FIND emprestimos WHERE status = "ativo";
```

### Atualizar estoque
```mql
UPDATE livros SET { quantidade_disponivel: 5 } WHERE titulo = "Dom Casmurro";
```

---

**Data de criação**: Fevereiro 2026
**Versão**: MQL v0.1.0
