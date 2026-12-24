package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
	"github.com/mql/mql/internal/executor"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: run <arquivo.mql>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		os.Exit(1)
	}

	ex := executor.New()
	lines := strings.Split(string(data), ";")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		
		l := lexer.New(line)
		p := parser.New(l)
		program := p.ParseProgram()

		if len(p.Errors()) > 0 {
			for _, err := range p.Errors() {
				fmt.Fprintf(os.Stderr, "Erro: %s\n", err)
			}
			continue
		}

		result := ex.Execute(program)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		if result.Error != nil {
			fmt.Fprintf(os.Stderr, "Erro: %v\n", result.Error)
		}
	}
}
