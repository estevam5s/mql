package main

import (
	"fmt"
	"github.com/mql/mql/internal/ast"
	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
)

func main() {
	// Test INSERT
	l := lexer.New("INSERT INTO categorias { nome: 'Teste' }")
	p := parser.New(l)
	prog := p.ParseProgram()
	
	fmt.Printf("Errors: %v\n", p.Errors())
	fmt.Printf("Statements: %d\n", len(prog.Statements))
	
	// Show all statements
	for i, stmt := range prog.Statements {
		fmt.Printf("Stmt %d: %T\n", i, stmt)
	}
	
	if len(prog.Statements) > 0 {
		if stmt, ok := prog.Statements[0].(*ast.InsertStatement); ok {
			fmt.Printf("Collection: %s\n", stmt.Collection.Value)
			fmt.Printf("Documents: %d\n", len(stmt.Documents))
			if len(stmt.Documents) > 0 {
				fmt.Printf("Doc props: %v\n", stmt.Documents[0].Properties)
			}
		}
	}
}
