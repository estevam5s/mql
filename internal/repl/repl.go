package repl

import (
	"fmt"
	"os"
	"strings"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
	"github.com/mql/mql/internal/executor"
)

type REPL struct {
	executor *executor.Executor
}

func New() *REPL {
	return &REPL{
		executor: executor.New(),
	}
}

func (r *REPL) Execute(input string) {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()

	if len(p.Errors()) > 0 {
		for _, err := range p.Errors() {
			fmt.Printf("Erro de parsing: %s\n", err)
		}
		return
	}

	result := r.executor.Execute(program)
	if result.Error != nil {
		fmt.Printf("Erro: %s\n", result.Error)
		return
	}

	if result.Message != "" {
		fmt.Println(result.Message)
	}

	if result.Data != nil {
		fmt.Printf("%v\n", result.Data)
	}
}

func (r *REPL) ExecuteFile(filename string, input string) {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()

	if len(p.Errors()) > 0 {
		for _, err := range p.Errors() {
			fmt.Fprintf(os.Stderr, "Erro de parsing: %s\n", err)
		}
		return
	}

	result := r.executor.Execute(program)
	if result.Error != nil {
		fmt.Fprintf(os.Stderr, "Erro: %s\n", result.Error)
		return
	}

	if result.Message != "" {
		fmt.Println(result.Message)
	}

	if result.Data != nil {
		fmt.Printf("%v\n", result.Data)
	}
}

func ParseCommand(input string) (command string, args []string) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return "", nil
	}
	return parts[0], parts[1:]
}

var _ = fmt.Sprintf
