package ast

import (
	"fmt"

	"github.com/mql/mql/internal/lexer"
)

type Token = lexer.Token

type Node interface {
	TokenLiteral() string
	String() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

func (p *Program) String() string {
	var out string
	for _, s := range p.Statements {
		out += s.String()
	}
	return out
}

type Identifier struct {
	Token Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) String() string      { return i.Value }

type NullLiteral struct {
	Token Token
}

func (n *NullLiteral) expressionNode()      {}
func (n *NullLiteral) TokenLiteral() string { return n.Token.Literal }
func (n *NullLiteral) String() string       { return "null" }

type BooleanLiteral struct {
	Token Token
	Value bool
}

func (b *BooleanLiteral) expressionNode()      {}
func (b *BooleanLiteral) TokenLiteral() string { return b.Token.Literal }
func (b *BooleanLiteral) String() string {
	if b.Value {
		return "true"
	}
	return "false"
}

type IntegerLiteral struct {
	Token Token
	Value int64
}

func (i *IntegerLiteral) expressionNode()      {}
func (i *IntegerLiteral) TokenLiteral() string { return i.Token.Literal }
func (i *IntegerLiteral) String() string      { return fmt.Sprintf("%d", i.Value) }

type FloatLiteral struct {
	Token Token
	Value float64
}

func (f *FloatLiteral) expressionNode()      {}
func (f *FloatLiteral) TokenLiteral() string { return f.Token.Literal }
func (f *FloatLiteral) String() string      { return fmt.Sprintf("%f", f.Value) }

type StringLiteral struct {
	Token Token
	Value string
}

func (s *StringLiteral) expressionNode()      {}
func (s *StringLiteral) TokenLiteral() string { return s.Token.Literal }
func (s *StringLiteral) String() string       { return fmt.Sprintf("%q", s.Value) }

type ArrayLiteral struct {
	Token    Token
	Elements []Expression
}

func (a *ArrayLiteral) expressionNode()      {}
func (a *ArrayLiteral) TokenLiteral() string { return a.Token.Literal }
func (a *ArrayLiteral) String() string {
	var out string
	out += "["
	for i, e := range a.Elements {
		out += e.String()
		if i < len(a.Elements)-1 {
			out += ", "
		}
	}
	out += "]"
	return out
}

type ObjectLiteral struct {
	Token      Token
	Properties map[string]Expression
}

func (o *ObjectLiteral) expressionNode()      {}
func (o *ObjectLiteral) TokenLiteral() string { return o.Token.Literal }
func (o *ObjectLiteral) String() string {
	var out string
	out += "{"
	i := 0
	for k, v := range o.Properties {
		out += fmt.Sprintf("%q: %s", k, v.String())
		if i < len(o.Properties)-1 {
			out += ", "
		}
		i++
	}
	out += "}"
	return out
}

type FunctionCall struct {
	Token      Token
	Function   Expression
	Arguments  []Expression
}

func (f *FunctionCall) expressionNode()      {}
func (f *FunctionCall) TokenLiteral() string { return f.Token.Literal }
func (f *FunctionCall) String() string {
	var out string
	out += f.Function.String()
	out += "("
	for i, a := range f.Arguments {
		out += a.String()
		if i < len(f.Arguments)-1 {
			out += ", "
		}
	}
	out += ")"
	return out
}

type IndexAccess struct {
	Token     Token
	Left      Expression
	Index     Expression
}

func (i *IndexAccess) expressionNode()      {}
func (i *IndexAccess) TokenLiteral() string { return i.Token.Literal }
func (i *IndexAccess) String() string {
	return fmt.Sprintf("(%s[%s])", i.Left.String(), i.Index.String())
}

type MemberAccess struct {
	Token Token
	Left  Expression
	Member string
}

func (m *MemberAccess) expressionNode()      {}
func (m *MemberAccess) TokenLiteral() string { return m.Token.Literal }
func (m *MemberAccess) String() string {
	return fmt.Sprintf("(%s.%s)", m.Left.String(), m.Member)
}

type PrefixExpression struct {
	Token    Token
	Operator string
	Right    Expression
}

func (p *PrefixExpression) expressionNode()      {}
func (p *PrefixExpression) TokenLiteral() string { return p.Token.Literal }
func (p *PrefixExpression) String() string {
	return fmt.Sprintf("(%s%s)", p.Operator, p.Right.String())
}

type InfixExpression struct {
	Token    Token
	Left     Expression
	Operator string
	Right    Expression
}

func (i *InfixExpression) expressionNode()      {}
func (i *InfixExpression) TokenLiteral() string { return i.Token.Literal }
func (i *InfixExpression) String() string {
	return fmt.Sprintf("(%s %s %s)", i.Left.String(), i.Operator, i.Right.String())
}

type InExpression struct {
	Token    Token
	Left     Expression
	InList   Expression
}

func (i *InExpression) expressionNode()      {}
func (i *InExpression) TokenLiteral() string { return i.Token.Literal }
func (i *InExpression) String() string {
	return fmt.Sprintf("(%s IN %s)", i.Left.String(), i.InList.String())
}

type LikeExpression struct {
	Token    Token
	Left     Expression
	Pattern  StringLiteral
}

func (l *LikeExpression) expressionNode()      {}
func (l *LikeExpression) TokenLiteral() string { return l.Token.Literal }
func (l *LikeExpression) String() string {
	return fmt.Sprintf("(%s LIKE %s)", l.Left.String(), l.Pattern.String())
}

type BetweenExpression struct {
	Token Token
	Left  Expression
	Min   Expression
	Max   Expression
}

func (b *BetweenExpression) expressionNode()      {}
func (b *BetweenExpression) TokenLiteral() string { return b.Token.Literal }
func (b *BetweenExpression) String() string {
	return fmt.Sprintf("(%s BETWEEN %s AND %s)", b.Left.String(), b.Min.String(), b.Max.String())
}

type ExpressionStatement struct {
	Token      Token
	Expression Expression
}

func (es *ExpressionStatement) statementNode()   {}
func (es *ExpressionStatement) TokenLiteral() string { return es.Token.Literal }
func (es *ExpressionStatement) String() string {
	if es.Expression != nil {
		return es.Expression.String() + ";"
	}
	return ""
}

type InitDatabaseStatement struct {
	Token Token
	Name  *Identifier
}

func (id *InitDatabaseStatement) statementNode()   {}
func (id *InitDatabaseStatement) TokenLiteral() string { return id.Token.Literal }
func (id *InitDatabaseStatement) String() string {
	return "INIT DATABASE " + id.Name.String() + ";"
}

type UseStatement struct {
	Token Token
	Name  *Identifier
}

func (u *UseStatement) statementNode()   {}
func (u *UseStatement) TokenLiteral() string { return u.Token.Literal }
func (u *UseStatement) String() string {
	return "USE " + u.Name.String() + ";"
}

type CreateCollectionStatement struct {
	Token Token
	Name  *Identifier
}

func (cc *CreateCollectionStatement) statementNode()   {}
func (cc *CreateCollectionStatement) TokenLiteral() string { return cc.Token.Literal }
func (cc *CreateCollectionStatement) String() string {
	return "CREATE COLLECTION " + cc.Name.String() + ";"
}

type DropCollectionStatement struct {
	Token Token
	Name  *Identifier
}

func (dc *DropCollectionStatement) statementNode()   {}
func (dc *DropCollectionStatement) TokenLiteral() string { return dc.Token.Literal }
func (dc *DropCollectionStatement) String() string {
	return "DROP COLLECTION " + dc.Name.String() + ";"
}

type InsertStatement struct {
	Token       Token
	Collection  *Identifier
	Documents   []*ObjectLiteral
}

func (i *InsertStatement) statementNode()   {}
func (i *InsertStatement) TokenLiteral() string { return i.Token.Literal }
func (i *InsertStatement) String() string {
	var out string
	out += "INSERT INTO " + i.Collection.String() + " {"
	for j, doc := range i.Documents {
		out += doc.String()
		if j < len(i.Documents)-1 {
			out += ", "
		}
	}
	out += "};"
	return out
}

type FindStatement struct {
	Token          Token
	Collection     *Identifier
	Where          Expression
	Select         []Expression
	OrderBy        *OrderByClause
	Limit          *IntegerLiteral
	Offset         *IntegerLiteral
}

func (f *FindStatement) statementNode()   {}
func (f *FindStatement) TokenLiteral() string { return f.Token.Literal }
func (f *FindStatement) String() string {
	var out string
	out += "FIND " + f.Collection.String()
	if f.Where != nil {
		out += " WHERE " + f.Where.String()
	}
	if len(f.Select) > 0 {
		out += " SELECT "
		for i, s := range f.Select {
			out += s.String()
			if i < len(f.Select)-1 {
				out += ", "
			}
		}
	}
	if f.OrderBy != nil {
		out += " " + f.OrderBy.String()
	}
	if f.Limit != nil {
		out += " LIMIT " + f.Limit.String()
	}
	if f.Offset != nil {
		out += " OFFSET " + f.Offset.String()
	}
	out += ";"
	return out
}

type UpdateStatement struct {
	Token      Token
	Collection *Identifier
	Where      Expression
	Set        *ObjectLiteral
}

func (u *UpdateStatement) statementNode()   {}
func (u *UpdateStatement) TokenLiteral() string { return u.Token.Literal }
func (u *UpdateStatement) String() string {
	var out string
	out += "UPDATE " + u.Collection.String()
	if u.Where != nil {
		out += " WHERE " + u.Where.String()
	}
	if u.Set != nil {
		out += " SET " + u.Set.String()
	}
	out += ";"
	return out
}

type DeleteStatement struct {
	Token      Token
	Collection *Identifier
	Where      Expression
}

func (d *DeleteStatement) statementNode()   {}
func (d *DeleteStatement) TokenLiteral() string { return d.Token.Literal }
func (d *DeleteStatement) String() string {
	var out string
	out += "DELETE FROM " + d.Collection.String()
	if d.Where != nil {
		out += " WHERE " + d.Where.String()
	}
	out += ";"
	return out
}

type OrderByClause struct {
	Field     *Identifier
	Direction string
}

func (o *OrderByClause) String() string {
	return "ORDER BY " + o.Field.String() + " " + o.Direction
}

type BeginTransactionStatement struct {
	Token Token
}

func (bt *BeginTransactionStatement) statementNode()   {}
func (bt *BeginTransactionStatement) TokenLiteral() string { return bt.Token.Literal }
func (bt *BeginTransactionStatement) String() string { return "BEGIN;" }

type CommitStatement struct {
	Token Token
}

func (c *CommitStatement) statementNode()   {}
func (c *CommitStatement) TokenLiteral() string { return c.Token.Literal }
func (c *CommitStatement) String() string { return "COMMIT;" }

type RollbackStatement struct {
	Token Token
}

func (r *RollbackStatement) statementNode()   {}
func (r *RollbackStatement) TokenLiteral() string { return r.Token.Literal }
func (r *RollbackStatement) String() string { return "ROLLBACK;" }

type CreateIndexStatement struct {
	Token       Token
	Collection  *Identifier
	Name        *Identifier
	IndexType   *Identifier
	Fields      []*Identifier
	Unique      bool
}

func (ci *CreateIndexStatement) statementNode()   {}
func (ci *CreateIndexStatement) TokenLiteral() string { return ci.Token.Literal }
func (ci *CreateIndexStatement) String() string {
	var out string
	out += "CREATE INDEX " + ci.Name.String() + " ON " + ci.Collection.String() + " ("
	for i, f := range ci.Fields {
		out += f.String()
		if i < len(ci.Fields)-1 {
			out += ", "
		}
	}
	out += ")"
	if ci.IndexType != nil {
		out += " TYPE " + ci.IndexType.String()
	}
	if ci.Unique {
		out += " UNIQUE"
	}
	out += ";"
	return out
}

type ProfileStatement struct {
	Token    Token
	Query    Statement
}

func (p *ProfileStatement) statementNode()   {}
func (p *ProfileStatement) TokenLiteral() string { return p.Token.Literal }
func (p *ProfileStatement) String() string {
	return "PROFILE " + p.Query.String()
}

type ExplainStatement struct {
	Token    Token
	Query    Statement
}

func (e *ExplainStatement) statementNode()   {}
func (e *ExplainStatement) TokenLiteral() string { return e.Token.Literal }
func (e *ExplainStatement) String() string {
	return "EXPLAIN " + e.Query.String()
}

type AssignStatement struct {
	Token Token
	Name  *Identifier
	Value Expression
}

func (a *AssignStatement) statementNode()   {}
func (a *AssignStatement) TokenLiteral() string { return a.Token.Literal }
func (a *AssignStatement) String() string {
	return a.Name.String() + " = " + a.Value.String() + ";"
}

type ClusterStatement struct {
	Token Token
	Operation string
	NodeID    *Identifier
	Address   *Identifier
}

func (c *ClusterStatement) statementNode()    {}
func (c *ClusterStatement) TokenLiteral() string { return c.Token.Literal }
func (c *ClusterStatement) String() string {
	return "CLUSTER " + c.Operation
}

type ClusterStatusStatement struct {
	Token Token
}

func (c *ClusterStatusStatement) statementNode()    {}
func (c *ClusterStatusStatement) TokenLiteral() string { return c.Token.Literal }
func (c *ClusterStatusStatement) String() string {
	return "CLUSTER STATUS"
}

type StartClusterStatement struct {
	Token     Token
	NodeID    *Identifier
	ClusterID *Identifier
	Port      *IntegerLiteral
	Nodes     []*Identifier
}

func (s *StartClusterStatement) statementNode()    {}
func (s *StartClusterStatement) TokenLiteral() string { return s.Token.Literal }
func (s *StartClusterStatement) String() string {
	return "CLUSTER START"
}
