package index

import (
	"fmt"
	"sync"
)

type IndexManager struct {
	mu          sync.RWMutex
	indexes     map[string]map[string]*BTreeIndex
	collections map[string][]string
}

func NewIndexManager() *IndexManager {
	return &IndexManager{
		indexes:     make(map[string]map[string]*BTreeIndex),
		collections: make(map[string][]string),
	}
}

func (im *IndexManager) CreateIndex(collection, field string, unique bool) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	if _, ok := im.indexes[collection]; !ok {
		im.indexes[collection] = make(map[string]*BTreeIndex)
		im.collections[collection] = []string{}
	}

	if _, ok := im.indexes[collection][field]; ok {
		return fmt.Errorf("índice já existe para %s.%s", collection, field)
	}

	idx := NewBTreeIndex(32, field, collection, unique)
	im.indexes[collection][field] = idx
	im.collections[collection] = append(im.collections[collection], field)

	return nil
}

func (im *IndexManager) DropIndex(collection, field string) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	if _, ok := im.indexes[collection]; !ok {
		return fmt.Errorf("collection não encontrada: %s", collection)
	}

	if _, ok := im.indexes[collection][field]; !ok {
		return fmt.Errorf("índice não encontrado: %s.%s", collection, field)
	}

	delete(im.indexes[collection], field)

	for i, f := range im.collections[collection] {
		if f == field {
			im.collections[collection] = append(im.collections[collection][:i], im.collections[collection][i+1:]...)
			break
		}
	}

	return nil
}

func (im *IndexManager) Insert(collection string, document map[string]interface{}) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	if _, ok := im.indexes[collection]; !ok {
		return nil
	}

	docID := fmt.Sprintf("%v", document)

	for field, idx := range im.indexes[collection] {
		if val, ok := document[field]; ok {
			key := []byte(fmt.Sprintf("%v", val))
			if err := idx.Insert(key, docID); err != nil {
				return err
			}
		}
	}

	return nil
}

func (im *IndexManager) Delete(collection string, document map[string]interface{}) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	if _, ok := im.indexes[collection]; !ok {
		return nil
	}

	for field, idx := range im.indexes[collection] {
		if val, ok := document[field]; ok {
			key := []byte(fmt.Sprintf("%v", val))
			_ = idx.Delete(key)
		}
	}

	return nil
}

func (im *IndexManager) Search(collection, field string, value interface{}) (interface{}, bool) {
	im.mu.RLock()
	defer im.mu.RUnlock()

	if _, ok := im.indexes[collection]; !ok {
		return nil, false
	}

	idx, ok := im.indexes[collection][field]
	if !ok {
		return nil, false
	}

	key := []byte(fmt.Sprintf("%v", value))
	return idx.Search(key)
}

func (im *IndexManager) RangeScan(collection, field string, start, end interface{}) []interface{} {
	im.mu.RLock()
	defer im.mu.RUnlock()

	if _, ok := im.indexes[collection]; !ok {
		return nil
	}

	idx, ok := im.indexes[collection][field]
	if !ok {
		return nil
	}

	startKey := []byte(fmt.Sprintf("%v", start))
	endKey := []byte(fmt.Sprintf("%v", end))

	return idx.RangeScan(startKey, endKey)
}

func (im *IndexManager) ListIndexes(collection string) []map[string]interface{} {
	im.mu.RLock()
	defer im.mu.RUnlock()

	var result []map[string]interface{}

	if indexes, ok := im.indexes[collection]; ok {
		for _, idx := range indexes {
			stats := idx.GetStats()
			result = append(result, stats)
		}
	}

	return result
}

func (im *IndexManager) GetStats() map[string]interface{} {
	im.mu.RLock()
	defer im.mu.RUnlock()

	totalIndexes := 0
	collectionsWithIndexes := 0

	for _, indexes := range im.indexes {
		if len(indexes) > 0 {
			collectionsWithIndexes++
			totalIndexes += len(indexes)
		}
	}

	return map[string]interface{}{
		"total_indexes":           totalIndexes,
		"collections_with_indexes": collectionsWithIndexes,
	}
}

var _ = fmt.Sprintf
