package parser

import (
	"fmt"
	"strconv"

	"github.com/mql/mql/internal/ast"
	"github.com/mql/mql/internal/lexer"
)

type Parser struct {
	l      *lexer.Lexer
	errors []string

	curToken  lexer.Token
	peekToken lexer.Token

	precedence map[lexer.TokenType]int

	prefixParseFns map[lexer.TokenType]func() ast.Expression
	infixParseFns  map[lexer.TokenType]func(ast.Expression) ast.Expression
}

const (
	_ int = iota
	LOWEST
	EQUALS
	LESSGREATER
	SUM
	PRODUCT
	PREFIX
	CALL
	INDEX
	DOT
)

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:      l,
		errors: []string{},
	}

	p.precedence = map[lexer.TokenType]int{
		lexer.TOKEN_ASSIGN:       EQUALS,
		lexer.TOKEN_EQ:           EQUALS,
		lexer.TOKEN_NEQ:          EQUALS,
		lexer.TOKEN_LT:           LESSGREATER,
		lexer.TOKEN_GT:           LESSGREATER,
		lexer.TOKEN_LTE:          LESSGREATER,
		lexer.TOKEN_GTE:          LESSGREATER,
		lexer.TOKEN_PLUS:         SUM,
		lexer.TOKEN_MINUS:        SUM,
		lexer.TOKEN_MULTIPLY:     PRODUCT,
		lexer.TOKEN_DIVIDE:       PRODUCT,
		lexer.TOKEN_MODULO:       PRODUCT,
		lexer.TOKEN_LPAREN:       CALL,
		lexer.TOKEN_LBRACKET:     INDEX,
		lexer.TOKEN_DOT:          DOT,
	}

	p.prefixParseFns = make(map[lexer.TokenType]func() ast.Expression)
	p.infixParseFns = make(map[lexer.TokenType]func(ast.Expression) ast.Expression)

	p.registerPrefixFns()
	p.registerInfixFns()

	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) curTokenIs(t lexer.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t lexer.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) GetCurToken() lexer.Token {
	return p.curToken
}

