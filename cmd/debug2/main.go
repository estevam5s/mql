package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
)

func main() {
	l := lexer.New("FIND produtos")
	tokens := []string{}
	
	for {
		tok := l.NextToken()
		tokens = append(tokens, fmt.Sprintf("%v", tok.Type))
		if tok.Type == lexer.TOKEN_EOF {
			break
		}
		if len(tokens) > 20 {
			break
		}
	}
	
	fmt.Printf("Tokens: %v\n", tokens)
}
