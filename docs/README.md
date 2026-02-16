# Documentacao MQL

**Modular Quantum Language** - v0.1.0

Gerado em: 2026-02-15 22:09:51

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