func (p *Parser) GetPeekToken() lexer.Token {
	return p.peekToken
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) peekError(t lexer.TokenType) {
	msg := fmt.Sprintf("expected next token to be %s, got %s instead", t, p.peekToken.Type)
	p.errors = append(p.errors, msg)
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{
		Statements: []ast.Statement{},
	}

	iterCount := 0
	maxIter := 5000

	for iterCount < maxIter {
		iterCount++
		if p.curToken.Type == lexer.TOKEN_EOF {
			break
		}
		if p.curToken.Type == lexer.TOKEN_SEMICOLON {
			p.nextToken()
			continue
		}
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		if p.curToken.Type == lexer.TOKEN_SEMICOLON {
			p.nextToken()
		}
	}

	return program
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case lexer.TOKEN_IDENT:
		if p.curToken.Literal == "INIT" || p.curToken.Literal == "init" {
			return p.parseInitDatabaseStatement()
		}
		if p.curToken.Literal == "USE" || p.curToken.Literal == "use" {
			return p.parseUseStatement()
		}
		if p.curToken.Literal == "CREATE" || p.curToken.Literal == "create" {
			return p.parseCreateStatement()
		}
		if p.curToken.Literal == "DROP" || p.curToken.Literal == "drop" {
			return p.parseDropStatement()
		}
		if p.curToken.Literal == "INSERT" || p.curToken.Literal == "insert" {
			return p.parseInsertStatement()
		}
		if p.curToken.Literal == "FIND" || p.curToken.Literal == "find" {
			return p.parseFindStatement()
		}
		if p.curToken.Literal == "UPDATE" || p.curToken.Literal == "update" {
			return p.parseUpdateStatement()
		}
		if p.curToken.Literal == "DELETE" || p.curToken.Literal == "delete" {
			return p.parseDeleteStatement()
		}
		if p.curToken.Literal == "BEGIN" || p.curToken.Literal == "begin" {
			return p.parseBeginStatement()
		}
		if p.curToken.Literal == "COMMIT" || p.curToken.Literal == "commit" {
			return p.parseCommitStatement()
		}
		if p.curToken.Literal == "ROLLBACK" || p.curToken.Literal == "rollback" {
			return p.parseRollbackStatement()
		}
		if p.curToken.Literal == "INDEX" || p.curToken.Literal == "index" {
			return p.parseIndexStatement()
		}
		if p.curToken.Literal == "CLUSTER" || p.curToken.Literal == "cluster" {
			return p.parseClusterStatement()
		}
		return p.parseExpressionStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseInitDatabaseStatement() ast.Statement {
	stmt := &ast.InitDatabaseStatement{Token: p.curToken}

	p.nextToken()
	if p.curToken.Literal != "DATABASE" && p.curToken.Literal != "database" {
		p.errors = append(p.errors, fmt.Sprintf("expected DATABASE, got: %s", p.curToken.Literal))
		return nil
	}

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	return stmt
}

func (p *Parser) parseUseStatement() ast.Statement {
	stmt := &ast.UseStatement{Token: p.curToken}

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	p.nextToken()
	return stmt
}

func (p *Parser) parseCreateStatement() ast.Statement {
	p.nextToken()

	switch p.curToken.Literal {
	case "COLLECTION", "collection":
		return p.parseCreateCollectionStatement()
	case "INDEX", "index":
		return p.parseCreateIndexStatement()
	case "USER", "user":
		return p.parseCreateUserStatement()
	default:
		p.errors = append(p.errors, fmt.Sprintf("unexpected token after CREATE: %s", p.curToken.Literal))
		return nil
	}
}

func (p *Parser) parseCreateCollectionStatement() ast.Statement {
	stmt := &ast.CreateCollectionStatement{Token: p.curToken}

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	p.nextToken()
	return stmt
}

func (p *Parser) parseCreateIndexStatement() ast.Statement {
	stmt := &ast.CreateIndexStatement{Token: p.curToken}
	p.nextToken()

	if !p.curTokenIs(lexer.TOKEN_IDENT) {
		p.errors = append(p.errors, "expected index name")
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	p.nextToken()

	if !p.curTokenIs(lexer.TOKEN_IDENT) || p.curToken.Literal != "ON" {
		p.errors = append(p.errors, "expected ON")
		return nil
	}
	p.nextToken()

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Collection = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	p.nextToken()

	if p.curTokenIs(lexer.TOKEN_LPAREN) {
		p.nextToken()
		for !p.curTokenIs(lexer.TOKEN_RPAREN) && !p.curTokenIs(lexer.TOKEN_EOF) {
			if p.curTokenIs(lexer.TOKEN_IDENT) {
				field := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
				stmt.Fields = append(stmt.Fields, field)
			}
			if p.peekTokenIs(lexer.TOKEN_COMMA) {
				p.nextToken()
			}
			p.nextToken()
		}
		p.expectPeek(lexer.TOKEN_RPAREN)
	}

	p.nextToken()

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "UNIQUE" {
		stmt.Unique = true
		p.nextToken()
	}

	if p.curTokenIs(lexer.TOKEN_IDENT) {
		if p.curToken.Literal == "HASH" {
			stmt.IndexType = &ast.Identifier{Token: p.curToken, Value: "HASH"}
		} else if p.curToken.Literal == "BTREE" {
			stmt.IndexType = &ast.Identifier{Token: p.curToken, Value: "BTREE"}
		}
	}

	return stmt
}

func (p *Parser) parseDropStatement() ast.Statement {
	p.nextToken()

	switch p.curToken.Literal {
	case "COLLECTION", "collection":
		return p.parseDropCollectionStatement()
	default:
		p.errors = append(p.errors, fmt.Sprintf("unexpected token after DROP: %s", p.curToken.Literal))
		return nil
	}
}

func (p *Parser) parseDropCollectionStatement() ast.Statement {
	stmt := &ast.DropCollectionStatement{Token: p.curToken}
	p.nextToken()

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	return stmt
}

func (p *Parser) parseInsertStatement() ast.Statement {
	stmt := &ast.InsertStatement{Token: p.curToken}

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	if p.curToken.Literal != "INTO" {
		p.errors = append(p.errors, "expected INTO after INSERT")
		return nil
	}

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Collection = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	if p.peekTokenIs(lexer.TOKEN_LBRACE) {
		p.nextToken()
	} else if p.peekTokenIs(lexer.TOKEN_LPAREN) {
		p.nextToken()
	} else {
		p.errors = append(p.errors, fmt.Sprintf("expected { or ( after collection name, got %s", p.peekToken.Literal))
		return nil
	}

	doc := p.parseObjectLiteral()
	stmt.Documents = append(stmt.Documents, doc)

	if p.curTokenIs(lexer.TOKEN_RPAREN) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseFindStatement() ast.Statement {
	stmt := &ast.FindStatement{Token: p.curToken}

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Collection = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	p.nextToken()

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "WHERE" {
		p.nextToken()
		stmt.Where = p.parseExpression(LOWEST)
	}

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "SELECT" {
		p.nextToken()
		for !p.curTokenIs(lexer.TOKEN_SEMICOLON) && !p.curTokenIs(lexer.TOKEN_EOF) && !p.curTokenIs(lexer.TOKEN_IDENT) {
			if p.curTokenIs(lexer.TOKEN_IDENT) {
				ident := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
				stmt.Select = append(stmt.Select, ident)
			}
			p.nextToken()
		}
	}

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "ORDER" {
		p.nextToken()
		if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "BY" {
			p.nextToken()
			stmt.OrderBy = &ast.OrderByClause{}
			stmt.OrderBy.Field = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
			p.nextToken()
			if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "DESC" {
				stmt.OrderBy.Direction = "DESC"
			} else if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "ASC" {
				stmt.OrderBy.Direction = "ASC"
			}
		}
	}

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "LIMIT" {
		p.nextToken()
		if p.curTokenIs(lexer.TOKEN_INT) {
			val, _ := strconv.ParseInt(p.curToken.Literal, 10, 64)
			stmt.Limit = &ast.IntegerLiteral{Token: p.curToken, Value: val}
		}
	}

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "OFFSET" {
		p.nextToken()
		if p.curTokenIs(lexer.TOKEN_INT) {
			val, _ := strconv.ParseInt(p.curToken.Literal, 10, 64)
			stmt.Offset = &ast.IntegerLiteral{Token: p.curToken, Value: val}
		}
	}

	return stmt
}

func (p *Parser) parseUpdateStatement() ast.Statement {
	stmt := &ast.UpdateStatement{Token: p.curToken}
	p.nextToken()

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Collection = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	p.nextToken()

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "WHERE" {
		p.nextToken()
		stmt.Where = p.parseExpression(LOWEST)
	}

	if p.curTokenIs(lexer.TOKEN_LBRACE) {
		stmt.Set = p.parseObjectLiteral()
	}

	return stmt
}

func (p *Parser) parseDeleteStatement() ast.Statement {
	stmt := &ast.DeleteStatement{Token: p.curToken}
	p.nextToken()

	if !p.curTokenIs(lexer.TOKEN_IDENT) || p.curToken.Literal != "FROM" {
		p.errors = append(p.errors, "expected FROM after DELETE")
		return nil
	}
	p.nextToken()

	if !p.expectPeek(lexer.TOKEN_IDENT) {
		return nil
	}
	stmt.Collection = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	p.nextToken()

	if p.curTokenIs(lexer.TOKEN_IDENT) && p.curToken.Literal == "WHERE" {
		p.nextToken()
		stmt.Where = p.parseExpression(LOWEST)
	}

	return stmt
}

func (p *Parser) parseBeginStatement() ast.Statement {
	return &ast.BeginTransactionStatement{Token: p.curToken}
}

func (p *Parser) parseCommitStatement() ast.Statement {
	return &ast.CommitStatement{Token: p.curToken}
}

func (p *Parser) parseRollbackStatement() ast.Statement {
	return &ast.RollbackStatement{Token: p.curToken}
}

func (p *Parser) parseIndexStatement() ast.Statement {
	return p.parseCreateIndexStatement()
}

func (p *Parser) parseCreateUserStatement() ast.Statement {
	p.errors = append(p.errors, "CREATE USER not implemented yet")
	return nil
}

func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}
	stmt.Expression = p.parseExpression(LOWEST)
	return stmt
}

func (p *Parser) parseClusterStatement() ast.Statement {
	p.nextToken()
	
	if p.curToken.Literal == "STATUS" || p.curToken.Literal == "status" {
		return &ast.ClusterStatusStatement{Token: p.curToken}
	}
	
	if p.curToken.Literal == "START" || p.curToken.Literal == "start" {
		stmt := &ast.StartClusterStatement{Token: p.curToken}
		p.nextToken()
		
		if p.curToken.Type == lexer.TOKEN_IDENT {
			stmt.NodeID = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
			p.nextToken()
		}
		
		if p.curToken.Type == lexer.TOKEN_IDENT {
			stmt.ClusterID = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
			p.nextToken()
		}
		
		if p.curToken.Type == lexer.TOKEN_INT {
			var port int64
			fmt.Sscanf(p.curToken.Literal, "%d", &port)
			stmt.Port = &ast.IntegerLiteral{Token: p.curToken, Value: port}
			p.nextToken()
		}
		
		for p.curToken.Type == lexer.TOKEN_IDENT {
			stmt.Nodes = append(stmt.Nodes, &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal})
			p.nextToken()
		}
		
		return stmt
	}
	
	if p.curToken.Literal == "ADD" || p.curToken.Literal == "add" {
		stmt := &ast.ClusterStatement{Token: p.curToken, Operation: "ADD"}
		p.nextToken()
		if p.curToken.Type == lexer.TOKEN_IDENT {
			stmt.NodeID = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
			p.nextToken()
			if p.curToken.Type == lexer.TOKEN_IDENT {
				stmt.Address = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
			}
		}
		return stmt
	}
	
	if p.curToken.Literal == "REMOVE" || p.curToken.Literal == "remove" {
		stmt := &ast.ClusterStatement{Token: p.curToken, Operation: "REMOVE"}
		p.nextToken()
		if p.curToken.Type == lexer.TOKEN_IDENT {
			stmt.NodeID = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
		}
		return stmt
	}
	
	return &ast.ClusterStatement{Token: p.curToken, Operation: p.curToken.Literal}
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		return nil
	}
	
	leftExp := prefix()
	
	for {
		if p.peekTokenIs(lexer.TOKEN_SEMICOLON) ||
			p.peekTokenIs(lexer.TOKEN_RBRACE) ||
			p.peekTokenIs(lexer.TOKEN_COMMA) ||
			p.peekTokenIs(lexer.TOKEN_RBRACKET) ||
			p.peekTokenIs(lexer.TOKEN_EOF) {
			break
		}
		
		peekPrec := p.peekPrecedence()
		if precedence >= peekPrec {
			break
		}
		
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			break
		}
		
		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}

