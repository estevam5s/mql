package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"time"
)

type Snapshot struct {
	ID        uint64
	Timestamp time.Time
	Data      map[string]map[string]interface{}
	Metadata  SnapshotMetadata
}

type SnapshotMetadata struct {
	Database  string
	SizeBytes int64
	Checksum string
}

type SnapshotManager struct {
	snapshotDir string
	currentID   uint64
}

func NewSnapshotManager(snapshotDir string) *SnapshotManager {
	os.MkdirAll(snapshotDir, 0755)
	
	return &SnapshotManager{
		snapshotDir: snapshotDir,
		currentID:   0,
	}
}

func (sm *SnapshotManager) CreateSnapshot(dbName string, data map[string]map[string]interface{}) (*Snapshot, error) {
	sm.currentID++
	
	snapshot := &Snapshot{
		ID:        sm.currentID,
		Timestamp: time.Now(),
		Data:      data,
		Metadata: SnapshotMetadata{
			Database: dbName,
		},
	}

	if err := sm.saveSnapshot(snapshot); err != nil {
		return nil, err
	}

	return snapshot, nil
}

func (sm *SnapshotManager) saveSnapshot(s *Snapshot) error {
	filename := fmt.Sprintf("snapshot_%d.json", s.ID)
	filepath := path.Join(sm.snapshotDir, filename)

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal snapshot: %v", err)
	}

	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write snapshot: %v", err)
	}

	s.Metadata.SizeBytes = int64(len(data))
	s.Metadata.Checksum = fmt.Sprintf("%x", len(data))

	return nil
}

func (sm *SnapshotManager) LoadSnapshot(id uint64) (*Snapshot, error) {
	filename := fmt.Sprintf("snapshot_%d.json", id)
	filepath := path.Join(sm.snapshotDir, filename)

	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("snapshot not found: %d", id)
	}

	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, fmt.Errorf("failed to unmarshal snapshot: %v", err)
	}

	return &snapshot, nil
}

func (sm *SnapshotManager) ListSnapshots() ([]Snapshot, error) {
	entries, err := os.ReadDir(sm.snapshotDir)
	if err != nil {
		return nil, err
	}

	snapshots := make([]Snapshot, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		data, err := os.ReadFile(path.Join(sm.snapshotDir, entry.Name()))
		if err != nil {
			continue
		}

		var snapshot Snapshot
		if err := json.Unmarshal(data, &snapshot); err != nil {
			continue
		}

		snapshots = append(snapshots, snapshot)
	}

	return snapshots, nil
}

func (sm *SnapshotManager) DeleteSnapshot(id uint64) error {
	filename := fmt.Sprintf("snapshot_%d.json", id)
	filepath := path.Join(sm.snapshotDir, filename)

	return os.Remove(filepath)
}
