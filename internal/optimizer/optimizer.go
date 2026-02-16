package optimizer

import (
	"fmt"
	"strings"
)

type QueryPlan struct {
	Operations []Operation
	Cost       float64
}

type Operation struct {
	Type      string
	Target    string
	Condition string
	Index     string
}

type Optimizer struct {
	indexes map[string]map[string]bool
}

func NewOptimizer() *Optimizer {
	return &Optimizer{
		indexes: make(map[string]map[string]bool),
	}
}

func (o *Optimizer) RegisterIndex(collection, field string) {
	if _, ok := o.indexes[collection]; !ok {
		o.indexes[collection] = make(map[string]bool)
	}
	o.indexes[collection][field] = true
}

func (o *Optimizer) Optimize(query string) (*QueryPlan, error) {
	plan := &QueryPlan{
		Operations: make([]Operation, 0),
	}

	query = strings.TrimSpace(strings.ToUpper(query))

	if strings.HasPrefix(query, "FIND") {
		return o.optimizeFind(query, plan)
	}

	return plan, nil
}

func (o *Optimizer) optimizeFind(query string, plan *QueryPlan) (*QueryPlan, error) {
	parts := strings.Split(query, " ")
	if len(parts) < 2 {
		return plan, fmt.Errorf("invalid FIND query")
	}

	collection := parts[1]
	op := Operation{Type: "SCAN", Target: collection}

	if idx := strings.Index(query, "WHERE"); idx != -1 {
		whereClause := query[idx+5:]
		op.Type = "INDEX_SCAN"
		
		if fields, ok := o.indexes[collection]; ok {
			for field := range fields {
				if strings.Contains(whereClause, field) {
					op.Index = field
					op.Type = "INDEX_SEEK"
					break
				}
			}
		}
		
		op.Condition = strings.TrimSpace(whereClause)
	}

	if strings.Contains(query, "LIMIT") {
		op.Type = "LIMIT"
	}

	plan.Operations = append(plan.Operations, op)
	plan.Cost = calculateCost(op)

	return plan, nil
}

func calculateCost(op Operation) float64 {
	switch op.Type {
	case "INDEX_SEEK":
		return 1.0
	case "INDEX_SCAN":
		return 10.0
	case "SCAN":
		return 100.0
	case "LIMIT":
		return 0.1
	default:
		return 1.0
	}
}

func (o *Optimizer) Explain(query string) (string, error) {
	plan, err := o.Optimize(query)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("Query Plan:\n")
	sb.WriteString(fmt.Sprintf("Total Cost: %.2f\n\n", plan.Cost))

	for i, op := range plan.Operations {
		sb.WriteString(fmt.Sprintf("Step %d:\n", i+1))
		sb.WriteString(fmt.Sprintf("  Type: %s\n", op.Type))
		sb.WriteString(fmt.Sprintf("  Target: %s\n", op.Target))
		if op.Index != "" {
			sb.WriteString(fmt.Sprintf("  Index: %s\n", op.Index))
		}
		if op.Condition != "" {
			sb.WriteString(fmt.Sprintf("  Condition: %s\n", op.Condition))
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}
