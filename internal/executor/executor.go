package executor

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/mql/mql/internal/ast"
	"github.com/mql/mql/internal/cluster"
	"github.com/mql/mql/internal/transaction"
)

type Executor struct {
	currentDatabase string
	collections    map[string]*Collection
	dataDir        string
	txnMgr         *transaction.TransactionManager
	currentTxnID   uint64
	txnActive      bool
	versionedData  map[string]map[string]*VersionedDocument
	mu             sync.RWMutex
	clusterMgr     *cluster.ClusterManager
	clusterMode    bool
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

type VersionedDocument struct {
	Value     map[string]interface{}
	Version   int64
	CreatedAt int64
	Deleted   bool
}

type Result struct {
	Data    interface{}
	Message string
	Error   error
}

func New() *Executor {
	return &Executor{
		collections:   make(map[string]*Collection),
		dataDir:      "./data",
		txnMgr:       transaction.NewTransactionManager(),
		versionedData: make(map[string]map[string]*VersionedDocument),
	}
}

func (e *Executor) SetDataDir(dir string) {
	e.dataDir = dir
}

func (e *Executor) StartClusterMode(nodeID string, clusterID string, nodes []string, port int) error {
	e.clusterMode = true
	e.clusterMgr = cluster.NewClusterManager(&cluster.ClusterManagerConfig{
		NodeID:    nodeID,
		ClusterID: clusterID,
		Nodes:     nodes,
		Port:      port,
		DataDir:   e.dataDir,
	})
	return nil
}

func (e *Executor) GetClusterStatus() map[string]interface{} {
	if e.clusterMgr != nil {
		return e.clusterMgr.GetClusterStatus()
	}
	return map[string]interface{}{
		"error": "cluster não iniciado",
	}
}

func (e *Executor) IsClusterLeader() bool {
	if e.clusterMgr != nil {
		return e.clusterMgr.IsLeader()
	}
	return false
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
				e.versionedData[name] = e.convertToVersioned(docs)
			}
		}
	}

	return nil
}

func (e *Executor) convertToVersioned(docs []map[string]interface{}) map[string]*VersionedDocument {
	result := make(map[string]*VersionedDocument)
	for i, doc := range docs {
		key := fmt.Sprintf("%d", i)
		result[key] = &VersionedDocument{
			Value:     doc,
			Version:   1,
			CreatedAt: 0,
			Deleted:   false,
		}
	}
	return result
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
			if e.txnActive {
				e.txnMgr.Rollback(e.currentTxnID)
				e.txnActive = false
				e.currentTxnID = 0
			}
			return result
		}
		if result.Message != "" && result.Data == nil {
			return result
		}
		if result.Data != nil {
			return result
		}
	}

	if !e.txnActive {
		e.SaveDatabase()
	}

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
	case *ast.BeginTransactionStatement:
		return e.executeBeginTransaction(s)
	case *ast.CommitStatement:
		return e.executeCommit(s)
	case *ast.RollbackStatement:
		return e.executeRollback(s)
	case *ast.ClusterStatement:
		return e.executeCluster(s)
	case *ast.ClusterStatusStatement:
		return e.executeClusterStatus(s)
	case *ast.StartClusterStatement:
		return e.executeStartCluster(s)
	case *ast.ExpressionStatement:
		return e.executeExpression(s.Expression)
	default:
		return &Result{Message: fmt.Sprintf("Tipo de instrução não implementado: %T", stmt)}
	}
}

func (e *Executor) executeBeginTransaction(s *ast.BeginTransactionStatement) *Result {
	isolation := transaction.SnapshotIsolation
	txnID, err := e.txnMgr.BeginTransaction(isolation)
	if err != nil {
		return &Result{Error: fmt.Errorf("falha ao iniciar transação: %v", err)}
	}
	e.currentTxnID = txnID
	e.txnActive = true
	return &Result{Message: fmt.Sprintf("Transação %d iniciada", txnID)}
}

func (e *Executor) executeCommit(s *ast.CommitStatement) *Result {
	if !e.txnActive {
		return &Result{Error: fmt.Errorf("nenhuma transação ativa")}
	}

	err := e.txnMgr.Commit(e.currentTxnID)
	if err != nil {
		return &Result{Error: fmt.Errorf("falha ao confirmar transação: %v", err)}
	}

	e.SaveDatabase()

	e.txnActive = false
	e.currentTxnID = 0
	return &Result{Message: "Transação confirmada"}
}

func (e *Executor) executeRollback(s *ast.RollbackStatement) *Result {
	if !e.txnActive {
		return &Result{Error: fmt.Errorf("nenhuma transação ativa")}
	}

	err := e.txnMgr.Rollback(e.currentTxnID)
	if err != nil {
		return &Result{Error: fmt.Errorf("falha ao reverter transação: %v", err)}
	}

	e.txnActive = false
	e.currentTxnID = 0
	return &Result{Message: "Transação revertida"}
}

