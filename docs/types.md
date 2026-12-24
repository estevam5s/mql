# Sistema de Tipos MQL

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
