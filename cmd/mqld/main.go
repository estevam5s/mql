package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/mql/mql/internal/executor"
	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
)

var (
	port     = "7070"
	dataDir  = "./data"
	executorInstance = executor.New()
)

func main() {
	parseFlags()

	fmt.Printf("MQL Server v0.1.0\n")
	fmt.Printf("Iniciando servidor na porta %s...\n", port)

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao iniciar servidor: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Servidor ouvindo em :%s\n", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nEncerrando servidor...")
		ln.Close()
		os.Exit(0)
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao aceitar conexão: %v\n", err)
			continue
		}
		go handleConnection(conn)
	}
}

func parseFlags() {
	args := os.Args
	for i := 0; i < len(args); i++ {
		if args[i] == "--port" && i+1 < len(args) {
			port = args[i+1]
			i++
		} else if args[i] == "--data" && i+1 < len(args) {
			dataDir = args[i+1]
			i++
		}
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Printf("Cliente conectado: %s\n", conn.RemoteAddr())

	conn.Write([]byte("MQL v0.1.0 - Connected\n"))

	reader := bufio.NewReader(conn)
	for {
		conn.Write([]byte("mql> "))
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		line = strings.TrimSpace(line)
		if line == "exit" || line == "quit" {
			conn.Write([]byte("Adeus!\n"))
			break
		}
		if line == "" {
			continue
		}

		result := executeQuery(line)
		conn.Write([]byte(result + "\n"))
	}
}

func executeQuery(query string) string {
	l := lexer.New(query)
	p := parser.New(l)
	program := p.ParseProgram()

	if len(p.Errors()) > 0 {
		return fmt.Sprintf("Erro: %v", p.Errors())
	}

	result := executorInstance.Execute(program)
	if result.Error != nil {
		return fmt.Sprintf("Erro: %v", result.Error)
	}
	if result.Message != "" {
		return result.Message
	}
	if result.Data != nil {
		return fmt.Sprintf("%v", result.Data)
	}
	return "OK"
}
