package engine

import (
	"fmt"
	"os"
	"path"
	"sync"
	"time"

	"github.com/mql/mql/internal/storage/lsm"
	"github.com/mql/mql/internal/storage/wal"
)

type StorageEngine struct {
	mu           sync.RWMutex
	dataDir      string
	memTable     *lsm.MemTable
	sstFiles     []lsm.SSTableFile
	wal          *wal.WAL
	maxMemSize   int64
	compactLevel  int
	backgroundCh  chan func()
	closeCh       chan struct{}
}

type StorageStats struct {
	MemTableSize   int64
	SSTableCount   int
	WALSize        int64
	TotalKeys      int
	ReadLatencyUs  int64
	WriteLatencyUs int64
	CacheHits      int64
	CacheMisses    int64
	CompactionRuns int
	LevelStats     map[string]interface{}
}

func NewStorageEngine(dataDir string, maxMemSize int64) (*StorageEngine, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	walDir := path.Join(dataDir, "wal")

	wal, err := wal.NewWAL(walDir)
	if err != nil {
		return nil, err
	}

	memTable, err := lsm.NewMemTable(maxMemSize, walDir)
	if err != nil {
		return nil, err
	}

	se := &StorageEngine{
		dataDir:      dataDir,
		memTable:     memTable,
		sstFiles:     []lsm.SSTableFile{},
		wal:          wal,
		maxMemSize:   maxMemSize,
		compactLevel: 0,
		backgroundCh: make(chan func(), 100),
		closeCh:      make(chan struct{}),
	}

	go se.backgroundCompaction()

	return se, nil
}

func (se *StorageEngine) Put(key, value []byte) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	if err := se.memTable.Put(key, value); err != nil {
		return err
	}

	if se.memTable.ShouldFlush() {
		go se.flushMemTable()
	}

	return nil
}

func (se *StorageEngine) Get(key []byte) ([]byte, error) {
	se.mu.RLock()
	defer se.mu.RUnlock()

	if val, found := se.memTable.Get(key); found {
		return val, nil
	}

	sst := &lsm.SSTable{}
	val, err := sst.Get(key, se.sstFiles)
	if err != nil {
		return nil, err
	}

	if val != nil {
		return val, nil
	}

	return nil, nil
}

func (se *StorageEngine) Delete(key []byte) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	return se.memTable.Delete(key)
}

func (se *StorageEngine) flushMemTable() {
	se.mu.Lock()
	data, err := se.memTable.Flush()
	se.mu.Unlock()

	if err != nil {
		fmt.Printf("Erro ao fazer flush da MemTable: %v\n", err)
		return
	}

	sst := &lsm.SSTable{}
	newFile, err := sst.Write(data, se.compactLevel)
	if err != nil {
		fmt.Printf("Erro ao escrever SSTable: %v\n", err)
		return
	}

	se.mu.Lock()
	se.sstFiles = append(se.sstFiles, lsm.SSTableFile{Path: newFile})
	se.mu.Unlock()

	fmt.Printf("Flush concluído: %d chaves gravadas em %s\n", len(data), newFile)
}

func (se *StorageEngine) backgroundCompaction() {
	ticker := NewTicker(60)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			se.performCompaction()
		case fn := <-se.backgroundCh:
			fn()
		case <-se.closeCh:
			return
		}
	}
}

func (se *StorageEngine) performCompaction() {
	se.mu.Lock()
	if len(se.sstFiles) < 3 {
		se.mu.Unlock()
		return
	}

	files := se.sstFiles[:3]
	ssTable, _ := lsm.NewSSTable(path.Join(se.dataDir, "sst"), se.maxMemSize*10)
	merged, err := ssTable.Compact(files, se.compactLevel+1)
	se.mu.Unlock()

	if err != nil {
		fmt.Printf("Erro na compactação: %v\n", err)
		return
	}

	se.mu.Lock()
	se.sstFiles = append(se.sstFiles[len(files):], merged...)
	se.compactLevel++
	se.mu.Unlock()

	fmt.Printf("Compactação concluída: nível %d\n", se.compactLevel)
}

func (se *StorageEngine) GetStats() *StorageStats {
	se.mu.RLock()
	defer se.mu.RUnlock()

	return &StorageStats{
		SSTableCount: len(se.sstFiles),
		MemTableSize: 0,
	}
}

func (se *StorageEngine) BeginTransaction() (uint64, error) {
	se.mu.Lock()
	defer se.mu.Unlock()

	txnID := se.memTable.BeginTransaction()
	return txnID, nil
}

func (se *StorageEngine) CommitTransaction(txnID uint64) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	if err := se.memTable.CommitTransaction(txnID); err != nil {
		return err
	}

	return se.wal.Sync()
}

func (se *StorageEngine) RollbackTransaction(txnID uint64) error {
	se.mu.Lock()
	defer se.mu.Unlock()

	return se.memTable.RollbackTransaction(txnID)
}

func (se *StorageEngine) Close() error {
	close(se.closeCh)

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

type Ticker struct {
	C   <-chan time.Time
	ch  chan time.Time
	stop chan struct{}
}

func NewTicker(intervalSec int) *Ticker {
	t := &Ticker{
		ch:  make(chan time.Time),
		stop: make(chan struct{}),
	}
	t.C = t.ch

	go func() {
		ticker := time.NewTicker(time.Duration(intervalSec) * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				select {
				case t.ch <- <-ticker.C:
				case <-t.stop:
					return
				}
			case <-t.stop:
				return
			}
		}
	}()

	return t
}

func (t *Ticker) Stop() {
	close(t.stop)
}

var _ = fmt.Sprintf
