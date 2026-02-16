package mql_test

import (
	"testing"

	"github.com/mql/mql/internal/lexer"
	"github.com/mql/mql/internal/parser"
)

func TestLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple query", "FIND users", "FIND"},
		{"insert", "INSERT INTO users ({name: 'test'})", "INSERT"},
		{"create collection", "CREATE COLLECTION test", "CREATE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lexer.New(tt.input)
			tok := l.NextToken()
			if tok.Literal != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, tok.Literal)
			}
		})
	}
}

func TestParser(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"find", "FIND users"},
		{"insert", "INSERT INTO users ({name: 'test'})"},
		{"create collection", "CREATE COLLECTION test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lexer.New(tt.input)
			p := parser.New(l)
			_ = p.ParseProgram()
			
			if len(p.Errors()) > 0 {
				t.Errorf("parser errors: %v", p.Errors())
			}
		})
	}
}

func BenchmarkLexer(b *testing.B) {
	input := "INSERT INTO users ({name: 'John', age: 30, email: 'john@example.com'})"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l := lexer.New(input)
		for {
			tok := l.NextToken()
			if tok.Type == "EOF" {
				break
			}
		}
	}
}

func BenchmarkParser(b *testing.B) {
	input := "INSERT INTO users ({name: 'John', age: 30, email: 'john@example.com'})"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l := lexer.New(input)
		p := parser.New(l)
		_ = p.ParseProgram()
	}
}
