package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
)

func main() {
	l := lexer.New("INSERT INTO categorias { nome: 'Teste' }")
	
	count := 0
	for {
		tok := l.NextToken()
		fmt.Printf("%d: Type=%q, Literal=%q\n", count, tok.Type, tok.Literal)
		count++
		if tok.Type == lexer.TOKEN_EOF || count > 20 {
			break
		}
	}
}
