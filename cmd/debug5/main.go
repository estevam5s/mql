package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
)

func main() {
	l := lexer.New("FIND produtos")
	p := parser.New(l)
	
	fmt.Printf("After New:\n")
	fmt.Printf("  curToken: Type=%q, Literal=%q\n", p.curToken.Type, p.curToken.Literal)
	fmt.Printf("  peekToken: Type=%q, Literal=%q\n", p.peekToken.Type, p.peekToken.Literal)
}
