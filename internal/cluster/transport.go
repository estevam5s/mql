package cluster

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
)

type Transport struct {
	port       int
	mu         sync.RWMutex
	nodes      map[string]string
	httpServer *http.Server
}

type VoteRequest struct {
	Term         int64
	CandidateID  string
	LastLogIndex int64
	LastLogTerm  int64
}

type VoteResponse struct {
	Term        int64
	VoteGranted bool
}

type AppendEntriesRequest struct {
	Term         int64
	LeaderID     string
	PrevLogIndex int64
	PrevLogTerm  int64
	Entries      []*LogEntry
	LeaderCommit int64
}

type AppendEntriesResponse struct {
	Term      int64
	Success   bool
	MatchIdx  int64
}

func NewTransport(port int) *Transport {
	t := &Transport{
		port:  port,
		nodes: make(map[string]string),
	}
	
	go t.startHTTPServer()
	
	return t
}

func (t *Transport) startHTTPServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/raft/vote", t.handleVote)
	mux.HandleFunc("/raft/append", t.handleAppend)
	mux.HandleFunc("/raft/cluster", t.handleCluster)
	
	addr := fmt.Sprintf(":%d", t.port)
	t.httpServer = &http.Server{Addr: addr, Handler: mux}
	t.httpServer.ListenAndServe()
}

func (t *Transport) handleVote(w http.ResponseWriter, r *http.Request) {
	var req VoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	
	resp := HandleVoteRequestGlobal(req)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (t *Transport) handleAppend(w http.ResponseWriter, r *http.Request) {
	var req AppendEntriesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	
	resp := HandleAppendEntriesGlobal(req)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (t *Transport) handleCluster(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GetClusterInfoGlobal())
}

var globalNode *RaftNode

func SetGlobalNode(node *RaftNode) {
	globalNode = node
}

func HandleVoteRequestGlobal(req VoteRequest) VoteResponse {
	if globalNode != nil {
		return globalNode.HandleVoteRequest(req)
	}
	return VoteResponse{Term: 0, VoteGranted: false}
}

func HandleAppendEntriesGlobal(req AppendEntriesRequest) AppendEntriesResponse {
	if globalNode != nil {
		return globalNode.HandleAppendEntries(req)
	}
	return AppendEntriesResponse{Term: 0, Success: false}
}

func GetClusterInfoGlobal() map[string]interface{} {
	if globalNode != nil {
		return globalNode.GetClusterInfo()
	}
	return nil
}

func (t *Transport) SendVoteRequest(nodeID string, req VoteRequest) (VoteResponse, error) {
	addr := t.nodes[nodeID]
	if addr == "" {
		addr = nodeID
	}
	
	url := fmt.Sprintf("http://%s/raft/vote", addr)
	
	body, _ := json.Marshal(req)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		return VoteResponse{}, err
	}
	defer resp.Body.Close()
	
	var voteResp VoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&voteResp); err != nil {
		return VoteResponse{}, err
	}
	
	_ = body
	return voteResp, nil
}

func (t *Transport) SendAppendEntries(nodeID string, req AppendEntriesRequest) (AppendEntriesResponse, error) {
	addr := t.nodes[nodeID]
	if addr == "" {
		addr = nodeID
	}
	
	url := fmt.Sprintf("http://%s/raft/append", addr)
	
	data, _ := json.Marshal(req)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		return AppendEntriesResponse{}, err
	}
	defer resp.Body.Close()
	
	var appendResp AppendEntriesResponse
	if err := json.NewDecoder(resp.Body).Decode(&appendResp); err != nil {
		return AppendEntriesResponse{}, err
	}
	
	_ = data
	return appendResp, nil
}

func httpPost(url string, data []byte) error {
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return nil
}

func (t *Transport) AddNode(nodeID, addr string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.nodes[nodeID] = addr
}

func (t *Transport) GetNodeAddr(nodeID string) string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.nodes[nodeID]
}

func (t *Transport) GetPeers() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	peers := make([]string, 0, len(t.nodes))
	for id := range t.nodes {
		peers = append(peers, id)
	}
	
	return peers
}

func ListenTCP(port int) (net.Listener, error) {
	return net.Listen("tcp", fmt.Sprintf(":%d", port))
}
