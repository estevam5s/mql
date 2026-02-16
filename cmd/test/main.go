package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
	"github.com/mql/mql/internal/executor"
)

func main() {
	ex := executor.New()
	
	tests := []string{
		"USE gestao_estoque",
		"CREATE COLLECTION categorias",
		"CREATE COLLECTION fornecedores",
		"CREATE COLLECTION produtos",
		"CREATE COLLECTION movimentacoes",
	}
	
	for _, test := range tests {
		fmt.Printf("Executando: %s\n", test)
		l := lexer.New(test)
		p := parser.New(l)
		program := p.ParseProgram()
		
		if len(p.Errors()) > 0 {
			fmt.Printf("  Erros: %v\n", p.Errors())
			continue
		}
		
		result := ex.Execute(program)
		if result.Message != "" {
			fmt.Printf("  Result: %s\n", result.Message)
		}
		if result.Error != nil {
			fmt.Printf("  Error: %v\n", result.Error)
		}
	}
}
