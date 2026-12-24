package cluster

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path"
	"sync"
	"time"
)

type NodeRole int

const (
	Follower NodeRole = iota
	Candidate
	Leader
)

type RaftNode struct {
	mu            sync.RWMutex
	nodeID        string
	clusterID     string
	role          NodeRole
	currentTerm   int64
	votedFor      string
	lastHeartbeat time.Time
	electionTimer *time.Timer
	heartbeatTimer *time.Timer
	
	log           *RaftLog
	membership    *Membership
	transport     *Transport
	
	dataDir       string
	leaderID      string
	commitIndex   int64
	lastApplied   int64
	
	clusterConfig *ClusterConfig
}

type ClusterConfig struct {
	NodeID     string   `json:"node_id"`
	ClusterID string   `json:"cluster_id"`
	Nodes      []string `json:"nodes"`
	Port       int      `json:"port"`
	DataDir    string   `json:"data_dir"`
}

func NewRaftNode(config *ClusterConfig) *RaftNode {
	rand.Seed(time.Now().UnixNano())
	
	node := &RaftNode{
		nodeID:     config.NodeID,
		clusterID:  config.ClusterID,
		role:      Follower,
		dataDir:   config.DataDir,
		clusterConfig: config,
	}
	
	node.log = NewRaftLog(config.DataDir)
	node.membership = NewMembership(config.Nodes)
	node.transport = NewTransport(config.Port)
	
	node.loadState()
	
	go node.startElectionTimer()
	
	log.Printf("[Raft] Node %s started as follower", node.nodeID)
	
	return node
}

func (n *RaftNode) loadState() {
	stateFile := path.Join(n.dataDir, "state.json")
	if data, err := os.ReadFile(stateFile); err == nil {
		var state struct {
			CurrentTerm int64  `json:"current_term"`
			VotedFor    string `json:"voted_for"`
		}
		if json.Unmarshal(data, &state) == nil {
			n.currentTerm = state.CurrentTerm
			n.votedFor = state.VotedFor
		}
	}
}

func (n *RaftNode) saveState() {
	state := struct {
		CurrentTerm int64  `json:"current_term"`
		VotedFor    string `json:"voted_for"`
	}{
		CurrentTerm: n.currentTerm,
		VotedFor:    n.votedFor,
	}
	data, _ := json.Marshal(state)
	os.WriteFile(path.Join(n.dataDir, "state.json"), data, 0644)
}

func (n *RaftNode) startElectionTimer() {
	duration := time.Duration(150+rand.Intn(150)) * time.Millisecond
	n.electionTimer = time.AfterFunc(duration, func() {
		n.startElection()
	})
}

func (n *RaftNode) resetElectionTimer() {
	if n.electionTimer != nil {
		n.electionTimer.Stop()
	}
	duration := time.Duration(150+rand.Intn(150)) * time.Millisecond
	n.electionTimer = time.AfterFunc(duration, func() {
		n.startElection()
	})
}

func (n *RaftNode) startElection() {
	n.mu.Lock()
	
	if n.role == Leader {
		n.mu.Unlock()
		return
	}
	
	n.role = Candidate
	n.currentTerm++
	n.votedFor = n.nodeID
	n.saveState()
	
	log.Printf("[Raft] Node %s starting election for term %d", n.nodeID, n.currentTerm)
	
	n.mu.Unlock()
	
	votes := 1
	voteCh := make(chan string, len(n.membership.nodes))
	
	for _, nodeID := range n.membership.nodes {
		if nodeID != n.nodeID {
			go func(id string) {
				if n.requestVote(id) {
					voteCh <- id
				}
			}(nodeID)
		}
	}
	
	timeout := time.After(5 * time.Second)
	for i := 0; i < len(n.membership.nodes)-1; i++ {
		select {
		case <-voteCh:
			votes++
			if votes > len(n.membership.nodes)/2 {
				n.becomeLeader()
				return
			}
		case <-timeout:
			return
		}
	}
	
	n.mu.Lock()
	n.role = Follower
	n.mu.Unlock()
}

func (n *RaftNode) requestVote(nodeID string) bool {
	n.mu.RLock()
	req := VoteRequest{
		Term:        n.currentTerm,
		CandidateID: n.nodeID,
		LastLogIndex: n.log.getLastIndex(),
		LastLogTerm:  n.log.getLastTerm(),
	}
	n.mu.RUnlock()
	
	resp, err := n.transport.SendVoteRequest(nodeID, req)
	if err != nil {
		return false
	}
	
	if resp.VoteGranted {
		return true
	}
	
	if resp.Term > n.currentTerm {
		n.mu.Lock()
		n.currentTerm = resp.Term
		n.role = Follower
		n.votedFor = ""
		n.saveState()
		n.mu.Unlock()
	}
	
	return false
}

func (n *RaftNode) becomeLeader() {
	n.mu.Lock()
	n.role = Leader
	n.leaderID = n.nodeID
	log.Printf("[Raft] Node %s became leader for term %d", n.nodeID, n.currentTerm)
	n.mu.Unlock()
	
	if n.heartbeatTimer != nil {
		n.heartbeatTimer.Stop()
	}
	
	n.heartbeatTimer = time.AfterFunc(50*time.Millisecond, func() {
		n.sendHeartbeats()
	})
}

