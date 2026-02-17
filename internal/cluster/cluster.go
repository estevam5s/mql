package cluster

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"sync"
)

type ClusterManager struct {
	mu           sync.RWMutex
	nodes        map[string]*RaftNode
	localNode    *RaftNode
	dataDir      string
	port         int
	nodeID       string
	clusterID    string
}

type ClusterManagerConfig struct {
	NodeID    string
	ClusterID string
	Nodes     []string
	Port      int
	DataDir   string
}

func NewClusterManager(config *ClusterManagerConfig) *ClusterManager {
	cm := &ClusterManager{
		nodes:     make(map[string]*RaftNode),
		dataDir:   config.DataDir,
		port:      config.Port,
		nodeID:    config.NodeID,
		clusterID: config.ClusterID,
	}
	
	nodeConfig := &ClusterConfig{
		NodeID:   config.NodeID,
		ClusterID: config.ClusterID,
		Nodes:    config.Nodes,
		Port:     config.Port,
		DataDir:  path.Join(config.DataDir, "raft"),
	}
	
	os.MkdirAll(nodeConfig.DataDir, 0755)
	
	cm.localNode = NewRaftNode(nodeConfig)
	SetGlobalNode(cm.localNode)
	cm.nodes[config.NodeID] = cm.localNode
	
	go cm.startClusterHealthCheck()
	
	return cm
}

func (cm *ClusterManager) startClusterHealthCheck() {
	
}

func (cm *ClusterManager) GetNode(nodeID string) (*RaftNode, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	node, ok := cm.nodes[nodeID]
	return node, ok
}

func (cm *ClusterManager) GetLeader() string {
	if cm.localNode != nil {
		return cm.localNode.GetLeaderID()
	}
	return ""
}

func (cm *ClusterManager) IsLeader() bool {
	if cm.localNode != nil {
		return cm.localNode.IsLeader()
	}
	return false
}

func (cm *ClusterManager) SubmitToCluster(command []byte) error {
	if cm.localNode == nil {
		return fmt.Errorf("nó não inicializado")
	}
	
	if !cm.localNode.IsLeader() {
		leader := cm.localNode.GetLeaderID()
		if leader == "" {
			return fmt.Errorf("sem líder disponível")
		}
		return fmt.Errorf("não é líder, líder atual: %s", leader)
	}
	
	return cm.localNode.Submit(command)
}

func (cm *ClusterManager) GetClusterStatus() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	
	status := map[string]interface{}{
		"node_id":    cm.nodeID,
		"cluster_id": cm.clusterID,
		"is_leader":  cm.localNode != nil && cm.localNode.IsLeader(),
		"leader_id":  cm.GetLeader(),
		"nodes":      make([]map[string]interface{}, 0),
	}
	
	if cm.localNode != nil {
		status["raft"] = cm.localNode.GetClusterInfo()
	}
	
	return status
}

func (cm *ClusterManager) GetAllNodes() []*RaftNode {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	
	nodes := make([]*RaftNode, 0, len(cm.nodes))
	for _, node := range cm.nodes {
		nodes = append(nodes, node)
	}
	
	return nodes
}

func (cm *ClusterManager) AddNode(nodeID string, addr string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	
	if _, ok := cm.nodes[nodeID]; ok {
		return fmt.Errorf("nó %s já existe", nodeID)
	}
	
	return nil
}

func (cm *ClusterManager) RemoveNode(nodeID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	
	if _, ok := cm.nodes[nodeID]; !ok {
		return fmt.Errorf("nó %s não encontrado", nodeID)
	}
	
	delete(cm.nodes, nodeID)
	
	if cm.localNode != nil {
		cm.localNode.membership.RemoveNode(nodeID)
	}
	
	return nil
}

func (cm *ClusterManager) Start() error {
	return nil
}

func (cm *ClusterManager) Stop() error {
	return nil
}

func (cm *ClusterManager) JSON() string {
	data, _ := json.Marshal(cm.GetClusterStatus())
	return string(data)
}
