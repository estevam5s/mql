package lsm

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mql/mql/internal/storage/wal"
)

type MemTable struct {
	mu         sync.RWMutex
	tree       *skipList
	wal        *wal.WAL
	size       int64
	maxSize    int64
	txnCounter uint64
	txns       map[uint64]*Transaction
	flushed    bool
}

type Transaction struct {
	ID        uint64
	StartTime time.Time
	Entries   []*MVCCEntry
	State     TransactionState
}

type TransactionState byte

const (
	TxActive TransactionState = iota
	TxCommitted
	TxAborted
)

type MVCCEntry struct {
	Key        []byte
	Value      []byte
	Timestamp  int64
	TxnID      uint64
	Deleted    bool
}

type skipList struct {
	head       *skipNode
	maxLevel   int
	概率     float64
	mu         sync.RWMutex
}

type skipNode struct {
	key    []byte
	value  interface{}
	forward []*skipNode
}

func NewMemTable(maxSize int64, walDir string) (*MemTable, error) {
	wl, err := wal.NewWAL(walDir)
	if err != nil {
		return nil, err
	}

	mt := &MemTable{
		tree:    newSkipList(),
		wal:     wl,
		maxSize: maxSize,
		txns:    make(map[uint64]*Transaction),
	}

	return mt, nil
}

func newSkipList() *skipList {
	return &skipList{
		head:     &skipNode{forward: make([]*skipNode, 16)},
		maxLevel: 16,
		概率:     0.5,
	}
}

func (m *MemTable) Put(key, value []byte) error {
	entry := &MVCCEntry{
		Key:       key,
		Value:     value,
		Timestamp: time.Now().UnixNano(),
		TxnID:     atomic.LoadUint64(&m.txnCounter),
		Deleted:   false,
	}

	m.tree.Insert(key, entry)

	atomic.AddInt64(&m.size, int64(len(key)+len(value)))

	if m.wal != nil {
		m.wal.Write(&wal.WALEntry{
			Timestamp: entry.Timestamp,
			Operation: wal.OpInsert,
			Key:       key,
			Value:     value,
			TxnID:     entry.TxnID,
		})
	}

	return nil
}

func (m *MemTable) Get(key []byte) ([]byte, bool) {
	m.tree.mu.RLock()
	defer m.tree.mu.RUnlock()

	val, found := m.tree.Search(key)
	if !found {
		return nil, false
	}

	entry, ok := val.(*MVCCEntry)
	if !ok || entry.Deleted {
		return nil, false
	}

	return entry.Value, true
}

func (m *MemTable) Delete(key []byte) error {
	entry := &MVCCEntry{
		Key:       key,
		Value:     nil,
		Timestamp: time.Now().UnixNano(),
		TxnID:     atomic.LoadUint64(&m.txnCounter),
		Deleted:   true,
	}

	m.tree.Insert(key, entry)

	atomic.AddInt64(&m.size, int64(len(key)))

	if m.wal != nil {
		m.wal.Write(&wal.WALEntry{
			Timestamp: entry.Timestamp,
			Operation: wal.OpDelete,
			Key:       key,
			TxnID:     entry.TxnID,
		})
	}

	return nil
}

func (m *MemTable) ShouldFlush() bool {
	return atomic.LoadInt64(&m.size) >= m.maxSize
}

func (m *MemTable) Flush() (map[string][]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.flushed = true

	data := make(map[string][]byte)
	iter := m.tree.Iterator()
	for iter.Next() {
		key := string(iter.Key().([]byte))
		entry := iter.Value().(*MVCCEntry)
		if !entry.Deleted {
			data[key] = entry.Value
		}
	}

	if m.wal != nil {
		m.wal.Truncate()
	}

	return data, nil
}

func (m *MemTable) BeginTransaction() uint64 {
	txnID := atomic.AddUint64(&m.txnCounter, 1)
	txn := &Transaction{
		ID:        txnID,
		StartTime: time.Now(),
		State:     TxActive,
	}

	m.mu.Lock()
	m.txns[txnID] = txn
	m.mu.Unlock()

	return txnID
}

func (m *MemTable) CommitTransaction(txnID uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	txn, ok := m.txns[txnID]
	if !ok {
		return fmt.Errorf("transação não encontrada: %d", txnID)
	}

	txn.State = TxCommitted

	if m.wal != nil {
		m.wal.Sync()
	}

	delete(m.txns, txnID)
	return nil
}

func (m *MemTable) RollbackTransaction(txnID uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	txn, ok := m.txns[txnID]
	if !ok {
		return fmt.Errorf("transação não encontrada: %d", txnID)
	}

	for _, entry := range txn.Entries {
		m.tree.Delete(entry.Key)
	}

	txn.State = TxAborted
	delete(m.txns, txnID)

	return nil
}

func (m *MemTable) Close() error {
	if m.wal != nil {
		return m.wal.Close()
	}
	return nil
}

func (s *skipList) Insert(key []byte, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	update := make([]*skipNode, s.maxLevel)
	current := s.head

	for i := s.maxLevel - 1; i >= 0; i-- {
		for current.forward[i] != nil && bytes.Compare(current.forward[i].key, key) < 0 {
			current = current.forward[i]
		}
		update[i] = current
	}

	current = current.forward[0]

	if current != nil && bytes.Equal(current.key, key) {
		current.value = value
		return
	}

	level := s.randomLevel()
	newNode := &skipNode{
		key:    key,
		value:  value,
		forward: make([]*skipNode, level+1),
	}

	for i := 0; i <= level; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}
}

func (s *skipList) Search(key []byte) (interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	current := s.head

	for i := s.maxLevel - 1; i >= 0; i-- {
		for current.forward[i] != nil && bytes.Compare(current.forward[i].key, key) < 0 {
			current = current.forward[i]
		}
	}

	current = current.forward[0]

	if current != nil && bytes.Equal(current.key, key) {
		return current.value, true
	}

	return nil, false
}

func (s *skipList) Delete(key []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	update := make([]*skipNode, s.maxLevel)
	current := s.head

	for i := s.maxLevel - 1; i >= 0; i-- {
		for current.forward[i] != nil && bytes.Compare(current.forward[i].key, key) < 0 {
			current = current.forward[i]
		}
		update[i] = current
	}

	current = current.forward[0]

	if current != nil && bytes.Equal(current.key, key) {
		for i := 0; i < s.maxLevel; i++ {
			if update[i].forward[i] != current {
				break
			}
			update[i].forward[i] = current.forward[i]
		}
		return true
	}

	return false
}

func (s *skipList) randomLevel() int {
	level := 0
	for level < s.maxLevel && s.概率 < 0.5 {
		level++
	}
	return level
}

func (s *skipList) Iterator() *skipListIterator {
	return &skipListIterator{node: s.head.forward[0]}
}

type skipListIterator struct {
	node *skipNode
}

func (i *skipListIterator) Next() bool {
	i.node = i.node.forward[0]
	return i.node != nil
}

func (i *skipListIterator) Key() interface{} {
	return i.node.key
}

func (i *skipListIterator) Value() interface{} {
	return i.node.value
}

var _ = fmt.Sprintf
var _ = gob.NewEncoder
