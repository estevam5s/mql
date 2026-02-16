package executor

import (
	"encoding/json"
	"fmt"
	"os"
	"path"

	"github.com/mql/mql/internal/ast"
)

type Executor struct {
	currentDatabase string
	collections    map[string]*Collection
	dataDir        string
}

type Collection struct {
	Name      string
	Documents []map[string]interface{}
	Indexes   map[string]*Index
}

type Index struct {
	Name     string
	Fields   []string
	Unique   bool
	Type     string
}

type Result struct {
	Data    interface{}
	Message string
	Error   error
}

func New() *Executor {
	return &Executor{
		collections: make(map[string]*Collection),
		dataDir:     "./data",
	}
}

func (e *Executor) SetDataDir(dir string) {
	e.dataDir = dir
}

func (e *Executor) LoadDatabase(name string) error {
	e.currentDatabase = name
	dbPath := path.Join(e.dataDir, name)
	
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return nil
	}

	collectionsPath := path.Join(dbPath, "collections")
	entries, err := os.ReadDir(collectionsPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			collFile := path.Join(collectionsPath, name, "data.json")
			data, err := os.ReadFile(collFile)
			if err != nil {
				continue
			}

			var docs []map[string]interface{}
			if err := json.Unmarshal(data, &docs); err == nil {
				e.collections[name] = &Collection{
					Name:      name,
					Documents: docs,
					Indexes:   make(map[string]*Index),
				}
			}
		}
	}

	return nil
}

func (e *Executor) SaveDatabase() error {
	if e.currentDatabase == "" {
		return nil
	}

	dbPath := path.Join(e.dataDir, e.currentDatabase)
	if err := os.MkdirAll(dbPath, 0755); err != nil {
		return err
	}

	collectionsPath := path.Join(dbPath, "collections")
	if err := os.MkdirAll(collectionsPath, 0755); err != nil {
		return err
	}

	for name, coll := range e.collections {
		collPath := path.Join(collectionsPath, name)
		if err := os.MkdirAll(collPath, 0755); err != nil {
			continue
		}

		data, err := json.Marshal(coll.Documents)
		if err != nil {
			continue
		}

		os.WriteFile(path.Join(collPath, "data.json"), data, 0644)
	}

	return nil
}

func (e *Executor) Execute(program *ast.Program) *Result {
	if program == nil || len(program.Statements) == 0 {
		return &Result{Message: "Nenhuma instrução para executar"}
	}

	for _, stmt := range program.Statements {
		result := e.executeStatement(stmt)
		if result.Error != nil {
			return result
		}
		if result.Message != "" && result.Data == nil {
			return result
		}
		if result.Data != nil {
			return result
		}
	}

	e.SaveDatabase()

	return &Result{Message: "OK"}
}

func (e *Executor) executeStatement(stmt ast.Statement) *Result {
	switch s := stmt.(type) {
	case *ast.InitDatabaseStatement:
		return e.executeInitDatabase(s)
	case *ast.UseStatement:
		return e.executeUse(s)
	case *ast.CreateCollectionStatement:
		return e.executeCreateCollection(s)
	case *ast.DropCollectionStatement:
		return e.executeDropCollection(s)
	case *ast.InsertStatement:
		return e.executeInsert(s)
	case *ast.FindStatement:
		return e.executeFind(s)
	case *ast.UpdateStatement:
		return e.executeUpdate(s)
	case *ast.DeleteStatement:
		return e.executeDelete(s)
	case *ast.CreateIndexStatement:
		return e.executeCreateIndex(s)
	case *ast.ExpressionStatement:
		return e.executeExpression(s.Expression)
	default:
		return &Result{Message: fmt.Sprintf("Tipo de instrução não implementado: %T", stmt)}
	}
}

func (e *Executor) executeInitDatabase(s *ast.InitDatabaseStatement) *Result {
	dbName := s.Name.Value
	e.currentDatabase = dbName
	e.collections = make(map[string]*Collection)
	
	dbPath := path.Join(e.dataDir, dbName)
	os.MkdirAll(path.Join(dbPath, "collections"), 0755)
	
	config := map[string]interface{}{
		"name":     dbName,
		"created":  "2026-02-15",
	}
	configData, _ := json.Marshal(config)
	os.WriteFile(path.Join(dbPath, "config.json"), configData, 0644)

	return &Result{Message: fmt.Sprintf("Database '%s' inicializada", dbName)}
}

func (e *Executor) executeUse(s *ast.UseStatement) *Result {
	dbName := s.Name.Value
	
	e.collections = make(map[string]*Collection)
	e.LoadDatabase(dbName)
	
	if len(e.collections) == 0 {
		e.collections = make(map[string]*Collection)
	}

	return &Result{Message: fmt.Sprintf("Usando database '%s'", dbName)}
}

func (e *Executor) executeCreateCollection(s *ast.CreateCollectionStatement) *Result {
	collName := s.Name.Value
	if e.currentDatabase == "" {
		return &Result{Error: fmt.Errorf("nenhuma database selecionada")}
	}
	e.collections[collName] = &Collection{
		Name:      collName,
		Documents: []map[string]interface{}{},
		Indexes:   make(map[string]*Index),
	}
	e.SaveDatabase()
	return &Result{Message: fmt.Sprintf("Collection '%s' criada", collName)}
}

func (e *Executor) executeDropCollection(s *ast.DropCollectionStatement) *Result {
	collName := s.Name.Value
	if _, ok := e.collections[collName]; !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}
	delete(e.collections, collName)
	e.SaveDatabase()
	return &Result{Message: fmt.Sprintf("Collection '%s' removida", collName)}
}