func (e *Executor) executeCluster(s *ast.ClusterStatement) *Result {
	if e.clusterMgr == nil {
		return &Result{Error: fmt.Errorf("cluster não iniciado. Use CLUSTER START para iniciar.")}
	}
	
	switch s.Operation {
	case "ADD":
		if s.NodeID != nil {
			addr := "localhost:8081"
			if s.Address != nil {
				addr = s.Address.Value
			}
			err := e.clusterMgr.AddNode(s.NodeID.Value, addr)
			if err != nil {
				return &Result{Error: err}
			}
			return &Result{Message: fmt.Sprintf("Nó %s adicionado ao cluster", s.NodeID.Value)}
		}
	case "REMOVE":
		if s.NodeID != nil {
			err := e.clusterMgr.RemoveNode(s.NodeID.Value)
			if err != nil {
				return &Result{Error: err}
			}
			return &Result{Message: fmt.Sprintf("Nó %s removido do cluster", s.NodeID.Value)}
		}
	}
	
	return &Result{Message: fmt.Sprintf("Operação cluster %s não reconhecida", s.Operation)}
}

func (e *Executor) executeClusterStatus(s *ast.ClusterStatusStatement) *Result {
	if e.clusterMgr == nil {
		return &Result{Data: map[string]interface{}{
			"cluster_mode": false,
			"message":     "Cluster não iniciado",
		}}
	}
	
	status := e.clusterMgr.GetClusterStatus()
	status["cluster_mode"] = true
	
	return &Result{Data: status}
}

func (e *Executor) executeStartCluster(s *ast.StartClusterStatement) *Result {
	nodeID := "node1"
	clusterID := "cluster1"
	port := 8080
	nodes := []string{"node1"}
	
	if s.NodeID != nil {
		nodeID = s.NodeID.Value
	}
	if s.ClusterID != nil {
		clusterID = s.ClusterID.Value
	}
	if s.Port != nil {
		port = int(s.Port.Value)
	}
	for _, n := range s.Nodes {
		nodes = append(nodes, n.Value)
	}
	
	err := e.StartClusterMode(nodeID, clusterID, nodes, port)
	if err != nil {
		return &Result{Error: err}
	}
	
	return &Result{Message: fmt.Sprintf("Cluster '%s' iniciado com nó %s na porta %d", clusterID, nodeID, port)}
}

func (e *Executor) executeInitDatabase(s *ast.InitDatabaseStatement) *Result {
	dbName := s.Name.Value
	e.currentDatabase = dbName
	e.collections = make(map[string]*Collection)
	e.versionedData = make(map[string]map[string]*VersionedDocument)
	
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
	e.versionedData = make(map[string]map[string]*VersionedDocument)
	e.LoadDatabase(dbName)
	
	if len(e.collections) == 0 {
		e.collections = make(map[string]*Collection)
		e.versionedData = make(map[string]map[string]*VersionedDocument)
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
	e.versionedData[collName] = make(map[string]*VersionedDocument)
	e.SaveDatabase()
	return &Result{Message: fmt.Sprintf("Collection '%s' criada", collName)}
}

func (e *Executor) executeDropCollection(s *ast.DropCollectionStatement) *Result {
	collName := s.Name.Value
	if _, ok := e.collections[collName]; !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}
	delete(e.collections, collName)
	delete(e.versionedData, collName)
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
		e.versionedData[collName] = make(map[string]*VersionedDocument)
	}

	versionedDocs, ok := e.versionedData[collName]
	if !ok {
		versionedDocs = make(map[string]*VersionedDocument)
		e.versionedData[collName] = versionedDocs
	}

	for _, doc := range s.Documents {
		docMap := make(map[string]interface{})
		for k, v := range doc.Properties {
			docMap[k] = e.evalExpression(v)
		}

		if e.txnActive {
			docKey := e.getDocumentKey(docMap)
			if !e.txnMgr.TryLock(e.currentTxnID, collName, docKey) {
				return &Result{Error: fmt.Errorf("documento bloqueado por outra transação")}
			}
		}

		coll.Documents = append(coll.Documents, docMap)

		docKey := fmt.Sprintf("%d", len(coll.Documents)-1)
		versionedDocs[docKey] = &VersionedDocument{
			Value:     docMap,
			Version:   int64(e.txnMgr.GetGlobalVersion()),
			CreatedAt: 0,
			Deleted:   false,
		}
	}

	if e.txnActive {
		for _, doc := range s.Documents {
			docMap := make(map[string]interface{})
			for k, v := range doc.Properties {
				docMap[k] = e.evalExpression(v)
			}
			docKey := e.getDocumentKey(docMap)
			op := &transaction.Operation{
				Type:       transaction.OpInsert,
				Collection: collName,
				Key:        docKey,
				Value:      docMap,
			}
			e.txnMgr.AddOperation(e.currentTxnID, op)
		}
	}

	if !e.txnActive {
		e.SaveDatabase()
	}

	return &Result{Message: fmt.Sprintf("%d documento(s) inserido(s)", len(s.Documents))}
}

