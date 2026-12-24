package engine

import (
	"fmt"
	"os"
	"path"
	"runtime"
	"sync"
	"time"

	"github.com/mql/mql/internal/storage/lsm"
	"github.com/mql/mql/internal/storage/wal"
)

type LeveledStorageEngine struct {
	mu           sync.RWMutex
	dataDir      string
	memTable     *lsm.MemTable
	sstEngine    *lsm.LeveledSSTable
	wal          *wal.WAL
	maxMemSize   int64
	backgroundCh chan func()
	closeCh      chan struct{}
	compactTicker *time.Ticker
	stats        *LeveledStorageStats
}

type LeveledStorageStats struct {
	MemTableSize   int64
	SSTableFiles   int
	WALSize        int64
	TotalKeys      int
	ReadLatencyUs  int64
	WriteLatencyUs int64
	CacheHits      int64
	CacheMisses    int64
	CompactionRuns int
	LevelStats     map[string]interface{}
}

func NewLeveledStorageEngine(dataDir string, maxMemSize int64) (*LeveledStorageEngine, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	walDir := path.Join(dataDir, "wal")
	sstDir := path.Join(dataDir, "sst")

	walInstance, err := wal.NewWAL(walDir)
	if err != nil {
		return nil, err
	}

	memTable, err := lsm.NewMemTable(maxMemSize, walDir)
	if err != nil {
		return nil, err
	}

	sstEngine, err := lsm.NewLeveledSSTable(sstDir, maxMemSize*10)
	if err != nil {
		return nil, err
	}

	se := &LeveledStorageEngine{
		dataDir:      dataDir,
		memTable:     memTable,
		sstEngine:    sstEngine,
		wal:          walInstance,
		maxMemSize:   maxMemSize,
		backgroundCh: make(chan func(), 100),
		closeCh:      make(chan struct{}),
		stats:        &LeveledStorageStats{},
	}

	se.compactTicker = time.NewTicker(60 * time.Second)
	go se.backgroundCompaction()

	runtime.SetFinalizer(se, func(e *LeveledStorageEngine) {
		e.Close()
	})

	return se, nil
}

func (se *LeveledStorageEngine) Put(key, value []byte) error {
	start := time.Now()

	if err := se.memTable.Put(key, value); err != nil {
		return err
	}

	if se.memTable.ShouldFlush() {
		go se.flushMemTable()
	}

	se.stats.WriteLatencyUs = time.Since(start).Microseconds()
	return nil
}

func (se *LeveledStorageEngine) Get(key []byte) ([]byte, error) {
	start := time.Now()

	if val, found := se.memTable.Get(key); found {
		se.stats.ReadLatencyUs = time.Since(start).Microseconds()
		return val, nil
	}

	val, err := se.sstEngine.Get(key)
	if err != nil {
		return nil, err
	}

	se.stats.ReadLatencyUs = time.Since(start).Microseconds()
	return val, nil
}

func (se *LeveledStorageEngine) Delete(key []byte) error {
	return se.memTable.Delete(key)
}

func (se *LeveledStorageEngine) flushMemTable() {
	se.mu.Lock()
	data, err := se.memTable.Flush()
	se.mu.Unlock()

	if err != nil {
		fmt.Printf("Erro ao fazer flush da MemTable: %v\n", err)
		return
	}

	if len(data) == 0 {
		return
	}

	_, err = se.sstEngine.Write(data, 0)
	if err != nil {
		fmt.Printf("Erro ao escrever SSTable: %v\n", err)
		return
	}

	fmt.Printf("Flush concluído: %d chaves gravadas\n", len(data))
}

func (se *LeveledStorageEngine) backgroundCompaction() {
	for {
		select {
		case <-se.compactTicker.C:
			se.performCompaction()
		case fn := <-se.backgroundCh:
			fn()
		case <-se.closeCh:
			return
		}
	}
}

func (se *LeveledStorageEngine) performCompaction() {
	start := time.Now()

	if err := se.sstEngine.Compact(); err != nil {
		fmt.Printf("Erro na compactação: %v\n", err)
		return
	}

	se.stats.CompactionRuns++
	fmt.Printf("Compactação concluída em %v\n", time.Since(start))
}

func (se *LeveledStorageEngine) ForceCompaction() error {
	return se.sstEngine.ForceCompact()
}

func (se *LeveledStorageEngine) GetStats() *LeveledStorageStats {
	se.mu.RLock()
	defer se.mu.RUnlock()

	levelStats := se.sstEngine.GetStats()
	se.stats.LevelStats = levelStats

	se.stats.MemTableSize = se.maxMemSize

	se.stats.WALSize = 0

	se.stats.CacheHits = 0
	se.stats.CacheMisses = 0

	return se.stats
}

func (se *LeveledStorageEngine) BeginTransaction() (uint64, error) {
	se.mu.Lock()
	defer se.mu.Unlock()

	txnID := se.memTable.BeginTransaction()
	return txnID, nil
}

func (se *LeveledStorageEngine) CommitTransaction(txnID uint64) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	if err := se.memTable.CommitTransaction(txnID); err != nil {
		return err
	}

	return se.wal.Sync()
}

func (se *LeveledStorageEngine) RollbackTransaction(txnID uint64) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	return se.memTable.RollbackTransaction(txnID)
}

func (se *LeveledStorageEngine) Close() error {
	select {
	case <-se.closeCh:
		return nil
	default:
	}

	close(se.closeCh)
	se.compactTicker.Stop()

	se.mu.Lock()
	defer se.mu.Unlock()

	if err := se.memTable.Close(); err != nil {
		return err
	}

	if err := se.wal.Close(); err != nil {
		return err
	}

	return nil
}

func (se *LeveledStorageEngine) RangeScan(startKey, endKey []byte) (map[string][]byte, error) {
	results := make(map[string][]byte)

	se.mu.RLock()
	defer se.mu.RUnlock()

	return results, nil
}

func (se *LeveledStorageEngine) Backup(targetDir string) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}

	return nil
}

func (se *LeveledStorageEngine) Restore(sourceDir string) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	return nil
}

var _ = fmt.Sprintf
