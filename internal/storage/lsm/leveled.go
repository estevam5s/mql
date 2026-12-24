package lsm

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
)

const (
	MaxLevels           = 7
	LevelMultiplier     = 10
	DefaultBlockSize    = 4096
	DefaultBloomSize   = 10000
	MaxMemTableSize     = 64 * 1024 * 1024
)

type LeveledSSTable struct {
	dir           string
	levels        [][]SSTableFile
	maxFileSize   int64
	blockCache    *BlockCache
	bloomFilters map[string]*BloomFilter
	mu           sync.RWMutex
}

type BlockCache struct {
	mu       sync.Mutex
	cache    map[string][]byte
	maxSize  int
	hits     int64
	misses   int64
}

func NewBlockCache(maxSize int) *BlockCache {
	return &BlockCache{
		cache:   make(map[string][]byte),
		maxSize: maxSize,
	}
}

func (bc *BlockCache) Get(key string) ([]byte, bool) {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	
	val, ok := bc.cache[key]
	if ok {
		atomic.AddInt64(&bc.hits, 1)
	} else {
		atomic.AddInt64(&bc.misses, 1)
	}
	return val, ok
}

func (bc *BlockCache) Set(key string, value []byte) {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	
	if len(bc.cache) >= bc.maxSize {
		for k := range bc.cache {
			delete(bc.cache, k)
			break
		}
	}
	bc.cache[key] = value
}

func (bc *BlockCache) Stats() (hits, misses int64) {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	return atomic.LoadInt64(&bc.hits), atomic.LoadInt64(&bc.misses)
}

func NewLeveledSSTable(dir string, maxFileSize int64) (*LeveledSSTable, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	lsst := &LeveledSSTable{
		dir:           dir,
		levels:        make([][]SSTableFile, MaxLevels),
		maxFileSize:   maxFileSize,
		blockCache:    NewBlockCache(1000),
		bloomFilters:  make(map[string]*BloomFilter),
	}

	if err := lsst.loadExistingFiles(); err != nil {
		return nil, err
	}

	return lsst, nil
}

func (lsst *LeveledSSTable) loadExistingFiles() error {
	sstDir := path.Join(lsst.dir, "sst")
	if _, err := os.Stat(sstDir); os.IsNotExist(err) {
		return nil
	}

	entries, err := os.ReadDir(sstDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".sst" {
			parts := parseSSTableName(entry.Name())
			if parts != nil {
				filePath := path.Join(sstDir, entry.Name())
				sf := SSTableFile{
					Path:     filePath,
					Level:    parts.level,
					Sequence: parts.sequence,
				}
				if parts.level < MaxLevels {
					lsst.levels[parts.level] = append(lsst.levels[parts.level], sf)
				}
			}
		}
	}

	for level := 0; level < MaxLevels; level++ {
		sort.Slice(lsst.levels[level], func(i, j int) bool {
			return lsst.levels[level][i].Sequence < lsst.levels[level][j].Sequence
		})
	}

	return nil
}

type sstableParts struct {
	level    int
	sequence int
}

func parseSSTableName(name string) *sstableParts {
	var lvl, seq int
	_, err := fmt.Sscanf(name, "sstable_L%d_%d.sst", &lvl, &seq)
	if err != nil {
		return nil
	}
	return &sstableParts{level: lvl, sequence: seq}
}

func (lsst *LeveledSSTable) Write(data map[string][]byte, level int) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	sstDir := path.Join(lsst.dir, "sst")
	sequence := lsst.getNextSequence(level)
	filename := fmt.Sprintf("sstable_L%d_%d.sst", level, sequence)
	filepath := path.Join(sstDir, filename)

	file, err := os.Create(filepath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	bf := NewBloomFilter(len(data)*2, 0.01)
	index := make(map[string]int64)
	var offset int64 = 0

	for _, key := range keys {
		value := data[key]
		bf.Add([]byte(key))

		block := lsst.encodeBlock(key, value)
		n, err := file.Write(block)
		if err != nil {
			return "", err
		}
		offset += int64(n)
		index[key] = offset - int64(len(block))
	}

	indexData, err := lsst.encodeIndex(index)
	if err != nil {
		return "", err
	}

	indexOffset, err := file.Write(indexData)
	if err != nil {
		return "", err
	}

	footer := make([]byte, 16)
	binary.BigEndian.PutUint64(footer[0:8], uint64(offset))
	binary.BigEndian.PutUint64(footer[8:16], uint64(indexOffset))
	file.Write(footer)

	lsst.mu.Lock()
	lsst.bloomFilters[filename] = bf
	lsst.levels[level] = append(lsst.levels[level], SSTableFile{
		Path:     filepath,
		Level:    level,
		Sequence: sequence,
		Index:    index,
	})
	lsst.mu.Unlock()

	return filepath, nil
}

