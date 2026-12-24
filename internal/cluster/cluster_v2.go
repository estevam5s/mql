package cluster

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path"
	"sync"
	"time"
)

type HighAvailabilityConfig struct {
	HeartbeatInterval   time.Duration
	ElectionTimeoutMin  time.Duration
	ElectionTimeoutMax  time.Duration
	MaxRetries          int
	RetryInterval       time.Duration
	HealthCheckInterval time.Duration
}

type NodeHealth struct {
	NodeID        string    `json:"node_id"`
	Status        string    `json:"status"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	FailCount     int       `json:"fail_count"`
	Latency       int64     `json:"latency"`
}

type ClusterManagerV2 struct {
	mu                sync.RWMutex
	nodes             map[string]*RaftNode
	localNode         *RaftNode
	dataDir           string
	port              int
	nodeID            string
	clusterID         string
	nodeHealth        map[string]*NodeHealth
	haConfig          *HighAvailabilityConfig
	healthMonitorDone chan bool
	clusterListeners  []ClusterListener
	metrics           *ClusterMetrics
}

type ClusterListener interface {
	OnNodeJoin(nodeID string)
	OnNodeLeave(nodeID string)
	OnLeaderChange(oldLeader, newLeader string)
	OnHealthChange(nodeID string, healthy bool)
}

type ClusterMetrics struct {
	mu                sync.RWMutex
	TotalRequests     int64
	SuccessfulReqs    int64
	FailedReqs        int64
	AvgLatency       int64
	LeaderChanges     int64
	NodeFailures     int64
	LastUpdated      time.Time
}

type ClusterManagerV2Config struct {
	NodeID           string
	ClusterID        string
	Nodes            []string
	Port             int
	DataDir          string
	HeartbeatInterval time.Duration
	ElectionTimeout   time.Duration
}

func NewClusterManagerV2(config *ClusterManagerV2Config) *ClusterManagerV2 {
	haConfig := &HighAvailabilityConfig{
		HeartbeatInterval:   50 * time.Millisecond,
		ElectionTimeoutMin:  150 * time.Millisecond,
		ElectionTimeoutMax:  300 * time.Millisecond,
		MaxRetries:          3,
		RetryInterval:       100 * time.Millisecond,
		HealthCheckInterval: 5 * time.Second,
	}

	cm := &ClusterManagerV2{
		nodes:            make(map[string]*RaftNode),
		dataDir:          config.DataDir,
		port:             config.Port,
		nodeID:           config.NodeID,
		clusterID:        config.ClusterID,
		nodeHealth:       make(map[string]*NodeHealth),
		haConfig:         haConfig,
		healthMonitorDone: make(chan bool),
		clusterListeners: make([]ClusterListener, 0),
		metrics:          &ClusterMetrics{},
	}

	nodeConfig := &ClusterConfig{
		NodeID:    config.NodeID,
		ClusterID: config.ClusterID,
		Nodes:     config.Nodes,
		Port:      config.Port,
		DataDir:   path.Join(config.DataDir, "raft"),
	}

	os.MkdirAll(nodeConfig.DataDir, 0755)

	cm.localNode = NewRaftNode(nodeConfig)
	SetGlobalNode(cm.localNode)
	cm.nodes[config.NodeID] = cm.localNode

	cm.nodeHealth[config.NodeID] = &NodeHealth{
		NodeID:        config.NodeID,
		Status:        "healthy",
		LastHeartbeat: time.Now(),
		FailCount:     0,
		Latency:       0,
	}

	go cm.startHealthMonitor()
	go cm.startMetricsCollector()

	log.Printf("[ClusterV2] Cluster '%s' initialized with node '%s'", config.ClusterID, config.NodeID)

	return cm
}

func (cm *ClusterManagerV2) startHealthMonitor() {
	ticker := time.NewTicker(cm.haConfig.HealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			cm.checkNodesHealth()
		case <-cm.healthMonitorDone:
			return
		}
	}
}

func (cm *ClusterManagerV2) checkNodesHealth() {
	cm.mu.RLock()
	localNode := cm.localNode
	cm.mu.RUnlock()

	if localNode == nil {
		return
	}

	currentLeader := localNode.GetLeaderID()
	currentRole := localNode.GetRole()

	for _, node := range cm.nodes {
		nodeID := node.nodeID

		health, exists := cm.nodeHealth[nodeID]
		if !exists {
			cm.nodeHealth[nodeID] = &NodeHealth{
				NodeID:        nodeID,
				Status:        "healthy",
				LastHeartbeat: time.Now(),
				FailCount:     0,
			}
			continue
		}

		timeSinceHeartbeat := time.Since(health.LastHeartbeat)
		if timeSinceHeartbeat > cm.haConfig.HealthCheckInterval*2 {
			health.FailCount++
			if health.FailCount >= cm.haConfig.MaxRetries {
				health.Status = "unhealthy"
				log.Printf("[ClusterV2] Node '%s' marked as unhealthy (failures: %d)", nodeID, health.FailCount)
				cm.notifyHealthChange(nodeID, false)
			}
		} else {
			if health.FailCount > 0 {
				health.FailCount--
				if health.FailCount == 0 {
					health.Status = "healthy"
					cm.notifyHealthChange(nodeID, true)
				}
			}
		}
	}

	newLeader := localNode.GetLeaderID()
	if currentLeader != newLeader && newLeader != "" {
		cm.metrics.mu.Lock()
		cm.metrics.LeaderChanges++
		cm.metrics.mu.Unlock()
		cm.notifyLeaderChange(currentLeader, newLeader)
	}

	log.Printf("[ClusterV2] Status - Role: %s, Leader: %s, Nodes: %d",
		currentRole.String(), newLeader, len(cm.nodes))
}

func (cm *ClusterManagerV2) startMetricsCollector() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			cm.metrics.mu.Lock()
			cm.metrics.LastUpdated = time.Now()
			cm.metrics.mu.Unlock()
		}
	}
}

func (cm *ClusterManagerV2) GetMetrics() map[string]interface{} {
	cm.metrics.mu.RLock()
	defer cm.metrics.mu.RUnlock()

	cm.mu.RLock()
	defer cm.mu.RUnlock()

	return map[string]interface{}{
		"total_requests":   cm.metrics.TotalRequests,
		"successful_req":   cm.metrics.SuccessfulReqs,
		"failed_req":      cm.metrics.FailedReqs,
		"avg_latency":     cm.metrics.AvgLatency,
		"leader_changes":  cm.metrics.LeaderChanges,
		"node_failures":   cm.metrics.NodeFailures,
		"last_updated":    cm.metrics.LastUpdated,
		"cluster_size":    len(cm.nodes),
		"healthy_nodes":   cm.countHealthyNodes(),
	}
}

func (cm *ClusterManagerV2) countHealthyNodes() int {
	count := 0
	for _, health := range cm.nodeHealth {
		if health.Status == "healthy" {
			count++
		}
	}
	return count
}

func (cm *ClusterManagerV2) RecordRequest(success bool, latency int64) {
	cm.metrics.mu.Lock()
	defer cm.metrics.mu.Unlock()

	cm.metrics.TotalRequests++
	if success {
		cm.metrics.SuccessfulReqs++
	} else {
		cm.metrics.FailedReqs++
	}

	avgLatency := cm.metrics.AvgLatency
	totalReqs := cm.metrics.TotalRequests
	cm.metrics.AvgLatency = (avgLatency*(totalReqs-1) + latency) / totalReqs
}

func (cm *ClusterManagerV2) AddListener(listener ClusterListener) {
	cm.clusterListeners = append(cm.clusterListeners, listener)
}

func (cm *ClusterManagerV2) notifyLeaderChange(oldLeader, newLeader string) {
	for _, listener := range cm.clusterListeners {
		listener.OnLeaderChange(oldLeader, newLeader)
	}
}

func (cm *ClusterManagerV2) notifyHealthChange(nodeID string, healthy bool) {
	for _, listener := range cm.clusterListeners {
		listener.OnHealthChange(nodeID, healthy)
	}
}

func (cm *ClusterManagerV2) GetNode(nodeID string) (*RaftNode, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	node, ok := cm.nodes[nodeID]
	return node, ok
}

func (cm *ClusterManagerV2) GetLeader() string {
	if cm.localNode != nil {
		return cm.localNode.GetLeaderID()
	}
	return ""
}

func (cm *ClusterManagerV2) IsLeader() bool {
	if cm.localNode != nil {
		return cm.localNode.IsLeader()
	}
	return false
}

func (cm *ClusterManagerV2) IsHealthy() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	localHealth, ok := cm.nodeHealth[cm.nodeID]
	if !ok {
		return false
	}

	return localHealth.Status == "healthy"
}

func (cm *ClusterManagerV2) SubmitToCluster(command []byte) error {
	if cm.localNode == nil {
		return fmt.Errorf("nó não inicializado")
	}

	startTime := time.Now()

	if !cm.localNode.IsLeader() {
		leader := cm.localNode.GetLeaderID()
		if leader == "" {
			cm.RecordRequest(false, 0)
			return fmt.Errorf("sem líder disponível")
		}
		cm.RecordRequest(false, 0)
		return fmt.Errorf("não é líder, líder atual: %s", leader)
	}

	err := cm.localNode.Submit(command)
	latency := time.Since(startTime).Milliseconds()

	if err != nil {
		cm.RecordRequest(false, latency)
		return err
	}

	cm.RecordRequest(true, latency)
	return nil
}

func (cm *ClusterManagerV2) GetClusterStatus() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	healthyNodes := 0
	for _, health := range cm.nodeHealth {
		if health.Status == "healthy" {
			healthyNodes++
		}
	}

	status := map[string]interface{}{
		"node_id":         cm.nodeID,
		"cluster_id":      cm.clusterID,
		"is_leader":       cm.localNode != nil && cm.localNode.IsLeader(),
		"leader_id":       cm.GetLeader(),
		"cluster_size":    len(cm.nodes),
		"healthy_nodes":   healthyNodes,
		"is_healthy":      cm.IsHealthy(),
		"quorum":          len(cm.nodes)/2 + 1,
		"quorum_met":      healthyNodes >= len(cm.nodes)/2+1,
		"metrics":         cm.GetMetrics(),
		"node_health":     cm.nodeHealth,
	}

	if cm.localNode != nil {
		status["raft"] = cm.localNode.GetClusterInfo()
	}

	return status
}

func (cm *ClusterManagerV2) GetAllNodes() []*RaftNode {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	nodes := make([]*RaftNode, 0, len(cm.nodes))
	for _, node := range cm.nodes {
		nodes = append(nodes, node)
	}

	return nodes
}

func (cm *ClusterManagerV2) AddNode(nodeID string, addr string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, ok := cm.nodes[nodeID]; ok {
		return fmt.Errorf("nó %s já existe", nodeID)
	}

	cm.nodeHealth[nodeID] = &NodeHealth{
		NodeID:        nodeID,
		Status:        "joining",
		LastHeartbeat: time.Now(),
		FailCount:     0,
	}

	for _, listener := range cm.clusterListeners {
		listener.OnNodeJoin(nodeID)
	}

	log.Printf("[ClusterV2] Node '%s' joining cluster", nodeID)
	return nil
}

func (cm *ClusterManagerV2) RemoveNode(nodeID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, ok := cm.nodes[nodeID]; !ok {
		return fmt.Errorf("nó %s não encontrado", nodeID)
	}

	delete(cm.nodes, nodeID)
	delete(cm.nodeHealth, nodeID)

	if cm.localNode != nil {
		cm.localNode.membership.RemoveNode(nodeID)
	}

	for _, listener := range cm.clusterListeners {
		listener.OnNodeLeave(nodeID)
	}

	log.Printf("[ClusterV2] Node '%s' removed from cluster", nodeID)
	return nil
}

func (cm *ClusterManagerV2) Start() error {
	return nil
}

func (cm *ClusterManagerV2) Stop() error {
	close(cm.healthMonitorDone)
	return nil
}

func (cm *ClusterManagerV2) JSON() string {
	data, _ := json.Marshal(cm.GetClusterStatus())
	return string(data)
}
