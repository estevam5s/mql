package cluster

import (
	"fmt"
	"sync"
	"time"
)

type Node struct {
	ID        string
	Address   string
	Port      string
	IsLeader  bool
	IsActive  bool
	LastSeen  time.Time
	mu        sync.RWMutex
}

type Cluster struct {
	nodes    map[string]*Node
	leaderID string
	mu       sync.RWMutex
}

func NewCluster() *Cluster {
	return &Cluster{
		nodes: make(map[string]*Node),
	}
}

func (c *Cluster) AddNode(id, address, port string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.nodes[id]; exists {
		return fmt.Errorf("node %s already exists", id)
	}

	c.nodes[id] = &Node{
		ID:       id,
		Address:  address,
		Port:     port,
		IsActive: true,
		LastSeen: time.Now(),
	}

	return nil
}

func (c *Cluster) RemoveNode(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.nodes[id]; !exists {
		return fmt.Errorf("node %s not found", id)
	}

	delete(c.nodes, id)
	return nil
}

func (c *Cluster) GetLeader() *Node {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.leaderID == "" {
		return nil
	}

	return c.nodes[c.leaderID]
}

func (c *Cluster) SetLeader(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.nodes[id]; !exists {
		return fmt.Errorf("node %s not found", id)
	}

	for nodeID, node := range c.nodes {
		node.IsLeader = (nodeID == id)
	}

	c.leaderID = id
	return nil
}

func (c *Cluster) GetNodes() []*Node {
	c.mu.RLock()
	defer c.mu.RUnlock()

	nodes := make([]*Node, 0, len(c.nodes))
	for _, node := range c.nodes {
		nodes = append(nodes, node)
	}

	return nodes
}

func (c *Cluster) GetNode(id string) (*Node, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	node, ok := c.nodes[id]
	return node, ok
}

func (c *Cluster) UpdateHeartbeat(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, ok := c.nodes[id]
	if !ok {
		return fmt.Errorf("node %s not found", id)
	}

	node.LastSeen = time.Now()
	node.IsActive = true
	return nil
}
