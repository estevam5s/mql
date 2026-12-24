package lexer

import (
	"fmt"
	"strings"
	"unicode"
)

type TokenType string

const (
	TOKEN_ILLEGAL TokenType = "ILLEGAL"
	TOKEN_EOF     TokenType = "EOF"

	TOKEN_IDENT     TokenType = "IDENT"
	TOKEN_INT       TokenType = "INT"
	TOKEN_FLOAT     TokenType = "FLOAT"
	TOKEN_STRING    TokenType = "STRING"
	TOKEN_BOOLEAN   TokenType = "BOOLEAN"
	TOKEN_NULL      TokenType = "NULL"
	TOKEN_UUID      TokenType = "UUID"

	TOKEN_LBRACE    TokenType = "LBRACE"
	TOKEN_RBRACE    TokenType = "RBRACE"
	TOKEN_LBRACKET  TokenType = "LBRACKET"
	TOKEN_RBRACKET  TokenType = "RBRACKET"
	TOKEN_LPAREN    TokenType = "LPAREN"
	TOKEN_RPAREN    TokenType = "RPAREN"
	TOKEN_COMMA     TokenType = "COMMA"
	TOKEN_COLON     TokenType = "COLON"
	TOKEN_SEMICOLON TokenType = "SEMICOLON"
	TOKEN_DOT       TokenType = "DOT"

	TOKEN_ASSIGN       TokenType = "ASSIGN"
	TOKEN_PLUS         TokenType = "PLUS"
	TOKEN_MINUS        TokenType = "MINUS"
	TOKEN_MULTIPLY     TokenType = "MULTIPLY"
	TOKEN_DIVIDE       TokenType = "DIVIDE"
	TOKEN_MODULO       TokenType = "MODULO"
	TOKEN_POW          TokenType = "POW"

	TOKEN_EQ           TokenType = "EQ"
	TOKEN_NEQ          TokenType = "NEQ"
	TOKEN_LT           TokenType = "LT"
	TOKEN_LTE          TokenType = "LTE"
	TOKEN_GT           TokenType = "GT"
	TOKEN_GTE          TokenType = "GTE"

	TOKEN_AND  TokenType = "AND"
	TOKEN_OR   TokenType = "OR"
	TOKEN_NOT  TokenType = "NOT"

	TOKEN_PIPE TokenType = "PIPE"

	TOKEN_IN    TokenType = "IN"
	TOKEN_LIKE  TokenType = "LIKE"
	TOKEN_REGEX TokenType = "REGEX"

	TOKEN_AT       TokenType = "AT"
	TOKEN_DOLLAR   TokenType = "DOLLAR"
)

