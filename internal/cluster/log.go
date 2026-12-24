package cluster

import (
	"encoding/json"
	"os"
	"path"
	"sync"
)

type RaftLog struct {
	mu         sync.RWMutex
	entries    []*LogEntry
	dataDir    string
}

type LogEntry struct {
	Index   int64
	Term    int64
	Command []byte
}

func NewRaftLog(dataDir string) *RaftLog {
	log := &RaftLog{
		entries: make([]*LogEntry, 0),
		dataDir: dataDir,
	}
	
	log.load()
	
	return log
}

func (l *RaftLog) load() {
	logFile := path.Join(l.dataDir, "raft.log")
	if data, err := os.ReadFile(logFile); err == nil {
		json.Unmarshal(data, &l.entries)
	}
	
	if len(l.entries) == 0 {
		l.entries = append(l.entries, &LogEntry{Index: 0, Term: 0})
	}
}

func (l *RaftLog) save() {
	data, _ := json.Marshal(l.entries)
	os.WriteFile(path.Join(l.dataDir, "raft.log"), data, 0644)
}

func (l *RaftLog) append(entries []*LogEntry) []*LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	result := make([]*LogEntry, len(entries))
	for i, entry := range entries {
		entry.Index = int64(len(l.entries))
		l.entries = append(l.entries, entry)
		result[i] = entry
	}
	
	l.save()
	
	return result
}

func (l *RaftLog) getLastIndex() int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	if len(l.entries) == 0 {
		return 0
	}
	return l.entries[len(l.entries)-1].Index
}

func (l *RaftLog) getLastTerm() int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	if len(l.entries) == 0 {
		return 0
	}
	return l.entries[len(l.entries)-1].Term
}

func (l *RaftLog) getEntriesFrom(index int64) []*LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	if index >= int64(len(l.entries)) {
		return nil
	}
	
	result := make([]*LogEntry, len(l.entries)-int(index))
	copy(result, l.entries[index:])
	
	return result
}
