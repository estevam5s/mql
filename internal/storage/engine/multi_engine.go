package engine

import (
	"fmt"
	"sync"
)

type MultiEngineType string

const (
	MultiEngineMemory  MultiEngineType = "memory"
	MultiEngineLSM     MultiEngineType = "lsm"
	MultiEngineRocksDB MultiEngineType = "rocksdb"
)

type MultiStorage interface {
	Name() string
	Type() MultiEngineType
	
	Put(key, value []byte) error
	Get(key []byte) ([]byte, error)
	Delete(key []byte) error
	
	PutBatch(entries []*KVData) error
	GetBatch(keys [][]byte) (map[string][]byte, error)
	
	NewIter() MultiIterator
	NewRangeIter(start, end []byte) MultiIterator
	
	Compact() error
	Close() error
	
	GetStats() map[string]interface{}
}

type KVData struct {
	Key   []byte
	Value []byte
}

type MultiIterator interface {
	Valid() bool
	Next()
	Key() []byte
	Value() []byte
	Close()
}

type InMemoryDB struct {
	mu    sync.RWMutex
	data  map[string][]byte
	stats map[string]interface{}
}

func NewInMemoryDB() *InMemoryDB {
	return &InMemoryDB{
		data: make(map[string][]byte),
		stats: map[string]interface{}{
			"type":        "in_memory",
			"total_keys":  0,
			"total_bytes": 0,
		},
	}
}

func (e *InMemoryDB) Name() string        { return "InMemoryDB" }
func (e *InMemoryDB) Type() MultiEngineType { return MultiEngineMemory }

func (e *InMemoryDB) Put(key, value []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	oldValue, exists := e.data[string(key)]
	if exists {
		e.stats["total_bytes"] = e.stats["total_bytes"].(int64) - int64(len(oldValue))
	}

	e.data[string(key)] = value
	e.stats["total_keys"] = len(e.data)
	e.stats["total_bytes"] = e.stats["total_bytes"].(int64) + int64(len(value))

	return nil
}

func (e *InMemoryDB) Get(key []byte) ([]byte, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	value, exists := e.data[string(key)]
	if !exists {
		return nil, fmt.Errorf("chave não encontrada")
	}

	return value, nil
}

func (e *InMemoryDB) Delete(key []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	oldValue, exists := e.data[string(key)]
	if exists {
		e.stats["total_bytes"] = e.stats["total_bytes"].(int64) - int64(len(oldValue))
	}

	delete(e.data, string(key))
	e.stats["total_keys"] = len(e.data)

	return nil
}

func (e *InMemoryDB) PutBatch(entries []*KVData) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, entry := range entries {
		oldValue, exists := e.data[string(entry.Key)]
		if exists {
			e.stats["total_bytes"] = e.stats["total_bytes"].(int64) - int64(len(oldValue))
		}
		e.data[string(entry.Key)] = entry.Value
		e.stats["total_bytes"] = e.stats["total_bytes"].(int64) + int64(len(entry.Value))
	}

	e.stats["total_keys"] = len(e.data)
	return nil
}

func (e *InMemoryDB) GetBatch(keys [][]byte) (map[string][]byte, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	result := make(map[string][]byte)
	for _, key := range keys {
		if value, exists := e.data[string(key)]; exists {
			result[string(key)] = value
		}
	}

	return result, nil
}

func (e *InMemoryDB) NewIter() MultiIterator {
	return &MemIter{engine: e, keys: e.sortedKeys(), index: 0}
}

func (e *InMemoryDB) NewRangeIter(start, end []byte) MultiIterator {
	keys := e.sortedKeys()
	
	startIdx := 0
	if start != nil {
		for i, k := range keys {
			if string(k) >= string(start) {
				startIdx = i
				break
			}
		}
	}

	endIdx := len(keys)
	if end != nil {
		for i, k := range keys {
			if string(k) > string(end) {
				endIdx = i
				break
			}
		}
	}

	return &MemIter{engine: e, keys: keys[startIdx:endIdx], index: 0}
}

func (e *InMemoryDB) sortedKeys() [][]byte {
	e.mu.RLock()
	defer e.mu.RUnlock()

	keys := make([][]byte, 0, len(e.data))
	for k := range e.data {
		keys = append(keys, []byte(k))
	}
	return keys
}

func (e *InMemoryDB) Compact() error  { return nil }

func (e *InMemoryDB) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.data = make(map[string][]byte)
	return nil
}

func (e *InMemoryDB) GetStats() map[string]interface{} {
	e.mu.RLock()
	defer e.mu.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range e.stats {
		stats[k] = v
	}
	stats["engine"] = "in_memory"
	return stats
}

type MemIter struct {
	engine *InMemoryDB
	keys   [][]byte
	index  int
}

func (it *MemIter) Valid() bool  { return it.index < len(it.keys) }
func (it *MemIter) Next()        { it.index++ }
func (it *MemIter) Key() []byte {
	if it.index < len(it.keys) {
		return it.keys[it.index]
	}
	return nil
}
func (it *MemIter) Value() []byte {
	if it.index < len(it.keys) {
		it.engine.mu.RLock()
		defer it.engine.mu.RUnlock()
		return it.engine.data[string(it.keys[it.index])]
	}
	return nil
}
func (it *MemIter) Close() {}

type TieredDB struct {
	mu       sync.RWMutex
	memTable map[string][]byte
	levels   []map[string][]byte
	stats    map[string]interface{}
}