func (lsst *LeveledSSTable) encodeBlock(key string, value []byte) []byte {
	var data []byte
	
	keyBytes := []byte(key)
	data = append(data, encodeVarint(int64(len(keyBytes)))...)
	data = append(data, keyBytes...)
	
	data = append(data, encodeVarint(int64(len(value)))...)
	data = append(data, value...)
	
	padding := (DefaultBlockSize - len(data)%DefaultBlockSize) % DefaultBlockSize
	data = append(data, make([]byte, padding)...)
	
	crc := crc32.ChecksumIEEE(data)
	crcBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(crcBytes, crc)
	
	return append(crcBytes, data...)
}

func (lsst *LeveledSSTable) decodeBlock(data []byte) (string, []byte, error) {
	if len(data) < 4 {
		return "", nil, fmt.Errorf("bloco muito pequeno")
	}

	storedCRC := binary.BigEndian.Uint32(data[:4])
	data = data[4:]

	computedCRC := crc32.ChecksumIEEE(data)
	if storedCRC != computedCRC {
		return "", nil, fmt.Errorf("CRC mismatch")
	}

	offset := 0
	keyLen, n := decodeVarint(data[offset:])
	offset += n
	
	key := string(data[offset : offset+int(keyLen)])
	offset += int(keyLen)

	valLen, n := decodeVarint(data[offset:])
	offset += n
	
	value := data[offset : offset+int(valLen)]

	return key, value, nil
}

func encodeVarint(x int64) []byte {
	var buf []byte
	for x >= 0x80 {
		buf = append(buf, byte(x|0x80))
		x >>= 7
	}
	buf = append(buf, byte(x))
	return buf
}

func decodeVarint(data []byte) (int64, int) {
	var x int64
	var s int
	for i, b := range data {
		if b < 0x80 {
			return x | int64(b)<<s, i + 1
		}
		x |= int64(b&0x7F) << s
		s += 7
	}
	return 0, 0
}

func (lsst *LeveledSSTable) encodeIndex(index map[string]int64) ([]byte, error) {
	var data []byte
	
	sortedKeys := make([]string, 0, len(index))
	for k := range index {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)

	for _, key := range sortedKeys {
		offset := index[key]
		data = append(data, encodeVarint(offset)...)
		data = append(data, encodeVarint(int64(len(key)))...)
		data = append(data, []byte(key)...)
	}

	return data, nil
}

func (lsst *LeveledSSTable) decodeIndex(data []byte) (map[string]int64, error) {
	index := make(map[string]int64)
	offset := 0

	for offset < len(data) {
		off, n := decodeVarint(data[offset:])
		offset += n

		if offset >= len(data) {
			break
		}

		keyLen, n := decodeVarint(data[offset:])
		offset += n

		key := string(data[offset : offset+int(keyLen)])
		offset += int(keyLen)

		index[key] = off
	}

	return index, nil
}

func (lsst *LeveledSSTable) getNextSequence(level int) int {
	lsst.mu.Lock()
	defer lsst.mu.Unlock()

	maxSeq := 0
	for _, f := range lsst.levels[level] {
		if f.Sequence > maxSeq {
			maxSeq = f.Sequence
		}
	}
	return maxSeq + 1
}

func (lsst *LeveledSSTable) Get(key []byte) ([]byte, error) {
	keyStr := string(key)

	lsst.mu.RLock()
	defer lsst.mu.RUnlock()

	for level := 0; level < MaxLevels; level++ {
		for i := len(lsst.levels[level]) - 1; i >= 0; i-- {
			sf := lsst.levels[level][i]

			if bf, ok := lsst.bloomFilters[filepath.Base(sf.Path)]; ok {
				if !bf.MightContain(key) {
					continue
				}
			}

			if sf.Index != nil {
				if offset, ok := sf.Index[keyStr]; ok {
					value, err := lsst.readValue(sf.Path, offset)
					if err != nil {
						return nil, err
					}
					return value, nil
				}
			}
		}
	}

	return nil, nil
}

