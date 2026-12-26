package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func writeAtomic(path string, raw []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// SaveSnapshot writes snapshots/<id>.json and a last-snapshot.json copy below
// storeDir so the UI can offer one-click restore.
func SaveSnapshot(storeDir string, snap *Snapshot) error {
	if storeDir == "" {
		return nil
	}
	if snap.ID == "" {
		snap.ID = time.Now().Format("20060102-150405")
	}
	snapDir := filepath.Join(storeDir, "snapshots")
	if err := os.MkdirAll(snapDir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomic(filepath.Join(snapDir, snap.ID+".json"), raw); err != nil {
		return err
	}
	return writeAtomic(filepath.Join(storeDir, "last-snapshot.json"), raw)
}

// LoadLastSnapshot loads the snapshot written by the most recent Optimize call.
func LoadLastSnapshot(storeDir string) (*Snapshot, error) {
	raw, err := os.ReadFile(filepath.Join(storeDir, "last-snapshot.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("没有找到可还原的优化记录")
		}
		return nil, err
	}
	var snap Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, fmt.Errorf("优化记录格式损坏：%w", err)
	}
	return &snap, nil
}

// HasLastSnapshot reports whether a restore point exists.
func HasLastSnapshot(storeDir string) bool {
	_, err := os.Stat(filepath.Join(storeDir, "last-snapshot.json"))
	return err == nil
}
