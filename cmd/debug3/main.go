package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
)

func main() {
	l := lexer.New("FIND produtos")
	
	// First token
	tok1 := l.NextToken()
	fmt.Printf("Token 1: Type=%v, Literal=%v\n", tok1.Type, tok1.Literal)
	
	// Second token
	tok2 := l.NextToken()
	fmt.Printf("Token 2: Type=%v, Literal=%v\n", tok2.Type, tok2.Literal)
	
	// Third token
	tok3 := l.NextToken()
	fmt.Printf("Token 3: Type=%v, Literal=%v\n", tok3.Type, tok3.Literal)
	
	// Fourth token
	tok4 := l.NextToken()
	fmt.Printf("Token 4: Type=%v, Literal=%v\n", tok4.Type, tok4.Literal)
}
