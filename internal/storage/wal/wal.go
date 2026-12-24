package wal

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path"
	"sync"
	"time"
)

type WAL struct {
	file       *os.File
	mu         sync.Mutex
	path       string
	logOffset  int64
	segmentSize int64
}

type WALEntry struct {
	Timestamp int64
	Operation Operation
	Collection string
	Key       []byte
	Value     []byte
	TxnID     uint64
}

type Operation byte

const (
	OpInsert Operation = iota
	OpUpdate
	OpDelete
)

func NewWAL(dir string) (*WAL, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	filename := fmt.Sprintf("wal_%d.log", time.Now().Unix())
	filepath := path.Join(dir, filename)

	file, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}

	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}

	wal := &WAL{
		file:        file,
		path:        filepath,
		logOffset:   stat.Size(),
		segmentSize: 64 * 1024 * 1024,
	}

	return wal, nil
}

func (w *WAL) Write(entry *WALEntry) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	data, err := entry.Marshal()
	if err != nil {
		return err
	}

	_, err = w.file.Write(data)
	if err != nil {
		return err
	}

	w.logOffset += int64(len(data))
	return nil
}

func (w *WAL) Read(offset int64, length int) ([]*WALEntry, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	_, err := w.file.Seek(offset, io.SeekStart)
	if err != nil {
		return nil, err
	}

	entries := make([]*WALEntry, 0)
	read := 0

	for read < length {
		header := make([]byte, 18)
		n, err := w.file.Read(header)
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		read += n

		if n < 18 {
			break
		}

		valueLen := binary.BigEndian.Uint32(header[14:])

		if read+int(valueLen) > length {
			break
		}

		value := make([]byte, valueLen)
		n, err = w.file.Read(value)
		if err != nil {
			break
		}
		read += n

		entry := &WALEntry{}
		if err := entry.Unmarshal(append(header, value...)); err != nil {
			continue
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

func (w *WAL) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Sync()
}

func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Close()
}

func (w *WAL) Truncate() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.file.Close(); err != nil {
		return err
	}

	newFilename := fmt.Sprintf("wal_%d.log", time.Now().Unix())
	filepath := path.Join(path.Dir(w.path), newFilename)

	file, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}

	w.file = file
	w.path = filepath
	w.logOffset = 0

	return nil
}

func (e *WALEntry) Marshal() ([]byte, error) {
	buf := make([]byte, 18+len(e.Value))

	binary.BigEndian.PutUint64(buf[0:8], uint64(e.Timestamp))
	buf[8] = byte(e.Operation)
	binary.BigEndian.PutUint32(buf[9:13], uint32(len(e.Collection)))
	binary.BigEndian.PutUint32(buf[13:17], uint32(len(e.Key)))
	binary.BigEndian.PutUint32(buf[17:21], uint32(len(e.Value)))
	binary.BigEndian.PutUint64(buf[21:29], e.TxnID)

	copy(buf[29:29+len(e.Collection)], e.Collection)
	copy(buf[29+len(e.Collection):29+len(e.Collection)+len(e.Key)], e.Key)
	copy(buf[29+len(e.Collection)+len(e.Key):], e.Value)

	return buf, nil
}

func (e *WALEntry) Unmarshal(data []byte) error {
	if len(data) < 29 {
		return fmt.Errorf("dados insuficientes")
	}

	e.Timestamp = int64(binary.BigEndian.Uint64(data[0:8]))
	e.Operation = Operation(data[8])
	collLen := int(binary.BigEndian.Uint32(data[9:13]))
	keyLen := int(binary.BigEndian.Uint32(data[13:17]))
	valLen := int(binary.BigEndian.Uint32(data[17:21]))
	e.TxnID = binary.BigEndian.Uint64(data[21:29])

	offset := 29
	if len(data) < offset+collLen+keyLen+valLen {
		return fmt.Errorf("dados incompletos")
	}

	e.Collection = string(data[offset : offset+collLen])
	offset += collLen
	e.Key = data[offset : offset+keyLen]
	offset += keyLen
	e.Value = data[offset : offset+valLen]

	return nil
}

var _ = fmt.Sprintf