var keywords = map[string]TokenType{
	"INIT":          TOKEN_IDENT,
	"DATABASE":      TOKEN_IDENT,
	"COLLECTION":    TOKEN_IDENT,
	"DOCUMENT":      TOKEN_IDENT,
	"DROP":          TOKEN_IDENT,
	"USE":           TOKEN_IDENT,
	"CREATE":        TOKEN_IDENT,
	"DELETE":        TOKEN_IDENT,
	"UPDATE":        TOKEN_IDENT,
	"INSERT":        TOKEN_IDENT,
	"UPSERT":        TOKEN_IDENT,
	"PATCH":         TOKEN_IDENT,
	"MERGE":         TOKEN_IDENT,
	"FIND":          TOKEN_IDENT,
	"FILTER":        TOKEN_IDENT,
	"WHERE":         TOKEN_IDENT,
	"GROUP":         TOKEN_IDENT,
	"AGGREGATE":     TOKEN_IDENT,
	"PIPE":          TOKEN_IDENT,
	"STREAM":        TOKEN_IDENT,
	"INDEX":         TOKEN_IDENT,
	"PRIMARY":       TOKEN_IDENT,
	"UNIQUE":        TOKEN_IDENT,
	"HASH":          TOKEN_IDENT,
	"BTREE":         TOKEN_IDENT,
	"INVERTED":      TOKEN_IDENT,
	"SHARD":         TOKEN_IDENT,
	"REBALANCE":     TOKEN_IDENT,
	"ARCHIVE":       TOKEN_IDENT,
	"FREEZE":        TOKEN_IDENT,
	"UNFREEZE":      TOKEN_IDENT,
	"SNAPSHOT":      TOKEN_IDENT,
	"RESTORE":       TOKEN_IDENT,
	"COMPACT":       TOKEN_IDENT,
	"FLUSH":         TOKEN_IDENT,
	"CACHE":         TOKEN_IDENT,
	"BEGIN":         TOKEN_IDENT,
	"COMMIT":        TOKEN_IDENT,
	"ROLLBACK":      TOKEN_IDENT,
	"ABORT":         TOKEN_IDENT,
	"LOCK":          TOKEN_IDENT,
	"UNLOCK":        TOKEN_IDENT,
	"CREATE_USER":   TOKEN_IDENT,
	"GRANT":         TOKEN_IDENT,
	"REVOKE":        TOKEN_IDENT,
	"ROLE":          TOKEN_IDENT,
	"SECURE":        TOKEN_IDENT,
	"ENCRYPT":       TOKEN_IDENT,
	"CLUSTER":       TOKEN_IDENT,
	"NODE":          TOKEN_IDENT,
	"JOIN":          TOKEN_IDENT,
	"LEAVE":         TOKEN_IDENT,
	"REPLICATE":     TOKEN_IDENT,
	"SYNC":          TOKEN_IDENT,
	"ASYNC":         TOKEN_IDENT,
	"PROFILE":       TOKEN_IDENT,
	"TRACE":         TOKEN_IDENT,
	"EXPLAIN":       TOKEN_IDENT,
	"PLAN":          TOKEN_IDENT,
	"ANALYZE":       TOKEN_IDENT,
	"OPTIMIZE":      TOKEN_IDENT,
	"PLUGIN":        TOKEN_IDENT,
	"INSTALL":       TOKEN_IDENT,
	"ENABLE":        TOKEN_IDENT,
	"DISABLE":       TOKEN_IDENT,
	"EXPORT":        TOKEN_IDENT,
	"IMPORT":        TOKEN_IDENT,
	"SELECT":        TOKEN_IDENT,
	"ORDER":         TOKEN_IDENT,
	"BY":            TOKEN_IDENT,
	"LIMIT":         TOKEN_IDENT,
	"OFFSET":        TOKEN_IDENT,
	"ASC":           TOKEN_IDENT,
	"DESC":          TOKEN_IDENT,
	"SKIP":          TOKEN_IDENT,
	"COUNT":         TOKEN_IDENT,
	"SUM":           TOKEN_IDENT,
	"AVG":           TOKEN_IDENT,
	"MIN":           TOKEN_IDENT,
	"MAX":           TOKEN_IDENT,
	"TO":            TOKEN_IDENT,
	"CLONE":         TOKEN_IDENT,
	"AFTER":         TOKEN_IDENT,
	"TRUE":          TOKEN_BOOLEAN,
	"FALSE":         TOKEN_BOOLEAN,
	"NULL":          TOKEN_NULL,
	"uuid":          TOKEN_IDENT,
	"timestamp":     TOKEN_IDENT,
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

type Lexer struct {
	input        string
	position     int
	readPosition int
	ch           rune
	line         int
	column       int
	errors       []string
}

func New(input string) *Lexer {
	l := &Lexer{
		input:  input,
		line:   1,
		column: 1,
	}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = rune(l.input[l.readPosition])
	}
	l.position = l.readPosition
	l.readPosition++
	l.column++
	if l.ch == '\n' {
		l.line++
		l.column = 1
	}
}

func (l *Lexer) peekChar() rune {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return rune(l.input[l.readPosition])
}

func (l *Lexer) skipWhitespace() {
	for unicode.IsSpace(l.ch) {
		l.readChar()
	}
}

