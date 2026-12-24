package lsm

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path"
	"sort"
)

type SSTable struct {
	dir         string
	maxFileSize int64
	bf          *BloomFilter
}

type SSTableFile struct {
	Path       string
	MinKey     []byte
	MaxKey     []byte
	Index      map[string]int64
	IndexOffset int64
	FileSize   int64
	Level      int
	Sequence   int
}

type BloomFilter struct {
	bitset []byte
	size   int
	hashes int
}

func NewSSTable(dir string, maxFileSize int64) (*SSTable, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	ss := &SSTable{
		dir:         dir,
		maxFileSize: maxFileSize,
		bf:          NewBloomFilter(10000, 0.01),
	}

	return ss, nil
}

func NewBloomFilter(size int, falsePositiveRate float64) *BloomFilter {
	m := int(-float64(size) * float64(size) * 0.4804530139182014 / float64(size*size*size))
	if m < 64 {
		m = 64
	}

	k := int(0.693147180559945 * float64(m) / float64(size))
	if k < 1 {
		k = 1
	}

	return &BloomFilter{
		bitset: make([]byte, m/8),
		size:   m,
		hashes: k,
	}
}

func (bf *BloomFilter) Add(key []byte) {
	for i := 0; i < bf.hashes; i++ {
		h := crc32.ChecksumIEEE(key) * uint32(i+1)
		pos := int(h) % bf.size
		bf.bitset[pos/8] |= 1 << (pos % 8)
	}
}

func (bf *BloomFilter) MightContain(key []byte) bool {
	for i := 0; i < bf.hashes; i++ {
		h := crc32.ChecksumIEEE(key) * uint32(i+1)
		pos := int(h) % bf.size
		if bf.bitset[pos/8]&(1<<(pos%8)) == 0 {
			return false
		}
	}
	return true
}

func (ss *SSTable) Write(data map[string][]byte, level int) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	minKey := []byte(keys[0])
	maxKey := []byte(keys[len(keys)-1])

	filename := fmt.Sprintf("sstable_L%d_%d.sst", level, len(data))
	filepath := path.Join(ss.dir, filename)

	file, err := os.Create(filepath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	index := make(map[string]int64)
	var indexData []byte
	var offset int64 = 0

	for _, key := range keys {
		value := data[key]
		ss.bf.Add([]byte(key))

		keyLen := uint32(len(key))
		valLen := uint32(len(value))
		entryLen := 4 + 4 + int(keyLen) + int(valLen)

		entry := make([]byte, entryLen)
		binary.BigEndian.PutUint32(entry[0:4], keyLen)
		binary.BigEndian.PutUint32(entry[4:8], valLen)
		copy(entry[8:8+keyLen], []byte(key))
		copy(entry[8+keyLen:], value)

		crc := crc32.ChecksumIEEE(entry)
		crcBytes := make([]byte, 4)
		binary.BigEndian.PutUint32(crcBytes, crc)

		n, err := file.Write(append(crcBytes, entry...))
		if err != nil {
			return "", err
		}
		offset += int64(n)

		index[key] = offset
	}

	indexData, err = ss.writeIndex(index)
	if err != nil {
		return "", err
	}

	_, err = file.Write(indexData)
	if err != nil {
		return "", err
	}

	footer := make([]byte, 8)
	binary.BigEndian.PutUint64(footer[0:8], uint64(offset))

	_, err = file.Write(footer)
	if err != nil {
		return "", err
	}

	_ = file.Name()
	_ = minKey
	_ = maxKey

	return filepath, nil
}

func (ss *SSTable) writeIndex(index map[string]int64) ([]byte, error) {
	var buf []byte

	sortedKeys := make([]string, 0, len(index))
	for k := range index {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)

	for _, key := range sortedKeys {
		offset := index[key]
		keyBytes := []byte(key)

		entry := make([]byte, 8+4+len(keyBytes))
		binary.BigEndian.PutUint64(entry[0:8], uint64(offset))
		binary.BigEndian.PutUint32(entry[8:12], uint32(len(keyBytes)))
		copy(entry[12:], keyBytes)

		buf = append(buf, entry...)
	}

	return buf, nil
}

func (ss *SSTable) Read(filename string) (map[string][]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}

	footer := make([]byte, 8)
	_, err = file.ReadAt(footer, stat.Size()-8)
	if err != nil {
		return nil, err
	}

	indexOffset := int64(binary.BigEndian.Uint64(footer[0:8]))

	index, err := ss.readIndex(file, indexOffset)
	if err != nil {
		return nil, err
	}

	data := make(map[string][]byte)

	for key, offset := range index {
		entry, err := ss.readEntry(file, offset)
		if err != nil {
			continue
		}
		data[key] = entry
	}

	return data, nil
}

func (ss *SSTable) readIndex(file *os.File, offset int64) (map[string]int64, error) {
	index := make(map[string]int64)

	_, err := file.Seek(offset, io.SeekStart)
	if err != nil {
		return nil, err
	}

	for {
		header := make([]byte, 12)
		n, err := file.Read(header)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if n < 12 {
			break
		}

		off := binary.BigEndian.Uint64(header[0:8])
		keyLen := int(binary.BigEndian.Uint32(header[8:12]))

		keyBytes := make([]byte, keyLen)
		_, err = file.Read(keyBytes)
		if err != nil {
			break
		}

		index[string(keyBytes)] = int64(off)
	}

	return index, nil
}

func (ss *SSTable) readEntry(file *os.File, offset int64) ([]byte, error) {
	_, err := file.Seek(offset, io.SeekStart)
	if err != nil {
		return nil, err
	}

	crcBuf := make([]byte, 4)
	_, err = file.Read(crcBuf)
	if err != nil {
		return nil, err
	}

	header := make([]byte, 8)
	_, err = file.Read(header)
	if err != nil {
		return nil, err
	}

	keyLen := int(binary.BigEndian.Uint32(header[0:4]))
	valLen := int(binary.BigEndian.Uint32(header[4:8]))

	data := make([]byte, keyLen+valLen)
	_, err = file.Read(data)
	if err != nil {
		return nil, err
	}

	return data[keyLen:], nil
}

func (ss *SSTable) Get(key []byte, files []SSTableFile) ([]byte, error) {
	if !ss.bf.MightContain(key) {
		return nil, nil
	}

	for i := len(files) - 1; i >= 0; i-- {
		file := files[i]
		if offset, ok := file.Index[string(key)]; ok {
			entry, err := ss.readEntryFile(file.Path, offset)
			if err != nil {
				return nil, err
			}
			return entry, nil
		}
	}

	return nil, nil
}

func (ss *SSTable) readEntryFile(filepath string, offset int64) ([]byte, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return ss.readEntry(file, offset)
}

func (ss *SSTable) Compact(sstFiles []SSTableFile, level int) ([]SSTableFile, error) {
	if len(sstFiles) < 2 {
		return sstFiles, nil
	}

	merged := make(map[string][]byte)
	for _, sf := range sstFiles {
		data, err := ss.Read(sf.Path)
		if err != nil {
			return nil, err
		}
		for k, v := range data {
			merged[k] = v
		}
	}

	newFile, err := ss.Write(merged, level)
	if err != nil {
		return nil, err
	}

	for _, sf := range sstFiles {
		os.Remove(sf.Path)
	}

	return []SSTableFile{{Path: newFile}}, nil
}
