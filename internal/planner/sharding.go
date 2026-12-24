package planner

import (
	"fmt"
	"hash/fnv"
	"sync"

	"github.com/mql/mql/internal/ast"
)

type Shard struct {
	ID       string
	Nodes    []string
	DataSize int64
	DocCount int64
}

type ShardPlan struct {
	TargetShard  string
	TargetNodes  []string
	Operations   []string
	IsLocal      bool
	RequiresMerge bool
}

type ShardPlanner struct {
	mu          sync.RWMutex
	shards      map[string]*Shard
	numShards   int
	shardKey    string
}

func NewShardPlanner(numShards int) *ShardPlanner {
	shards := make(map[string]*Shard)
	for i := 0; i < numShards; i++ {
		shardID := fmt.Sprintf("shard-%d", i)
		shards[shardID] = &Shard{
			ID:       shardID,
			Nodes:    []string{},
			DataSize: 0,
			DocCount: 0,
		}
	}

	return &ShardPlanner{
		shards:   shards,
		numShards: numShards,
	}
}

func (sp *ShardPlanner) SetShardKey(key string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	sp.shardKey = key
}

func (sp *ShardPlanner) SetShardNodes(shardID string, nodes []string) error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	shard, ok := sp.shards[shardID]
	if !ok {
		return fmt.Errorf("shard %s não encontrado", shardID)
	}

	shard.Nodes = nodes
	return nil
}

func (sp *ShardPlanner) PlanInsert(collection string, documents []map[string]interface{}) []*ShardPlan {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	plans := make([]*ShardPlan, len(documents))

	for i, doc := range documents {
		shardID := sp.getShardForDocument(doc)
		shard := sp.shards[shardID]

		plans[i] = &ShardPlan{
			TargetShard:  shardID,
			TargetNodes:  shard.Nodes,
			Operations:   []string{"INSERT", "REPLICATE"},
			IsLocal:      len(shard.Nodes) == 1,
			RequiresMerge: false,
		}
	}

	return plans
}

func (sp *ShardPlanner) PlanFind(collection string, filter map[string]interface{}) []*ShardPlan {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	var plans []*ShardPlan

	if sp.shardKey != "" {
		if shardValue, ok := filter[sp.shardKey]; ok {
			shardID := sp.getShardForKey(shardValue)
			shard := sp.shards[shardID]

			plans = append(plans, &ShardPlan{
				TargetShard:  shardID,
				TargetNodes:  shard.Nodes,
				Operations:   []string{"QUERY", "LOCAL"},
				IsLocal:      true,
				RequiresMerge: false,
			})
			return plans
		}
	}

	for shardID, shard := range sp.shards {
		plans = append(plans, &ShardPlan{
			TargetShard:  shardID,
			TargetNodes:  shard.Nodes,
			Operations:   []string{"QUERY", "DISTRIBUTED"},
			IsLocal:      false,
			RequiresMerge: len(sp.shards) > 1,
		})
	}

	return plans
}

func (sp *ShardPlanner) PlanUpdate(collection string, filter map[string]interface{}) []*ShardPlan {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	var plans []*ShardPlan

	if sp.shardKey != "" {
		if shardValue, ok := filter[sp.shardKey]; ok {
			shardID := sp.getShardForKey(shardValue)
			shard := sp.shards[shardID]

			plans = append(plans, &ShardPlan{
				TargetShard:  shardID,
				TargetNodes:  shard.Nodes,
				Operations:   []string{"UPDATE", "LOCAL"},
				IsLocal:      true,
				RequiresMerge: false,
			})
			return plans
		}
	}

	for shardID, shard := range sp.shards {
		plans = append(plans, &ShardPlan{
			TargetShard:  shardID,
			TargetNodes:  shard.Nodes,
			Operations:   []string{"UPDATE", "DISTRIBUTED"},
			IsLocal:      false,
			RequiresMerge: false,
		})
	}

	return plans
}

