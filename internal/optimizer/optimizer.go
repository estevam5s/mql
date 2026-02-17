package optimizer

import (
	"fmt"
	"strings"
	"sync"

	"github.com/mql/mql/internal/ast"
)

type QueryOptimizer struct {
	mu           sync.RWMutex
	indexTracker *IndexTracker
	stats        *QueryStats
}

type IndexTracker struct {
	mu      sync.RWMutex
	indexes map[string]map[string][]string
}

type QueryStats struct {
	mu           sync.RWMutex
	collectionStats map[string]*CollectionStats
}

type CollectionStats struct {
	DocumentCount int64
	IndexSize     int64
	LastUpdated   int64
}

type QueryPlan struct {
	Collection    string
	Operations    []string
	IndexUsed     string
	EstimatedCost float64
	IsSequential  bool
	Optimizations []string
}

func NewQueryOptimizer() *QueryOptimizer {
	return &QueryOptimizer{
		indexTracker: NewIndexTracker(),
		stats:        NewQueryStats(),
	}
}

func NewIndexTracker() *IndexTracker {
	return &IndexTracker{
		indexes: make(map[string]map[string][]string),
	}
}

func NewQueryStats() *QueryStats {
	return &QueryStats{
		collectionStats: make(map[string]*CollectionStats),
	}
}

func (o *QueryOptimizer) OptimizeFind(stmt *ast.FindStatement) *QueryPlan {
	plan := &QueryPlan{
		Collection:    stmt.Collection.Value,
		Operations:    []string{"SCAN"},
		IndexUsed:     "",
		EstimatedCost: 1.0,
		IsSequential:  true,
		Optimizations: []string{},
	}

	if stmt.Where == nil {
		plan.Optimizations = append(plan.Optimizations, "Full collection scan (no filter)")
		return plan
	}

	plan.Operations = []string{"FILTER", "SCAN"}

	field := o.extractFieldFromCondition(stmt.Where)
	if field != "" {
		indexName := o.indexTracker.FindIndex(stmt.Collection.Value, field)
		if indexName != "" {
			plan.IndexUsed = indexName
			plan.Operations = []string{"INDEX_SEEK", "FETCH"}
			plan.EstimatedCost = 0.1
			plan.IsSequential = false
			plan.Optimizations = append(plan.Optimizations, 
				fmt.Sprintf("Using index '%s' on field '%s'", indexName, field))
		} else {
			plan.Optimizations = append(plan.Optimizations, 
				fmt.Sprintf("No index found for field '%s', using sequential scan", field))
		}
	}

	if stmt.Limit != nil {
		plan.Optimizations = append(plan.Optimizations, 
			fmt.Sprintf("Limit: %d documents", stmt.Limit.Value))
	}

	return plan
}

func (o *QueryOptimizer) OptimizeInsert(stmt *ast.InsertStatement) *QueryPlan {
	plan := &QueryPlan{
		Collection:    stmt.Collection.Value,
		Operations:    []string{"INSERT"},
		IndexUsed:     "",
		EstimatedCost: float64(len(stmt.Documents)),
		IsSequential:  false,
		Optimizations: []string{},
	}

	hasUniqueIndex := o.indexTracker.HasUniqueIndex(stmt.Collection.Value)
	if hasUniqueIndex {
		plan.Optimizations = append(plan.Optimizations, "Unique index check required")
		plan.EstimatedCost += 0.5
	}

	plan.Optimizations = append(plan.Optimizations, 
		fmt.Sprintf("Inserting %d documents", len(stmt.Documents)))

	return plan
}

func (o *QueryOptimizer) OptimizeUpdate(stmt *ast.UpdateStatement) *QueryPlan {
	plan := &QueryPlan{
		Collection:    stmt.Collection.Value,
		Operations:    []string{"UPDATE"},
		IndexUsed:     "",
		EstimatedCost: 1.0,
		IsSequential:  true,
		Optimizations: []string{},
	}

	if stmt.Where != nil {
		field := o.extractFieldFromCondition(stmt.Where)
		if field != "" {
			indexName := o.indexTracker.FindIndex(stmt.Collection.Value, field)
			if indexName != "" {
				plan.IndexUsed = indexName
				plan.Operations = []string{"INDEX_SEEK", "UPDATE"}
				plan.EstimatedCost = 0.5
				plan.IsSequential = false
				plan.Optimizations = append(plan.Optimizations, 
					fmt.Sprintf("Using index '%s' to find documents", indexName))
			}
		}
	} else {
		plan.Optimizations = append(plan.Optimizations, "Updating all documents (no filter)")
	}

	return plan
}

