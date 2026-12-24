package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
)

func main() {
	l := lexer.New("FIND produtos")
	
	// Skip first two tokens
	l.NextToken() // FIND
	l.NextToken() // produtos
	
	// Get third token
	tok3 := l.NextToken()
	fmt.Printf("Token 3: Type=%q, Literal=%q\n", tok3.Type, tok3.Literal)
	
	// Get fourth token
	tok4 := l.NextToken()
	fmt.Printf("Token 4: Type=%q, Literal=%q\n", tok4.Type, tok4.Literal)
}
