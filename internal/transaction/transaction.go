package transaction

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type TransactionManager struct {
	mu           sync.RWMutex
	transactions map[uint64]*Transaction
	counter      uint64
	snapshotMgr  *SnapshotManager
}

type Transaction struct {
	ID         uint64
	StartTime  time.Time
	Entries    []*Operation
	State      TransactionState
	Isolation  IsolationLevel
	SnapshotID uint64
}

type TransactionState int

const (
	TxActive TransactionState = iota
	TxCommitting
	TxCommitted
	TxAborting
	TxAborted
)

type IsolationLevel int

const (
	ReadUncommitted IsolationLevel = iota
	ReadCommitted
	ReadRepeatable
	SnapshotIsolation
	Serializable
)

type Operation struct {
	Type      OperationType
	Collection string
	Key       string
	Value     interface{}
	Timestamp int64
}

type OperationType int

const (
	OpInsert OperationType = iota
	OpUpdate
	OpDelete
	OpRead
)

func NewTransactionManager() *TransactionManager {
	return &TransactionManager{
		transactions: make(map[uint64]*Transaction),
		snapshotMgr: NewSnapshotManager(),
	}
}

func (tm *TransactionManager) BeginTransaction(isolation IsolationLevel) (uint64, error) {
	txnID := atomic.AddUint64(&tm.counter, 1)

	snapshotID := tm.snapshotMgr.CreateSnapshot()

	txn := &Transaction{
		ID:         txnID,
		StartTime:  time.Now(),
		Entries:    make([]*Operation, 0),
		State:      TxActive,
		Isolation:  isolation,
		SnapshotID: snapshotID,
	}

	tm.mu.Lock()
	tm.transactions[txnID] = txn
	tm.mu.Unlock()

	return txnID, nil
}

func (tm *TransactionManager) Commit(txnID uint64) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	txn, ok := tm.transactions[txnID]
	if !ok {
		return fmt.Errorf("transaction %d not found", txnID)
	}

	if txn.State != TxActive {
		return fmt.Errorf("transaction in invalid state: %v", txn.State)
	}

	txn.State = TxCommitting

	tm.snapshotMgr.CommitSnapshot(txn.SnapshotID)

	txn.State = TxCommitted

	delete(tm.transactions, txnID)

	return nil
}

func (tm *TransactionManager) Rollback(txnID uint64) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	txn, ok := tm.transactions[txnID]
	if !ok {
		return fmt.Errorf("transaction %d not found", txnID)
	}

	txn.State = TxAborting

	for _, op := range txn.Entries {
		if op.Type == OpInsert {
			tm.snapshotMgr.RollbackOperation(txn.SnapshotID, op)
		}
	}

	txn.State = TxAborted
	delete(tm.transactions, txnID)

	return nil
}

func (tm *TransactionManager) AddOperation(txnID uint64, op *Operation) error {
	tm.mu.RLock()
	txn, ok := tm.transactions[txnID]
	tm.mu.RUnlock()

	if !ok {
		return fmt.Errorf("transaction %d not found", txnID)
	}

	if txn.State != TxActive {
		return fmt.Errorf("transaction not active")
	}

	op.Timestamp = time.Now().UnixNano()
	txn.Entries = append(txn.Entries, op)

	return nil
}

func (tm *TransactionManager) GetTransaction(txnID uint64) (*Transaction, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	txn, ok := tm.transactions[txnID]
	return txn, ok
}

func (tm *TransactionManager) ListActiveTransactions() []*Transaction {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	txns := make([]*Transaction, 0, len(tm.transactions))
	for _, txn := range tm.transactions {
		if txn.State == TxActive {
			txns = append(txns, txn)
		}
	}

	return txns
}

type SnapshotManager struct {
	mu        sync.RWMutex
	snapshots map[uint64]*Snapshot
	counter   uint64
}

type Snapshot struct {
	ID        uint64
	Data      map[string]interface{}
	Committed bool
	CreatedAt time.Time
}

func NewSnapshotManager() *SnapshotManager {
	return &SnapshotManager{
		snapshots: make(map[uint64]*Snapshot),
	}
}

func (sm *SnapshotManager) CreateSnapshot() uint64 {
	snapshotID := atomic.AddUint64(&sm.counter, 1)

	sm.mu.Lock()
	sm.snapshots[snapshotID] = &Snapshot{
		ID:        snapshotID,
		Data:      make(map[string]interface{}),
		Committed: false,
		CreatedAt: time.Now(),
	}
	sm.mu.Unlock()

	return snapshotID
}

func (sm *SnapshotManager) CommitSnapshot(id uint64) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	snap, ok := sm.snapshots[id]
	if !ok {
		return fmt.Errorf("snapshot %d not found", id)
	}

	snap.Committed = true
	return nil
}

func (sm *SnapshotManager) RollbackOperation(snapshotID uint64, op *Operation) error {
	return nil
}

func (sm *SnapshotManager) GetSnapshot(id uint64) (*Snapshot, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	snap, ok := sm.snapshots[id]
	return snap, ok
}