func (o *QueryOptimizer) OptimizeDelete(stmt *ast.DeleteStatement) *QueryPlan {
	plan := &QueryPlan{
		Collection:    stmt.Collection.Value,
		Operations:    []string{"DELETE"},
		IndexUsed:     "",
		EstimatedCost: 1.0,
		IsSequential:  true,
		Optimizations: []string{},
	}

	if stmt.Where != nil {
		field := o.extractFieldFromCondition(stmt.Where)
		if field != "" {
			indexName := o.indexTracker.FindIndex(stmt.Collection.Value, field)
			if indexName != "" {
				plan.IndexUsed = indexName
				plan.Operations = []string{"INDEX_SEEK", "DELETE"}
				plan.EstimatedCost = 0.5
				plan.IsSequential = false
				plan.Optimizations = append(plan.Optimizations, 
					fmt.Sprintf("Using index '%s' to find documents", indexName))
			}
		}
	} else {
		plan.Optimizations = append(plan.Optimizations, "Deleting all documents (no filter)")
	}

	return plan
}

func (o *QueryOptimizer) extractFieldFromCondition(expr ast.Expression) string {
	if infix, ok := expr.(*ast.InfixExpression); ok {
		if ident, ok := infix.Left.(*ast.Identifier); ok {
			return ident.Value
		}
	}
	return ""
}

func (o *QueryOptimizer) RegisterIndex(collection, indexName string, fields []string) {
	o.indexTracker.RegisterIndex(collection, indexName, fields)
}

func (it *IndexTracker) RegisterIndex(collection, indexName string, fields []string) {
	it.mu.Lock()
	defer it.mu.Unlock()

	if it.indexes[collection] == nil {
		it.indexes[collection] = make(map[string][]string)
	}

	for _, field := range fields {
		it.indexes[collection][field] = append(it.indexes[collection][field], indexName)
	}
}

func (it *IndexTracker) FindIndex(collection, field string) string {
	it.mu.RLock()
	defer it.mu.RUnlock()

	if indexes, ok := it.indexes[collection]; ok {
		if idxs, ok := indexes[field]; ok && len(idxs) > 0 {
			return idxs[0]
		}
	}
	return ""
}

func (it *IndexTracker) HasUniqueIndex(collection string) bool {
	it.mu.RLock()
	defer it.mu.RUnlock()

	if indexes, ok := it.indexes[collection]; ok {
		for _, idxs := range indexes {
			for range idxs {
				return true
			}
		}
	}
	return false
}

func (it *IndexTracker) GetIndexesForCollection(collection string) []string {
	it.mu.RLock()
	defer it.mu.RUnlock()

	var result []string
	if indexes, ok := it.indexes[collection]; ok {
		seen := make(map[string]bool)
		for _, idxs := range indexes {
			for _, idx := range idxs {
				if !seen[idx] {
					seen[idx] = true
					result = append(result, idx)
				}
			}
		}
	}
	return result
}

func (qs *QueryStats) UpdateCollectionStats(collection string, docCount int64) {
	qs.mu.Lock()
	defer qs.mu.Unlock()

	qs.collectionStats[collection] = &CollectionStats{
		DocumentCount: docCount,
		LastUpdated:   0,
	}
}

func (qs *QueryStats) GetCollectionStats(collection string) *CollectionStats {
	qs.mu.RLock()
	defer qs.mu.RUnlock()

	return qs.collectionStats[collection]
}

func (qp *QueryPlan) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Plan for collection '%s':\n", qp.Collection))
	sb.WriteString(fmt.Sprintf("  Operations: %s\n", strings.Join(qp.Operations, " -> ")))
	sb.WriteString(fmt.Sprintf("  Estimated Cost: %.2f\n", qp.EstimatedCost))
	if qp.IndexUsed != "" {
		sb.WriteString(fmt.Sprintf("  Index Used: %s\n", qp.IndexUsed))
	}
	sb.WriteString("  Optimizations:\n")
	for _, opt := range qp.Optimizations {
		sb.WriteString(fmt.Sprintf("    - %s\n", opt))
	}
	return sb.String()
}