func (e *Executor) getDocumentKey(doc map[string]interface{}) string {
	if id, ok := doc["id"]; ok {
		return fmt.Sprintf("%v", id)
	}
	if cpf, ok := doc["cpf"]; ok {
		return fmt.Sprintf("%v", cpf)
	}
	if cnpj, ok := doc["cnpj"]; ok {
		return fmt.Sprintf("%v", cnpj)
	}
	if sku, ok := doc["sku"]; ok {
		return fmt.Sprintf("%v", sku)
	}
	return ""
}

func (e *Executor) executeFind(s *ast.FindStatement) *Result {
	collName := s.Collection.Value
	coll, ok := e.collections[collName]
	if !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}

	versionedDocs, vok := e.versionedData[collName]
	
	var results []map[string]interface{}

		if e.txnActive && vok {
		snapshotMgr := e.txnMgr.GetSnapshotManager()
		for _, vdoc := range versionedDocs {
			if vdoc.Deleted {
				continue
			}
			if snapshotMgr.IsKeyVisible(e.currentTxnID, uint64(vdoc.Version)) {
				if s.Where == nil || e.evalCondition(s.Where, vdoc.Value) {
					results = append(results, vdoc.Value)
				}
			}
		}
	} else {
		results = coll.Documents
		if s.Where != nil {
			var filtered []map[string]interface{}
			for _, doc := range results {
				if e.evalCondition(s.Where, doc) {
					filtered = append(filtered, doc)
				}
			}
			results = filtered
		}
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

	versionedDocs, vok := e.versionedData[collName]

	count := 0
	updatedDocs := make(map[string]map[string]interface{})

	if e.txnActive && vok {
		for key, vdoc := range versionedDocs {
			if vdoc.Deleted {
				continue
			}
			if s.Where == nil || e.evalCondition(s.Where, vdoc.Value) {
				if !e.txnMgr.TryLock(e.currentTxnID, collName, key) {
					return &Result{Error: fmt.Errorf("documento bloqueado por outra transação")}
				}
				if s.Set != nil {
					for k, v := range s.Set.Properties {
						vdoc.Value[k] = e.evalExpression(v)
					}
					updatedDocs[key] = vdoc.Value
				}
				count++

				op := &transaction.Operation{
					Type:       transaction.OpUpdate,
					Collection: collName,
					Key:        key,
					Value:      vdoc.Value,
					OldValue:  vdoc.Value,
				}
				e.txnMgr.AddOperation(e.currentTxnID, op)
			}
		}
	} else {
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
	}

	if !e.txnActive {
		e.SaveDatabase()
	}

	return &Result{Message: fmt.Sprintf("%d documento(s) atualizado(s)", count)}
}

func (e *Executor) executeDelete(s *ast.DeleteStatement) *Result {
	collName := s.Collection.Value
	coll, ok := e.collections[collName]
	if !ok {
		return &Result{Error: fmt.Errorf("collection '%s' não encontrada", collName)}
	}

	versionedDocs, vok := e.versionedData[collName]

	count := 0

	if e.txnActive && vok {
		for key, vdoc := range versionedDocs {
			if vdoc.Deleted {
				continue
			}
			if s.Where == nil || e.evalCondition(s.Where, vdoc.Value) {
				if !e.txnMgr.TryLock(e.currentTxnID, collName, key) {
					return &Result{Error: fmt.Errorf("documento bloqueado por outra transação")}
				}
				vdoc.Deleted = true
				count++

				op := &transaction.Operation{
					Type:       transaction.OpDelete,
					Collection: collName,
					Key:        key,
					Value:      vdoc.Value,
				}
				e.txnMgr.AddOperation(e.currentTxnID, op)
			}
		}
	} else {
		count = 0
		var remaining []map[string]interface{}
		for _, doc := range coll.Documents {
			if s.Where == nil || e.evalCondition(s.Where, doc) {
				count++
			} else {
				remaining = append(remaining, doc)
			}
		}
		coll.Documents = remaining
	}

	if !e.txnActive {
		e.SaveDatabase()
	}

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
			return e.equals(left, right)
		case "!=":
			return !e.equals(left, right)
		case ">":
			return toFloat(left) > toFloat(right)
		case "<":
			return toFloat(left) < toFloat(right)
		case ">=":
			return toFloat(left) >= toFloat(right)
		case "<=":
			return toFloat(left) <= toFloat(right)
		case "AND", "and", "&&":
			return e.evalCondition(c.Left, doc) && e.evalCondition(c.Right, doc)
		case "OR", "or", "||":
			return e.evalCondition(c.Left, doc) || e.evalCondition(c.Right, doc)
		}
	case *ast.Identifier:
		if val, exists := doc[c.Value]; exists {
			return val != nil && val != false
		}
	}
	return false
}

func (e *Executor) equals(a, b interface{}) bool {
	as := fmt.Sprintf("%v", a)
	bs := fmt.Sprintf("%v", b)
	return strings.EqualFold(as, bs)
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
