package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
)

func main() {
	l := lexer.New("INSERT INTO categorias { nome: 'Teste' }")
	p := parser.New(l)
	prog := p.ParseProgram()
	
	fmt.Printf("Errors: %v\n", p.Errors())
	fmt.Printf("Statements: %d\n", len(prog.Statements))
}
