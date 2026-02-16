package planner

import (
	"fmt"
	"strings"
)

type PlanNode struct {
	NodeType  string
	Children  []*PlanNode
	Details   map[string]interface{}
	Cost      float64
	Rows      int64
}

type QueryPlanner struct {
	collectionStats map[string]CollectionStats
}

type CollectionStats struct {
	TotalDocs  int64
	AvgDocSize int64
	Indexes    []string
}

func NewQueryPlanner() *QueryPlanner {
	return &QueryPlanner{
		collectionStats: make(map[string]CollectionStats),
	}
}

func (p *QueryPlanner) SetCollectionStats(collection string, stats CollectionStats) {
	p.collectionStats[collection] = stats
}

func (p *QueryPlanner) CreatePlan(query string) (*PlanNode, error) {
	query = strings.TrimSpace(strings.ToUpper(query))

	if strings.HasPrefix(query, "FIND") {
		return p.planFind(query)
	}

	if strings.HasPrefix(query, "INSERT") {
		return p.planInsert(query)
	}

	if strings.HasPrefix(query, "UPDATE") {
		return p.planUpdate(query)
	}

	if strings.HasPrefix(query, "DELETE") {
		return p.planDelete(query)
	}

	return nil, fmt.Errorf("unsupported query type")
}

func (p *QueryPlanner) planFind(query string) (*PlanNode, error) {
	root := &PlanNode{
		NodeType: "PROJECT",
		Children: []*PlanNode{},
		Details:  make(map[string]interface{}),
		Cost:     1.0,
	}

	parts := strings.Fields(query)
	if len(parts) < 2 {
		return root, fmt.Errorf("invalid query")
	}

	collection := parts[1]
	root.Details["collection"] = collection

	stats := p.collectionStats[collection]
	root.Rows = stats.TotalDocs
	root.Cost = float64(stats.TotalDocs)

	if strings.Contains(query, "WHERE") {
		whereNode := &PlanNode{
			NodeType: "FILTER",
			Details: map[string]interface{}{
				"condition": "where clause",
			},
			Cost: root.Cost * 0.1,
		}
		root.Children = append(root.Children, whereNode)
		root.Cost += whereNode.Cost
	}

	scanNode := &PlanNode{
		NodeType: "SCAN",
		Details: map[string]interface{}{
			"target": collection,
		},
		Rows: stats.TotalDocs,
		Cost: float64(stats.TotalDocs),
	}
	root.Children = append(root.Children, scanNode)

	return root, nil
}

func (p *QueryPlanner) planInsert(query string) (*PlanNode, error) {
	return &PlanNode{
		NodeType: "INSERT",
		Details: map[string]interface{}{
			"type": "write",
		},
		Cost: 10.0,
		Rows: 1,
	}, nil
}

func (p *QueryPlanner) planUpdate(query string) (*PlanNode, error) {
	return &PlanNode{
		NodeType: "UPDATE",
		Details: map[string]interface{}{
			"type": "write",
		},
		Cost: 20.0,
		Rows: 1,
	}, nil
}

func (p *QueryPlanner) planDelete(query string) (*PlanNode, error) {
	return &PlanNode{
		NodeType: "DELETE",
		Details: map[string]interface{}{
			"type": "write",
		},
		Cost: 15.0,
		Rows: 1,
	}, nil
}

func (p *QueryPlanner) String(node *PlanNode, indent int) string {
	var sb strings.Builder
	prefix := strings.Repeat("  ", indent)
	sb.WriteString(fmt.Sprintf("%s%s (cost=%.2f, rows=%d)\n", prefix, node.NodeType, node.Cost, node.Rows))

	for _, child := range node.Children {
		sb.WriteString(p.String(child, indent+1))
	}

	return sb.String()
}
