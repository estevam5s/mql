package transaction

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type TransactionManager struct {
	mu            sync.RWMutex
	transactions  map[uint64]*Transaction
	counter       uint64
	snapshotMgr   *SnapshotManager
	lockMgr       *LockManager
	globalVersion uint64
}

type Transaction struct {
	ID           uint64
	StartTime    time.Time
	Entries      []*Operation
	State        TransactionState
	Isolation    IsolationLevel
	SnapshotID   uint64
	ReadVersions map[string]int64
	WriteSet    map[string]bool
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
	Type       OperationType
	Collection string
	Key        string
	Value      interface{}
	Timestamp  int64
	OldValue   interface{}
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
		transactions:  make(map[uint64]*Transaction),
		snapshotMgr:  NewSnapshotManager(),
		lockMgr:      NewLockManager(),
		globalVersion: 1,
	}
}

func (tm *TransactionManager) BeginTransaction(isolation IsolationLevel) (uint64, error) {
	txnID := atomic.AddUint64(&tm.counter, 1)
	snapshotID := tm.snapshotMgr.CreateSnapshot(tm.globalVersion)

	txn := &Transaction{
		ID:           txnID,
		StartTime:    time.Now(),
		Entries:      make([]*Operation, 0),
		State:        TxActive,
		Isolation:    isolation,
		SnapshotID:   snapshotID,
		ReadVersions: make(map[string]int64),
		WriteSet:     make(map[string]bool),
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
		return fmt.Errorf("transação %d não encontrada", txnID)
	}

	if txn.State != TxActive {
		return fmt.Errorf("transação em estado inválido: %v", txn.State)
	}

	txn.State = TxCommitting

	for key := range txn.WriteSet {
		tm.lockMgr.Unlock(txnID, key)
	}

	atomic.AddUint64(&tm.globalVersion, 1)
	tm.snapshotMgr.CommitSnapshot(txn.SnapshotID, tm.globalVersion)

	txn.State = TxCommitted
	delete(tm.transactions, txnID)

	return nil
}

func (tm *TransactionManager) Rollback(txnID uint64) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	txn, ok := tm.transactions[txnID]
	if !ok {
		return fmt.Errorf("transação %d não encontrada", txnID)
	}

	txn.State = TxAborting

	for _, op := range txn.Entries {
		if op.Type == OpInsert {
			tm.snapshotMgr.RollbackOperation(txn.SnapshotID, op)
		}
	}

	for key := range txn.WriteSet {
		tm.lockMgr.Unlock(txnID, key)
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
		return fmt.Errorf("transação %d não encontrada", txnID)
	}

	if txn.State != TxActive {
		return fmt.Errorf("transação não está ativa")
	}

	op.Timestamp = time.Now().UnixNano()
	txn.Entries = append(txn.Entries, op)

	if op.Type == OpInsert || op.Type == OpUpdate || op.Type == OpDelete {
		key := op.Collection + ":" + op.Key
		txn.WriteSet[key] = true
	}

	return nil
}

func (tm *TransactionManager) TryLock(txnID uint64, collection, key string) bool {
	fullKey := collection + ":" + key
	return tm.lockMgr.TryLock(txnID, fullKey)
}

func (tm *TransactionManager) Unlock(txnID uint64, collection, key string) {
	fullKey := collection + ":" + key
	tm.lockMgr.Unlock(txnID, fullKey)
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

func (tm *TransactionManager) GetActiveTransactionCount() int {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return len(tm.transactions)
}

func (tm *TransactionManager) GetGlobalVersion() uint64 {
	return atomic.LoadUint64(&tm.globalVersion)
}

func (tm *TransactionManager) GetSnapshotManager() *SnapshotManager {
	return tm.snapshotMgr
}

type SnapshotManager struct {
	mu        sync.RWMutex
	snapshots map[uint64]*Snapshot
	counter   uint64
}

type Snapshot struct {
	ID           uint64
	Data         map[string]interface{}
	Committed    bool
	CreatedAt    time.Time
	GlobalVersion uint64
	CommittedVersion uint64
}

func NewSnapshotManager() *SnapshotManager {
	return &SnapshotManager{
		snapshots: make(map[uint64]*Snapshot),
	}
}

func (sm *SnapshotManager) CreateSnapshot(globalVersion uint64) uint64 {
	snapshotID := atomic.AddUint64(&sm.counter, 1)

	sm.mu.Lock()
	sm.snapshots[snapshotID] = &Snapshot{
		ID:            snapshotID,
		Data:          make(map[string]interface{}),
		Committed:     false,
		CreatedAt:     time.Now(),
		GlobalVersion: globalVersion,
	}
	sm.mu.Unlock()

	return snapshotID
}

func (sm *SnapshotManager) CommitSnapshot(id uint64, globalVersion uint64) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	snap, ok := sm.snapshots[id]
	if !ok {
		return fmt.Errorf("snapshot %d não encontrado", id)
	}

	snap.Committed = true
	snap.CommittedVersion = globalVersion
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

func (sm *SnapshotManager) IsKeyVisible(snapshotID uint64, keyVersion uint64) bool {
	sm.mu.RLock()
	snap, ok := sm.snapshots[snapshotID]
	sm.mu.RUnlock()

	if !ok {
		return true
	}

	return keyVersion <= snap.GlobalVersion
}

type LockManager struct {
	mu       sync.RWMutex
	locks    map[string]*Lock
	waitChan map[string]chan bool
}

type Lock struct {
	Holder    uint64
	Exclusive bool
	Count     int
}

func NewLockManager() *LockManager {
	return &LockManager{
		locks:    make(map[string]*Lock),
		waitChan: make(map[string]chan bool),
	}
}

func (lm *LockManager) TryLock(txnID uint64, key string) bool {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	lock, exists := lm.locks[key]
	if !exists {
		lm.locks[key] = &Lock{
			Holder:    txnID,
			Exclusive: true,
			Count:     1,
		}
		return true
	}

	if lock.Holder == txnID {
		lock.Count++
		return true
	}

	return false
}

func (lm *LockManager) Unlock(txnID uint64, key string) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	lock, exists := lm.locks[key]
	if !exists {
		return
	}

	if lock.Holder == txnID {
		lock.Count--
		if lock.Count <= 0 {
			delete(lm.locks, key)
		}
	}
}

func (lm *LockManager) IsLocked(key string) (bool, uint64) {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	lock, exists := lm.locks[key]
	if !exists {
		return false, 0
	}

	return true, lock.Holder
}

func (lm *LockManager) GetLockHolder(key string) uint64 {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	if lock, exists := lm.locks[key]; exists {
		return lock.Holder
	}
	return 0
}