func (n *RaftNode) sendHeartbeats() {
	n.mu.RLock()
	if n.role != Leader {
		n.mu.RUnlock()
		return
	}
	term := n.currentTerm
	n.mu.RUnlock()
	
	for _, nodeID := range n.membership.nodes {
		if nodeID != n.nodeID {
			go n.sendAppendEntries(nodeID, term)
		}
	}
	
	n.mu.Lock()
	if n.heartbeatTimer != nil {
		n.heartbeatTimer.Stop()
	}
	n.heartbeatTimer = time.AfterFunc(50*time.Millisecond, func() {
		n.sendHeartbeats()
	})
	n.mu.Unlock()
}

func (n *RaftNode) sendAppendEntries(nodeID string, term int64) {
	n.mu.RLock()
	req := AppendEntriesRequest{
		Term:         term,
		LeaderID:     n.nodeID,
		PrevLogIndex: n.log.getLastIndex(),
		PrevLogTerm:  n.log.getLastTerm(),
		Entries:      []*LogEntry{},
		LeaderCommit: n.commitIndex,
	}
	n.mu.RUnlock()
	
	resp, err := n.transport.SendAppendEntries(nodeID, req)
	if err != nil {
		return
	}
	
	if resp.Success {
		return
	}
	
	if resp.Term > n.currentTerm {
		n.mu.Lock()
		n.currentTerm = resp.Term
		n.role = Follower
		n.saveState()
		n.mu.Unlock()
	}
}

func (n *RaftNode) HandleVoteRequest(req VoteRequest) VoteResponse {
	n.mu.Lock()
	defer n.mu.Unlock()
	
	if req.Term > n.currentTerm {
		n.currentTerm = req.Term
		n.role = Follower
		n.votedFor = ""
		n.saveState()
	}
	
	if req.Term < n.currentTerm {
		return VoteResponse{Term: n.currentTerm, VoteGranted: false}
	}
	
	if n.votedFor == "" || n.votedFor == req.CandidateID {
		n.votedFor = req.CandidateID
		n.lastHeartbeat = time.Now()
		n.saveState()
		return VoteResponse{Term: n.currentTerm, VoteGranted: true}
	}
	
	return VoteResponse{Term: n.currentTerm, VoteGranted: false}
}

func (n *RaftNode) HandleAppendEntries(req AppendEntriesRequest) AppendEntriesResponse {
	n.mu.Lock()
	defer n.mu.Unlock()
	
	n.lastHeartbeat = time.Now()
	n.resetElectionTimer()
	
	if req.Term < n.currentTerm {
		return AppendEntriesResponse{Term: n.currentTerm, Success: false}
	}
	
	if req.Term > n.currentTerm {
		n.currentTerm = req.Term
		n.role = Follower
		n.saveState()
	}
	
	n.leaderID = req.LeaderID
	
	if len(req.Entries) > 0 {
		n.log.append(req.Entries)
	}
	
	if req.LeaderCommit > n.commitIndex {
		n.commitIndex = req.LeaderCommit
	}
	
	return AppendEntriesResponse{Term: n.currentTerm, Success: true}
}

func (n *RaftNode) Submit(command []byte) error {
	n.mu.RLock()
	if n.role != Leader {
		n.mu.RUnlock()
		return fmt.Errorf("não é líder")
	}
	term := n.currentTerm
	n.mu.RUnlock()
	
	entry := &LogEntry{
		Term:    term,
		Command: command,
	}
	
	n.log.append([]*LogEntry{entry})
	
	replicated := 1
	for _, nodeID := range n.membership.nodes {
		if nodeID != n.nodeID {
			go func(id string) {
				n.mu.RLock()
				req := AppendEntriesRequest{
					Term:         term,
					LeaderID:     n.nodeID,
					PrevLogIndex: n.log.getLastIndex() - 1,
					PrevLogTerm:  n.log.getLastTerm(),
					Entries:      []*LogEntry{entry},
					LeaderCommit: n.commitIndex,
				}
				n.mu.RUnlock()
				
				resp, _ := n.transport.SendAppendEntries(id, req)
				if resp.Success {
					replicated++
				}
			}(nodeID)
		}
	}
	
	return nil
}

func (n *RaftNode) GetRole() NodeRole {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.role
}

func (n *RaftNode) GetLeaderID() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.leaderID
}

func (n *RaftNode) GetTerm() int64 {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.currentTerm
}

func (n *RaftNode) IsLeader() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.role == Leader
}

func (n *RaftNode) GetClusterInfo() map[string]interface{} {
	n.mu.RLock()
	defer n.mu.RUnlock()
	
	return map[string]interface{}{
		"node_id":    n.nodeID,
		"role":       n.role.String(),
		"term":       n.currentTerm,
		"leader_id":  n.leaderID,
		"commit_idx": n.commitIndex,
		"cluster":    n.membership.nodes,
	}
}

func (r NodeRole) String() string {
	switch r {
	case Follower:
		return "Follower"
	case Candidate:
		return "Candidate"
	case Leader:
		return "Leader"
	default:
		return "Unknown"
	}
}