func (p *Parser) parseObjectLiteral() *ast.ObjectLiteral {
	obj := &ast.ObjectLiteral{
		Token:      p.curToken,
		Properties: map[string]ast.Expression{},
	}

	p.nextToken()
	
	if p.curTokenIs(lexer.TOKEN_LBRACE) {
		p.nextToken()
	}

	for p.curTokenIs(lexer.TOKEN_IDENT) || p.curTokenIs(lexer.TOKEN_STRING) {
		key := p.curToken.Literal
		p.nextToken()

		if !p.curTokenIs(lexer.TOKEN_COLON) {
			break
		}
		p.nextToken()

		value := p.parseExpression(LOWEST)
		obj.Properties[key] = value
		
		p.nextToken()

		if !p.curTokenIs(lexer.TOKEN_COMMA) {
			if p.curTokenIs(lexer.TOKEN_RBRACE) || p.curTokenIs(lexer.TOKEN_RPAREN) {
				p.nextToken()
			}
			break
		}
		p.nextToken()
	}

	return obj
}

func (p *Parser) parseArrayLiteral() *ast.ArrayLiteral {
	arr := &ast.ArrayLiteral{
		Token:    p.curToken,
		Elements: []ast.Expression{},
	}

	p.nextToken()

	for !p.curTokenIs(lexer.TOKEN_RBRACKET) && !p.curTokenIs(lexer.TOKEN_EOF) {
		if p.curTokenIs(lexer.TOKEN_COMMA) {
			p.nextToken()
			continue
		}
		elem := p.parseExpression(LOWEST)
		arr.Elements = append(arr.Elements, elem)
		p.nextToken()
	}

	return arr
}