func (l *Lexer) skipComment() {
	if l.ch == '/' {
		if l.peekChar() == '/' {
			for l.ch != '\n' && l.ch != 0 {
				l.readChar()
			}
		} else if l.peekChar() == '*' {
			l.readChar()
			l.readChar()
			for l.ch != 0 {
				if l.ch == '*' && l.peekChar() == '/' {
					l.readChar()
					l.readChar()
					break
				}
				l.readChar()
			}
		}
	}
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for unicode.IsLetter(l.ch) || unicode.IsDigit(l.ch) || l.ch == '_' {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) readNumber() string {
	position := l.position
	hasDecimal := false

	for unicode.IsDigit(l.ch) {
		l.readChar()
	}

	if l.ch == '.' && unicode.IsDigit(l.peekChar()) {
		hasDecimal = true
		l.readChar()
		for unicode.IsDigit(l.ch) {
			l.readChar()
		}
	}

	if l.ch == 'e' || l.ch == 'E' {
		l.readChar()
		if l.ch == '+' || l.ch == '-' {
			l.readChar()
		}
		for unicode.IsDigit(l.ch) {
			l.readChar()
		}
	}

	if hasDecimal {
		return l.input[position:l.position]
	}
	return l.input[position:l.position]
}

func (l *Lexer) readString() string {
	quote := l.ch
	l.readChar()

	result := ""
	iterations := 0
	maxIterations := 10000

	for l.ch != quote && l.ch != 0 && iterations < maxIterations {
		iterations++
		if l.ch == '\\' {
			l.readChar()
			switch l.ch {
			case 'n':
				result += "\n"
			case 't':
				result += "\t"
			case 'r':
				result += "\r"
			case '\\':
				result += "\\"
			case '"':
				result += "\""
			case '\'':
				result += "'"
			default:
				result += string(l.ch)
			}
		} else {
			result += string(l.ch)
		}
		l.readChar()
	}

	l.readChar()
	return result
}

func (l *Lexer) readUUID() string {
	position := l.position
	l.readChar()
	l.readChar()
	l.readChar()
	l.readChar()

	for (unicode.IsLetter(l.ch) || unicode.IsDigit(l.ch) || l.ch == '-') && l.ch != 0 {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) newToken(tokenType TokenType) Token {
	return Token{
		Type:    tokenType,
		Literal: l.input[l.position:l.position],
		Line:    l.line,
		Column:  l.column,
	}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()
	l.skipComment()
	l.skipWhitespace()

	if l.ch == 0 {
		return Token{Type: TOKEN_EOF, Literal: "", Line: l.line, Column: l.column}
	}

	switch l.ch {
	case '{':
		tok := l.newToken(TOKEN_LBRACE)
		tok.Literal = "{"
		l.readChar()
		return tok
	case '}':
		tok := l.newToken(TOKEN_RBRACE)
		tok.Literal = "}"
		l.readChar()
		return tok
	case '[':
		tok := l.newToken(TOKEN_LBRACKET)
		tok.Literal = "["
		l.readChar()
		return tok
	case ']':
		tok := l.newToken(TOKEN_RBRACKET)
		tok.Literal = "]"
		l.readChar()
		return tok
	case '(':
		tok := l.newToken(TOKEN_LPAREN)
		tok.Literal = "("
		l.readChar()
		return tok
	case ')':
		tok := l.newToken(TOKEN_RPAREN)
		tok.Literal = ")"
		l.readChar()
		return tok
	case ',':
		tok := l.newToken(TOKEN_COMMA)
		tok.Literal = ","
		l.readChar()
		return tok
	case ':':
		tok := l.newToken(TOKEN_COLON)
		tok.Literal = ":"
		l.readChar()
		return tok
	case ';':
		tok := l.newToken(TOKEN_SEMICOLON)
		tok.Literal = ";"
		l.readChar()
		return tok
	case '.':
		tok := l.newToken(TOKEN_DOT)
		tok.Literal = "."
		l.readChar()
		return tok
	case '=':
		if l.peekChar() == '=' {
			l.readChar()
			tok := l.newToken(TOKEN_EQ)
			tok.Literal = "=="
			l.readChar()
			return tok
		}
		tok := l.newToken(TOKEN_ASSIGN)
		tok.Literal = "="
		l.readChar()
		return tok
	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			tok := l.newToken(TOKEN_NEQ)
			tok.Literal = "!="
			l.readChar()
			return tok
		}
		tok := l.newToken(TOKEN_NOT)
		tok.Literal = "!"
		l.readChar()
		return tok
	case '<':
		if l.peekChar() == '=' {
			l.readChar()
			tok := l.newToken(TOKEN_LTE)
			tok.Literal = "<="
			l.readChar()
			return tok
		}
		if l.peekChar() == '>' {
			l.readChar()
			tok := l.newToken(TOKEN_NEQ)
			tok.Literal = "<>"
			l.readChar()
			return tok
		}
		tok := l.newToken(TOKEN_LT)
		tok.Literal = "<"
		l.readChar()
		return tok
	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok := l.newToken(TOKEN_GTE)
			tok.Literal = ">="
			l.readChar()
			return tok
		}
		tok := l.newToken(TOKEN_GT)
		tok.Literal = ">"
		l.readChar()
		return tok
	case '+':
		tok := l.newToken(TOKEN_PLUS)
		tok.Literal = "+"
		l.readChar()
		return tok
	case '-':
		tok := l.newToken(TOKEN_MINUS)
		tok.Literal = "-"
		l.readChar()
		return tok
	case '*':
		tok := l.newToken(TOKEN_MULTIPLY)
		tok.Literal = "*"
		l.readChar()
		return tok
	case '/':
		tok := l.newToken(TOKEN_DIVIDE)
		tok.Literal = "/"
		l.readChar()
		return tok
	case '%':
		tok := l.newToken(TOKEN_MODULO)
		tok.Literal = "%"
		l.readChar()
		return tok
	case '|':
		tok := l.newToken(TOKEN_PIPE)
		tok.Literal = "|"
		l.readChar()
		return tok
	case '&':
		tok := l.newToken(TOKEN_IDENT)
		tok.Literal = "&"
		l.readChar()
		return tok
	case '@':
		tok := l.newToken(TOKEN_AT)
		tok.Literal = "@"
		l.readChar()
		return tok
	case '$':
		tok := l.newToken(TOKEN_DOLLAR)
		tok.Literal = "$"
		l.readChar()
		return tok
	case '"', '\'':
		return Token{Type: TOKEN_STRING, Literal: l.readString(), Line: l.line, Column: l.column}
	case '0':
		if l.peekChar() == 'x' || l.peekChar() == 'X' {
			l.readChar()
			var hex string
			for isHex(l.peekChar()) {
				hex += string(l.peekChar())
				l.readChar()
			}
			return Token{Type: TOKEN_INT, Literal: "0x" + hex, Line: l.line, Column: l.column}
		}
		if l.peekChar() == 'u' {
			return l.newToken(TOKEN_UUID)
		}
	}

	if unicode.IsDigit(l.ch) {
		number := l.readNumber()
		tokenType := TOKEN_INT
		if strings.Contains(number, ".") || strings.Contains(number, "e") || strings.Contains(number, "E") {
			tokenType = TOKEN_FLOAT
		}
		return Token{Type: tokenType, Literal: number, Line: l.line, Column: l.column}
	}

	if unicode.IsLetter(l.ch) || l.ch == '_' {
		ident := l.readIdentifier()
		upperIdent := strings.ToUpper(ident)
		if tokType, ok := keywords[upperIdent]; ok {
			return Token{Type: tokType, Literal: ident, Line: l.line, Column: l.column}
		}
		if upperIdent == "UUID()" {
			return Token{Type: TOKEN_UUID, Literal: "uuid()", Line: l.line, Column: l.column}
		}
		return Token{Type: TOKEN_IDENT, Literal: ident, Line: l.line, Column: l.column}
	}

	if l.ch == 'u' && l.peekChar() == 'u' {
		return l.newToken(TOKEN_UUID)
	}

	l.errors = append(l.errors, fmt.Sprintf("ilegal character: %q at line %d, column %d", l.ch, l.line, l.column))
	l.readChar()
	return l.newToken(TOKEN_ILLEGAL)
}

func isHex(ch rune) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

func (l *Lexer) Errors() []string {
	return l.errors
}

func (l *Lexer) Tokenize() []Token {
	var tokens []Token
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == TOKEN_EOF {
			break
		}
	}
	return tokens
}
