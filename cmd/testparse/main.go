package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
)

func main() {
	// Simple test - INSERT
	input := "INSERT INTO categorias { nome: 'Teste' }"
	
	l := lexer.New(input)
	p := parser.New(l)
	prog := p.ParseProgram()
	
	if len(p.Errors()) > 0 {
		fmt.Printf("Errors: %v\n", p.Errors())
		return
	}
	
	fmt.Printf("Statements: %d\n", len(prog.Statements))
	for i, stmt := range prog.Statements {
		fmt.Printf("Stmt %d: %T\n", i, stmt)
	}
}
