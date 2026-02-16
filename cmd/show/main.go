package main

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
	"github.com/mql/mql/internal/executor"
)

func main() {
	ex := executor.New()
	
	commands := []string{
		"USE gestao_estoque",
		"FIND categorias",
		"FIND fornecedores",
		"FIND produtos",
		"FIND movimentacoes",
	}
	
	for _, cmd := range commands {
		fmt.Printf("\n>>> %s\n", cmd)
		l := lexer.New(cmd)
		p := parser.New(l)
		program := p.ParseProgram()
		
		if len(p.Errors()) > 0 {
			fmt.Printf("Erros: %v\n", p.Errors())
			continue
		}
		
		result := ex.Execute(program)
		if result.Message != "" {
			fmt.Printf("Msg: %s\n", result.Message)
		}
		if result.Error != nil {
			fmt.Printf("Error: %v\n", result.Error)
		}
		if result.Data != nil {
			fmt.Printf("Data: %+v\n", result.Data)
		}
	}
}