func (e *Executor) executeInsert(s *ast.InsertStatement) *Result {
	collName := s.Collection.Value
	coll, ok := e.collections[collName]
	if !ok {
		e.collections[collName] = &Collection{
			Name:      collName,
			Documents: []map[string]interface{}{},
			Indexes:   make(map[string]*Index),
		}
		coll = e.collections[collName]
	}

	for _, doc := range s.Documents {
		docMap := make(map[string]interface{})
		for k, v := range doc.Properties {
			docMap[k] = e.evalExpression(v)
		}
		coll.Documents = append(coll.Documents, docMap)
	}

	e.SaveDatabase()
	return &Result{Message: fmt.Sprintf("%d documento(s) inserido(s)", len(s.Documents))}
}

func (e *Executor) executeFind(s *ast.FindStatement) *Result {
	collName := s.Collection.Value
	coll, ok := e.collections[collName]
	if !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}

	results := coll.Documents

	if s.Where != nil {
		var filtered []map[string]interface{}
		for _, doc := range results {
			if e.evalCondition(s.Where, doc) {
				filtered = append(filtered, doc)
			}
		}
		results = filtered
	}

	if s.Limit != nil {
		limit := int(s.Limit.Value)
		if len(results) > limit {
			results = results[:limit]
		}
	}

	if s.Offset != nil {
		offset := int(s.Offset.Value)
		if offset < len(results) {
			results = results[offset:]
		} else {
			results = []map[string]interface{}{}
		}
	}

	return &Result{Data: results, Message: fmt.Sprintf("%d documento(s) encontrado(s)", len(results))}
}

func (e *Executor) executeUpdate(s *ast.UpdateStatement) *Result {
	collName := s.Collection.Value
	coll, ok := e.collections[collName]
	if !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}

	count := 0
	for i, doc := range coll.Documents {
		if s.Where == nil || e.evalCondition(s.Where, doc) {
			if s.Set != nil {
				for k, v := range s.Set.Properties {
					doc[k] = e.evalExpression(v)
				}
				coll.Documents[i] = doc
			}
			count++
		}
	}

	e.SaveDatabase()
	return &Result{Message: fmt.Sprintf("%d documento(s) atualizado(s)", count)}
}

func (e *Executor) executeDelete(s *ast.DeleteStatement) *Result {
	collName := s.Collection.Value
	coll, ok := e.collections[collName]
	if !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}

	count := 0
	var remaining []map[string]interface{}
	for _, doc := range coll.Documents {
		if s.Where == nil || e.evalCondition(s.Where, doc) {
			count++
		} else {
			remaining = append(remaining, doc)
		}
	}
	coll.Documents = remaining

	e.SaveDatabase()
	return &Result{Message: fmt.Sprintf("%d documento(s) removido(s)", count)}
}

func (e *Executor) executeCreateIndex(s *ast.CreateIndexStatement) *Result {
	collName := s.Collection.Value
	coll, ok := e.collections[collName]
	if !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}

	index := &Index{
		Name:   s.Name.Value,
		Unique: s.Unique,
		Type:   "BTREE",
	}
	if s.IndexType != nil {
		index.Type = s.IndexType.Value
	}

	for _, f := range s.Fields {
		index.Fields = append(index.Fields, f.Value)
	}

	coll.Indexes[s.Name.Value] = index
	return &Result{Message: fmt.Sprintf("Índice '%s' criado na collection '%s'", s.Name.Value, collName)}
}

func (e *Executor) executeExpression(expr ast.Expression) *Result {
	val := e.evalExpression(expr)
	return &Result{Data: val}
}

func (e *Executor) evalExpression(expr ast.Expression) interface{} {
	if expr == nil {
		return nil
	}

	switch ex := expr.(type) {
	case *ast.Identifier:
		return ex.Value
	case *ast.IntegerLiteral:
		return ex.Value
	case *ast.FloatLiteral:
		return ex.Value
	case *ast.StringLiteral:
		return ex.Value
	case *ast.BooleanLiteral:
		return ex.Value
	case *ast.NullLiteral:
		return nil
	case *ast.ArrayLiteral:
		var arr []interface{}
		for _, el := range ex.Elements {
			arr = append(arr, e.evalExpression(el))
		}
		return arr
	case *ast.ObjectLiteral:
		obj := make(map[string]interface{})
		for k, v := range ex.Properties {
			obj[k] = e.evalExpression(v)
		}
		return obj
	default:
		return nil
	}
}

func (e *Executor) evalCondition(where ast.Expression, doc map[string]interface{}) bool {
	switch c := where.(type) {
	case *ast.InfixExpression:
		left := e.evalExpressionWithDoc(c.Left, doc)
		right := e.evalExpressionWithDoc(c.Right, doc)

		switch c.Operator {
		case "==":
			return left == right
		case "!=":
			return left != right
		case ">":
			return toFloat(left) > toFloat(right)
		case "<":
			return toFloat(left) < toFloat(right)
		case ">=":
			return toFloat(left) >= toFloat(right)
		case "<=":
			return toFloat(left) <= toFloat(right)
		}
	}
	return false
}

func (e *Executor) evalExpressionWithDoc(expr ast.Expression, doc map[string]interface{}) interface{} {
	if ident, ok := expr.(*ast.Identifier); ok {
		if val, exists := doc[ident.Value]; exists {
			return val
		}
	}
	return e.evalExpression(expr)
}

func toFloat(v interface{}) float64 {
	switch n := v.(type) {
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case float32:
		return float64(n)
	case float64:
		return n
	default:
		return 0
	}
}

var _ = fmt.Sprintf
