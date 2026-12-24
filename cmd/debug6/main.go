package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
)

func main() {
	// Test 1: FIND produtos
	l1 := lexer.New("FIND produtos")
	p1 := parser.New(l1)
	prog1 := p1.ParseProgram()
	fmt.Printf("Test 1 - FIND produtos:\n")
	fmt.Printf("  Errors: %v\n", p1.Errors())
	fmt.Printf("  Statements: %d\n", len(prog1.Statements))
	
	// Test 2: USE gestao
	l2 := lexer.New("USE gestao")
	p2 := parser.New(l2)
	prog2 := p2.ParseProgram()
	fmt.Printf("\nTest 2 - USE gestao:\n")
	fmt.Printf("  Errors: %v\n", p2.Errors())
	fmt.Printf("  Statements: %d\n", len(prog2.Statements))
}
