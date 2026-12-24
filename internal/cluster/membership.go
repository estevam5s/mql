package cluster

import (
	"sync"
)

type Membership struct {
	mu    sync.RWMutex
	nodes []string
}

func NewMembership(nodes []string) *Membership {
	return &Membership{
		nodes: nodes,
	}
}

func (m *Membership) AddNode(nodeID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	for _, n := range m.nodes {
		if n == nodeID {
			return
		}
	}
	
	m.nodes = append(m.nodes, nodeID)
}

func (m *Membership) RemoveNode(nodeID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	result := make([]string, 0)
	for _, n := range m.nodes {
		if n != nodeID {
			result = append(result, n)
		}
	}
	
	m.nodes = result
}

func (m *Membership) GetNodes() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	result := make([]string, len(m.nodes))
	copy(result, m.nodes)
	
	return result
}

func (m *Membership) GetNodeCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	return len(m.nodes)
}

func (m *Membership) IsNodePresent(nodeID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	for _, n := range m.nodes {
		if n == nodeID {
			return true
		}
	}
	
	return false
}
