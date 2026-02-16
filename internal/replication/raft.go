package replication

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"sync"
	"time"
)

type NodeID string

type Role int

const (
	Follower Role = iota
	Candidate
	Leader
)

type Node struct {
	ID        NodeID
	Address   string
	Role      Role
	Term      uint64
	VotedFor  NodeID
	Log       []LogEntry
	CommitIndex uint64
	lastApplied uint64

	leaderID   NodeID
	votes      map[NodeID]bool

	mu         sync.RWMutex
	cluster    *Cluster
	transport  *Transport
	stopCh     chan struct{}
}

type LogEntry struct {
	Term    uint64
	Index   uint64
	Command Command
}

type Command struct {
	Type  string
	Key   string
	Value []byte
}

type Cluster struct {
	nodes     map[NodeID]*Node
	localNode *Node
	mu        sync.RWMutex
}

type Transport struct {
	cluster *Cluster
}

func NewCluster() *Cluster {
	return &Cluster{
		nodes: make(map[NodeID]*Node),
	}
}

func (c *Cluster) AddNode(id NodeID, address string) *Node {
	node := &Node{
		ID:       id,
		Address:  address,
		Role:     Follower,
		Term:     0,
		VotedFor: "",
		Log:      make([]LogEntry, 0),
		leaderID: "",
		votes:    make(map[NodeID]bool),
		cluster:  c,
		stopCh:   make(chan struct{}),
	}

	c.mu.Lock()
	c.nodes[id] = node
	c.mu.Unlock()

	go node.runElectionTimer()

	return node
}

func (c *Cluster) Start() {
	c.mu.Lock()
	localNode := c.localNode
	c.mu.Unlock()

	if localNode != nil {
		localNode.becomeLeader()
	}
}

func (c *Cluster) SetLocalNode(id NodeID) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if node, ok := c.nodes[id]; ok {
		c.localNode = node
	}
}

func (n *Node) runElectionTimer() {
	timeout := time.Duration(150+rand.Intn(150)) * time.Millisecond

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case <-n.stopCh:
			return
		case <-timer.C:
			if n.Role != Leader {
				n.startElection()
			}
			timeout = time.Duration(150+rand.Intn(150)) * time.Millisecond
			timer.Reset(timeout)
		}
	}
}

func (n *Node) startElection() {
	n.mu.Lock()
	n.Role = Candidate
	n.Term++
	n.VotedFor = n.ID
	n.votes = make(map[NodeID]bool)
	n.votes[n.ID] = true
	n.mu.Unlock()

	n.cluster.mu.RLock()
	nodes := make([]*Node, 0, len(n.cluster.nodes))
	for _, node := range n.cluster.nodes {
		if node.ID != n.ID {
			nodes = append(nodes, node)
		}
	}
	n.cluster.mu.RUnlock()

	votes := 1
	for _, node := range nodes {
		if node.requestVote(n) {
			n.mu.Lock()
			n.votes[node.ID] = true
			votes++
			n.mu.Unlock()
		}
	}

	n.mu.Lock()
	if votes > len(nodes)/2 {
		n.becomeLeader()
	}
	n.mu.Unlock()
}

func (n *Node) becomeLeader() {
	n.Role = Leader
	n.leaderID = n.ID

	go n.sendHeartbeats()
}

func (n *Node) sendHeartbeats() {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-n.stopCh:
			return
		case <-ticker.C:
			if n.Role != Leader {
				return
			}
			n.broadcastAppendEntries()
		}
	}
}

func (n *Node) broadcastAppendEntries() {
	n.cluster.mu.RLock()
	nodes := make([]*Node, 0, len(n.cluster.nodes))
	for _, node := range n.cluster.nodes {
		if node.ID != n.ID {
			nodes = append(nodes, node)
		}
	}
	n.cluster.mu.RUnlock()

	for _, node := range nodes {
		node.handleAppendEntries(n.createAppendEntries())
	}
}

func (n *Node) createAppendEntries() *AppendEntriesRequest {
	n.mu.RLock()
	defer n.mu.RUnlock()

	req := &AppendEntriesRequest{
		Term:         n.Term,
		LeaderID:     n.ID,
		PrevLogIndex: n.CommitIndex,
		Entries:      n.Log[n.CommitIndex+1:],
	}

	return req
}

type AppendEntriesRequest struct {
	Term         uint64
	LeaderID     NodeID
	PrevLogIndex uint64
	Entries      []LogEntry
}

type AppendEntriesResponse struct {
	Term    uint64
	Success bool
}

func (n *Node) requestVote(req *Node) bool {
	conn, err := net.Dial("tcp", req.Address)
	if err != nil {
		return false
	}
	defer conn.Close()

	data, _ := json.Marshal(VoteRequest{
		Term:        n.Term,
		CandidateID: n.ID,
	})

	conn.Write(data)

	return true
}

type VoteRequest struct {
	Term        uint64
	CandidateID NodeID
}

func (n *Node) handleAppendEntries(req *AppendEntriesRequest) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if req.Term > n.Term {
		n.Term = req.Term
		n.Role = Follower
		n.leaderID = req.LeaderID
	}

	if n.Role == Leader {
		return
	}

	n.leaderID = req.LeaderID

	if len(req.Entries) > 0 {
		n.Log = append(n.Log, req.Entries...)
	}

	n.CommitIndex = req.PrevLogIndex + uint64(len(req.Entries))
}

func (c *Cluster) GetLeader() (*Node, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, node := range c.nodes {
		if node.Role == Leader {
			return node, nil
		}
	}

	return nil, fmt.Errorf("nenhum líder encontrado")
}

func (c *Cluster) Apply(command Command) error {
	leader, err := c.GetLeader()
	if err != nil {
		return err
	}

	leader.mu.Lock()
	entry := LogEntry{
		Term:    leader.Term,
		Index:   uint64(len(leader.Log)),
		Command: command,
	}
	leader.Log = append(leader.Log, entry)
	leader.CommitIndex = entry.Index
	leader.mu.Unlock()

	leader.broadcastAppendEntries()

	return nil
}

func (n *Node) Stop() {
	close(n.stopCh)
}

var _ = http.DefaultTransport
var _ = json.Marshal
