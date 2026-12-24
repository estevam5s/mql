# Sintaxe MQL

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