func (p *Parser) peekPrecedence() int {
	if p, ok := p.precedence[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := p.precedence[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) registerPrefixFns() {
	p.prefixParseFns[lexer.TOKEN_IDENT] = p.parseIdentifier
	p.prefixParseFns[lexer.TOKEN_INT] = p.parseIntegerLiteral
	p.prefixParseFns[lexer.TOKEN_FLOAT] = p.parseFloatLiteral
	p.prefixParseFns[lexer.TOKEN_STRING] = p.parseStringLiteral
	p.prefixParseFns[lexer.TOKEN_BOOLEAN] = p.parseBooleanLiteral
	p.prefixParseFns[lexer.TOKEN_NULL] = p.parseNullLiteral
	p.prefixParseFns[lexer.TOKEN_LBRACE] = func() ast.Expression { return p.parseObjectLiteral() }
	p.prefixParseFns[lexer.TOKEN_LBRACKET] = func() ast.Expression { return p.parseArrayLiteral() }
	p.prefixParseFns[lexer.TOKEN_LPAREN] = p.parseGroupedExpression
	p.prefixParseFns[lexer.TOKEN_NOT] = p.parsePrefixExpression
	p.prefixParseFns[lexer.TOKEN_MINUS] = p.parsePrefixExpression
}

func (p *Parser) registerInfixFns() {
	p.infixParseFns[lexer.TOKEN_PLUS] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_MINUS] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_MULTIPLY] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_DIVIDE] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_MODULO] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_EQ] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_NEQ] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_LT] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_LTE] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_GT] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_GTE] = p.parseInfixExpression
	p.infixParseFns[lexer.TOKEN_LPAREN] = p.parseCallExpression
	p.infixParseFns[lexer.TOKEN_LBRACKET] = p.parseIndexExpression
	p.infixParseFns[lexer.TOKEN_DOT] = p.parseMemberExpression
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	val, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.errors = append(p.errors, fmt.Sprintf("could not parse %q as integer", p.curToken.Literal))
		return nil
	}
	return &ast.IntegerLiteral{Token: p.curToken, Value: val}
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	val, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		p.errors = append(p.errors, fmt.Sprintf("could not parse %q as float", p.curToken.Literal))
		return nil
	}
	return &ast.FloatLiteral{Token: p.curToken, Value: val}
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	return &ast.BooleanLiteral{
		Token: p.curToken,
		Value: p.curToken.Literal == "true",
	}
}