func NewTieredDB(numLevels int) *TieredDB {
	levels := make([]map[string][]byte, numLevels)
	for i := 0; i < numLevels; i++ {
		levels[i] = make(map[string][]byte)
	}

	return &TieredDB{
		memTable: make(map[string][]byte),
		levels:   levels,
		stats: map[string]interface{}{
			"type":          "tiered",
			"num_levels":    numLevels,
			"memtable_size": 0,
			"total_keys":    0,
		},
	}
}

func (e *TieredDB) Name() string        { return "TieredDB" }
func (e *TieredDB) Type() MultiEngineType { return MultiEngineRocksDB }

const tieredMaxMemSize = 1000

func (e *TieredDB) Put(key, value []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.memTable[string(key)] = value
	e.stats["memtable_size"] = len(e.memTable)
	e.stats["total_keys"] = e.stats["total_keys"].(int64) + 1

	if len(e.memTable) >= tieredMaxMemSize {
		e.flushToLevel0()
	}

	return nil
}

func (e *TieredDB) flushToLevel0() {
	if len(e.memTable) == 0 {
		return
	}

	e.levels[0] = make(map[string][]byte)
	for k, v := range e.memTable {
		e.levels[0][k] = v
	}

	e.memTable = make(map[string][]byte)
	e.stats["memtable_size"] = 0
}

func (e *TieredDB) Get(key []byte) ([]byte, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if value, exists := e.memTable[string(key)]; exists {
		return value, nil
	}

	for _, level := range e.levels {
		if value, exists := level[string(key)]; exists {
			return value, nil
		}
	}

	return nil, fmt.Errorf("chave não encontrada")
}

func (e *TieredDB) Delete(key []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	delete(e.memTable, string(key))
	for _, level := range e.levels {
		delete(level, string(key))
	}

	return nil
}

func (e *TieredDB) PutBatch(entries []*KVData) error {
	for _, entry := range entries {
		if err := e.Put(entry.Key, entry.Value); err != nil {
			return err
		}
	}
	return nil
}

func (e *TieredDB) GetBatch(keys [][]byte) (map[string][]byte, error) {
	result := make(map[string][]byte)
	for _, key := range keys {
		if value, err := e.Get(key); err == nil {
			result[string(key)] = value
		}
	}
	return result, nil
}

func (e *TieredDB) NewIter() MultiIterator {
	return &TieredIter{engine: e, keys: e.allKeys(), index: 0}
}

func (e *TieredDB) NewRangeIter(start, end []byte) MultiIterator {
	keys := e.allKeys()
	
	startIdx := 0
	if start != nil {
		for i, k := range keys {
			if string(k) >= string(start) {
				startIdx = i
				break
			}
		}
	}
	
	endIdx := len(keys)
	if end != nil {
		for i, k := range keys {
			if string(k) > string(end) {
				endIdx = i
				break
			}
		}
	}
	
	return &TieredIter{engine: e, keys: keys[startIdx:endIdx], index: 0}
}

func (e *TieredDB) allKeys() [][]byte {
	e.mu.RLock()
	defer e.mu.RUnlock()

	keys := make([][]byte, 0)
	for k := range e.memTable {
		keys = append(keys, []byte(k))
	}
	for _, level := range e.levels {
		for k := range level {
			keys = append(keys, []byte(k))
		}
	}
	return keys
}

func (e *TieredDB) Compact() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	for i := 0; i < len(e.levels)-1; i++ {
		for k, v := range e.levels[i+1] {
			e.levels[i][k] = v
		}
		e.levels[i+1] = make(map[string][]byte)
	}
	return nil
}

func (e *TieredDB) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.memTable = make(map[string][]byte)
	for i := range e.levels {
		e.levels[i] = make(map[string][]byte)
	}
	return nil
}

func (e *TieredDB) GetStats() map[string]interface{} {
	e.mu.RLock()
	defer e.mu.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range e.stats {
		stats[k] = v
	}
	levelSizes := make([]int, len(e.levels))
	for i, level := range e.levels {
		levelSizes[i] = len(level)
	}
	stats["level_sizes"] = levelSizes
	stats["engine"] = "tiered"
	return stats
}

type TieredIter struct {
	engine *TieredDB
	keys   [][]byte
	index  int
}

func (it *TieredIter) Valid() bool  { return it.index < len(it.keys) }
func (it *TieredIter) Next()        { it.index++ }
func (it *TieredIter) Key() []byte {
	if it.index < len(it.keys) {
		return it.keys[it.index]
	}
	return nil
}
func (it *TieredIter) Value() []byte {
	if it.index < len(it.keys) {
		if val, _ := it.engine.Get(it.keys[it.index]); val != nil {
			return val
		}
	}
	return nil
}
func (it *TieredIter) Close() {}

type MultiEngineFactory struct{}

func (f *MultiEngineFactory) Create(engineType MultiEngineType, config map[string]interface{}) (MultiStorage, error) {
	switch engineType {
	case MultiEngineMemory:
		return NewInMemoryDB(), nil
	case MultiEngineRocksDB:
		numLevels := 3
		if levels, ok := config["num_levels"].(int); ok {
			numLevels = levels
		}
		return NewTieredDB(numLevels), nil
	case MultiEngineLSM:
		return NewInMemoryDB(), nil
	default:
		return nil, fmt.Errorf("tipo de engine desconhecido: %s", engineType)
	}
}
