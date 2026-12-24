package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
)

func main() {
	l := lexer.New("INSERT INTO categorias { nome: 'Teste' }")
	
	for {
		tok := l.NextToken()
		fmt.Printf("Token: Type=%q, Literal=%q\n", tok.Type, tok.Literal)
		if tok.Type == lexer.TOKEN_EOF {
			break
		}
	}
}