func (p *Parser) parseNullLiteral() ast.Expression {
	return &ast.NullLiteral{Token: p.curToken}
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()
	exp := p.parseExpression(LOWEST)
	if !p.expectPeek(lexer.TOKEN_RPAREN) {
		return nil
	}
	return exp
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.PrefixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
	}
	p.nextToken()
	expression.Right = p.parseExpression(PREFIX)
	return expression
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expression := &ast.InfixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}
	precedence := p.curPrecedence()
	p.nextToken()
	expression.Right = p.parseExpression(precedence)
	return expression
}

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	exp := &ast.FunctionCall{Token: p.curToken, Function: function}
	exp.Arguments = p.parseExpressionList(lexer.TOKEN_RPAREN)
	return exp
}

func (p *Parser) parseIndexExpression(left ast.Expression) ast.Expression {
	exp := &ast.IndexAccess{Token: p.curToken, Left: left}
	p.nextToken()
	exp.Index = p.parseExpression(LOWEST)
	if !p.expectPeek(lexer.TOKEN_RBRACKET) {
		return nil
	}
	return exp
}

func (p *Parser) parseMemberExpression(left ast.Expression) ast.Expression {
	exp := &ast.MemberAccess{Token: p.curToken, Left: left}
	p.nextToken()
	exp.Member = p.curToken.Literal
	return exp
}

func (p *Parser) parseExpressionList(end lexer.TokenType) []ast.Expression {
	list := []ast.Expression{}

	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.peekTokenIs(lexer.TOKEN_COMMA) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}