func (sp *ShardPlanner) PlanDelete(collection string, filter map[string]interface{}) []*ShardPlan {
	return sp.PlanUpdate(collection, filter)
}

func (sp *ShardPlanner) getShardForDocument(doc map[string]interface{}) string {
	if sp.shardKey == "" {
		return "shard-0"
	}

	if value, ok := doc[sp.shardKey]; ok {
		return sp.getShardForKey(value)
	}

	return "shard-0"
}

func (sp *ShardPlanner) getShardForKey(key interface{}) string {
	h := fnv.New64a()
	h.Write([]byte(fmt.Sprintf("%v", key)))
	hash := h.Sum64()

	shardNum := int(hash) % sp.numShards
	return fmt.Sprintf("shard-%d", shardNum)
}

func (sp *ShardPlanner) GetShardInfo() map[string]interface{} {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	info := make(map[string]interface{})
	info["num_shards"] = sp.numShards
	info["shard_key"] = sp.shardKey

	shards := make([]map[string]interface{}, 0)
	for _, shard := range sp.shards {
		shards = append(shards, map[string]interface{}{
			"id":        shard.ID,
			"nodes":     shard.Nodes,
			"doc_count": shard.DocCount,
			"data_size": shard.DataSize,
		})
	}
	info["shards"] = shards

	return info
}

func (sp *ShardPlanner) Rebalance() error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	totalDocs := int64(0)
	for _, shard := range sp.shards {
		totalDocs += shard.DocCount
	}

	docsPerShard := totalDocs / int64(sp.numShards)
	remainder := totalDocs % int64(sp.numShards)

	for i := 0; i < sp.numShards; i++ {
		shardID := fmt.Sprintf("shard-%d", i)
		sp.shards[shardID].DocCount = docsPerShard
		if int64(i) < remainder {
			sp.shards[shardID].DocCount++
		}
	}

	return nil
}

func (sp *ShardPlanner) AddShard(shardID string, nodes []string) error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if _, exists := sp.shards[shardID]; exists {
		return fmt.Errorf("shard %s já existe", shardID)
	}

	sp.shards[shardID] = &Shard{
		ID:       shardID,
		Nodes:    nodes,
		DataSize: 0,
		DocCount: 0,
	}
	sp.numShards++

	return nil
}

func (sp *ShardPlanner) RemoveShard(shardID string) error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if _, exists := sp.shards[shardID]; !exists {
		return fmt.Errorf("shard %s não encontrado", shardID)
	}

	delete(sp.shards, shardID)
	sp.numShards--

	return nil
}

type DistributedPlanner struct {
	shardPlanner *ShardPlanner
}

func NewDistributedPlanner(numShards int) *DistributedPlanner {
	return &DistributedPlanner{
		shardPlanner: NewShardPlanner(numShards),
	}
}

func (dp *DistributedPlanner) PlanInsert(stmt *ast.InsertStatement) []*ShardPlan {
	docs := make([]map[string]interface{}, len(stmt.Documents))
	for i, doc := range stmt.Documents {
		docMap := make(map[string]interface{})
		for k, v := range doc.Properties {
			docMap[k] = v
		}
		docs[i] = docMap
	}

	return dp.shardPlanner.PlanInsert(stmt.Collection.Value, docs)
}

func (dp *DistributedPlanner) PlanFind(stmt *ast.FindStatement) []*ShardPlan {
	filter := make(map[string]interface{})
	if stmt.Where != nil {
		if infix, ok := stmt.Where.(*ast.InfixExpression); ok {
			if ident, ok := infix.Left.(*ast.Identifier); ok {
				filter[ident.Value] = infix.Right
			}
		}
	}

	return dp.shardPlanner.PlanFind(stmt.Collection.Value, filter)
}

func (dp *DistributedPlanner) GetShardInfo() map[string]interface{} {
	return dp.shardPlanner.GetShardInfo()
}

func (dp *DistributedPlanner) SetShardKey(key string) {
	dp.shardPlanner.SetShardKey(key)
}
