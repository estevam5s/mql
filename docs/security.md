# Seguranca MQL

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
