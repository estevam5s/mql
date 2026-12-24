package main

import (
	"fmt"
	"os"
	"github.com/mql/mql/internal/lexer"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: debuglex <input>")
		os.Exit(1)
	}
	l := lexer.New(os.Args[1])
	for {
		tok := l.NextToken()
		fmt.Printf("Type: %-15s Literal: %s\n", tok.Type, tok.Literal)
		if tok.Type == lexer.TOKEN_EOF {
			break
		}
	}
}
