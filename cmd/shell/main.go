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
		fmt.Println("Uso: shell <comando>")
		os.Exit(1)
	}

	ex := executor.New()
	ex.SetDataDir("./data")

	text := os.Args[1]
	commands := strings.Split(text, ";")

	for _, cmd := range commands {
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			continue
		}

		l := lexer.New(cmd)
		p := parser.New(l)
		program := p.ParseProgram()

		if len(p.Errors()) > 0 {
			for _, err := range p.Errors() {
				fmt.Printf("Erro: %s\n", err)
			}
			continue
		}

		result := ex.Execute(program)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		if result.Error != nil {
			fmt.Printf("Erro: %v\n", result.Error)
			continue
		}
		if result.Data != nil {
			fmt.Printf("%v\n", result.Data)
		}
	}
}
