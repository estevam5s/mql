package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
	"github.com/mql/mql/internal/repl"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "run":
			if len(os.Args) > 2 {
				runScript(os.Args[2])
				return
			}
			fmt.Println("Uso: mql run <arquivo>")
			os.Exit(1)
		case "init":
			if len(os.Args) > 2 {
				initDatabase(os.Args[2])
				return
			}
			fmt.Println("Uso: mql init <nome>")
			os.Exit(1)
		case "version", "--version", "-v":
			fmt.Println("MQL v0.1.0 - Modular Quantum Language")
			return
		case "help", "--help", "-h":
			printHelp()
			return
		}
	}

	fmt.Println("MQL Interactive Shell v0.1.0")
	fmt.Println("Digite 'exit' para sair")
	fmt.Println()

	r := repl.New()

	for {
		fmt.Print("mql> ")
		text, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		text = strings.TrimSpace(text)
		if text == "exit" || text == "quit" {
			break
		}
		if text == "" {
			continue
		}

		r.Execute(text)
	}

	fmt.Println("Adeus!")
}

func runScript(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		os.Exit(1)
	}

	l := lexer.New(string(data))
	p := parser.New(l)
	program := p.ParseProgram()

	if len(p.Errors()) > 0 {
		for _, err := range p.Errors() {
			fmt.Fprintf(os.Stderr, "Erro de parsing: %s\n", err)
		}
		os.Exit(1)
	}

	fmt.Printf("Parsed %d statements\n", len(program.Statements))
}

func initDatabase(name string) {
	dirs := []string{
		fmt.Sprintf("data/%s/collections", name),
		fmt.Sprintf("data/%s/wal", name),
		fmt.Sprintf("data/%s/indexes", name),
		fmt.Sprintf("data/%s/snapshots", name),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao criar diretório: %v\n", err)
			os.Exit(1)
		}
	}

	config := fmt.Sprintf(`{
  "name": "%s",
  "created": "2026-02-15",
  "collections": []
}`, name)

	if err := os.WriteFile(fmt.Sprintf("data/%s/config.json", name), []byte(config), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao escrever config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Database '%s' inicializada com sucesso\n", name)
}

func printHelp() {
	fmt.Println(`MQL - Modular Quantum Language

Uso:
  mql                  Iniciar shell interativo
  mql run <arquivo>    Executar script MQL
  mql init <nome>     Criar novo banco de dados
  mql version         Mostrar versão
  mql help            Mostrar esta ajuda

Comandos básicos:
  INIT DATABASE <nome>   - Criar banco de dados
  USE <nome>             - Selecionar banco de dados
  CREATE COLLECTION <nome> - Criar coleção
  INSERT INTO <coleção> {...} - Inserir documento
  FIND <coleção> WHERE <condição> - Buscar documentos
  UPDATE <coleção> SET {...} WHERE <condição> - Atualizar documentos
  DELETE FROM <coleção> WHERE <condição> - Remover documentos
`)
}