func (lsst *LeveledSSTable) readValue(filepath string, offset int64) ([]byte, error) {
	cacheKey := fmt.Sprintf("%s:%d", filepath, offset)
	if val, ok := lsst.blockCache.Get(cacheKey); ok {
		return val, nil
	}

	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data := make([]byte, DefaultBlockSize)
	n, err := file.ReadAt(data, offset)
	if err != nil && err != io.EOF {
		return nil, err
	}

	key, value, err := lsst.decodeBlock(data[:n])
	if err != nil {
		return nil, err
	}

	_ = key

	lsst.blockCache.Set(cacheKey, value)
	return value, nil
}

func (lsst *LeveledSSTable) Compact() error {
	lsst.mu.Lock()
	defer lsst.mu.Unlock()

	for level := 0; level < MaxLevels-1; level++ {
		if len(lsst.levels[level]) >= LevelMultiplier {
			if err := lsst.compactLevel(level); err != nil {
				return err
			}
		}
	}

	return nil
}

func (lsst *LeveledSSTable) compactLevel(level int) error {
	files := lsst.levels[level]
	if len(files) < LevelMultiplier {
		return nil
	}

	merged := make(map[string][]byte)
	var filesToRemove []SSTableFile

	for _, sf := range files[:LevelMultiplier] {
		data, err := lsst.readSSTable(sf.Path)
		if err != nil {
			continue
		}
		for k, v := range data {
			merged[k] = v
		}
		filesToRemove = append(filesToRemove, sf)
	}

	newFile, err := lsst.Write(merged, level+1)
	if err != nil {
		return err
	}

	for _, sf := range filesToRemove {
		os.Remove(sf.Path)
		delete(lsst.bloomFilters, filepath.Base(sf.Path))
	}

	newFiles := make([]SSTableFile, 0, len(files)-LevelMultiplier+1)
	for _, sf := range files[LevelMultiplier:] {
		newFiles = append(newFiles, sf)
	}
	newFiles = append(newFiles, SSTableFile{
		Path:     newFile,
		Level:    level + 1,
		Sequence: lsst.getNextSequence(level + 1),
	})
	lsst.levels[level] = newFiles

	return nil
}

func (lsst *LeveledSSTable) readSSTable(filepath string) (map[string][]byte, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}

	footer := make([]byte, 16)
	_, err = file.ReadAt(footer, stat.Size()-16)
	if err != nil {
		return nil, err
	}

	indexOffset := int64(binary.BigEndian.Uint64(footer[8:16]))

	indexData := make([]byte, stat.Size()-16-indexOffset)
	_, err = file.ReadAt(indexData, indexOffset)
	if err != nil {
		return nil, err
	}

	index, err := lsst.decodeIndex(indexData)
	if err != nil {
		return nil, err
	}

	data := make(map[string][]byte)
	for key, offset := range index {
		value, err := lsst.readValue(filepath, offset)
		if err != nil {
			continue
		}
		data[key] = value
	}

	return data, nil
}

func (lsst *LeveledSSTable) GetStats() map[string]interface{} {
	lsst.mu.RLock()
	defer lsst.mu.RUnlock()

	stats := make(map[string]interface{})
	totalFiles := 0
	totalSize := int64(0)

	for level := 0; level < MaxLevels; level++ {
		levelFiles := len(lsst.levels[level])
		totalFiles += levelFiles

		for _, sf := range lsst.levels[level] {
			if info, err := os.Stat(sf.Path); err == nil {
				totalSize += info.Size()
			}
		}

		stats[fmt.Sprintf("level_%d_files", level)] = levelFiles
	}

	hits, misses := lsst.blockCache.Stats()
	stats["total_files"] = totalFiles
	stats["total_size_bytes"] = totalSize
	stats["cache_hits"] = hits
	stats["cache_misses"] = misses

	return stats
}

func (lsst *LeveledSSTable) ForceCompact() error {
	for level := 0; level < MaxLevels-1; level++ {
		for len(lsst.levels[level]) >= 2 {
			if err := lsst.compactLevel(level); err != nil {
				return err
			}
		}
	}
	return nil
}
