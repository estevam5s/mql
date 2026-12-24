package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
	"github.com/mql/mql/internal/executor"
)

func main() {
	ex := executor.New()
	
	l := lexer.New("FIND produtos")
	p := parser.New(l)
	program := p.ParseProgram()
	
	fmt.Printf("Errors: %v\n", p.Errors())
	fmt.Printf("Statements: %d\n", len(program.Statements))
	
	result := ex.Execute(program)
	fmt.Printf("Result: %+v\n", result)
}
