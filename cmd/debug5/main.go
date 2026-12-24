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
	fmt.Printf("  curToken: Type=%q, Literal=%q\n", p.GetCurToken().Type, p.GetCurToken().Literal)
	fmt.Printf("  peekToken: Type=%q, Literal=%q\n", p.GetPeekToken().Type, p.GetPeekToken().Literal)
}
