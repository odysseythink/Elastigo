package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SnapshotInfo holds metadata for a snapshot.
type SnapshotInfo struct {
	Snapshot  string   `json:"snapshot"`
	Indices   []string `json:"indices"`
	State     string   `json:"state"`
	StartTime string   `json:"start_time"`
	EndTime   string   `json:"end_time"`
}

// CreateSnapshot writes a snapshot to the repository's location directory.
// Each index is written as a JSONL file (one JSON object per line) and a
// _snapshot.json metadata file is written alongside.
//
// getDocsFn is called with each index name and returns that index's documents.
func CreateSnapshot(
	repo *Repository,
	snapshotName string,
	indexNames []string,
	getDocsFn func(indexName string) ([]map[string]interface{}, error),
) (*SnapshotInfo, error) {
	if repo == nil {
		return nil, fmt.Errorf("repository is nil")
	}

	startTime := time.Now().UTC().Format(time.RFC3339)

	snapshotDir := filepath.Join(repo.Location, snapshotName)
	if err := os.MkdirAll(snapshotDir, 0o755); err != nil {
		return nil, fmt.Errorf("create snapshot directory [%s]: %w", snapshotDir, err)
	}

	capturedIndices := make([]string, 0, len(indexNames))
	for _, idxName := range indexNames {
		docs, err := getDocsFn(idxName)
		if err != nil {
			return nil, fmt.Errorf("get docs for index [%s]: %w", idxName, err)
		}

		dataFile := filepath.Join(snapshotDir, idxName+".jsonl")
		f, err := os.Create(dataFile)
		if err != nil {
			return nil, fmt.Errorf("create snapshot data file [%s]: %w", dataFile, err)
		}

		enc := json.NewEncoder(f)
		for _, doc := range docs {
			if err := enc.Encode(doc); err != nil {
				_ = f.Close()
				return nil, fmt.Errorf("encode doc for index [%s]: %w", idxName, err)
			}
		}
		if err := f.Close(); err != nil {
			return nil, fmt.Errorf("close snapshot data file [%s]: %w", dataFile, err)
		}
		capturedIndices = append(capturedIndices, idxName)
	}

	endTime := time.Now().UTC().Format(time.RFC3339)

	info := &SnapshotInfo{
		Snapshot:  snapshotName,
		Indices:   capturedIndices,
		State:     "SUCCESS",
		StartTime: startTime,
		EndTime:   endTime,
	}

	metaFile := filepath.Join(snapshotDir, "_snapshot.json")
	metaBytes, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal snapshot metadata: %w", err)
	}
	if err := os.WriteFile(metaFile, metaBytes, 0o644); err != nil {
		return nil, fmt.Errorf("write snapshot metadata [%s]: %w", metaFile, err)
	}

	return info, nil
}

// GetSnapshot reads a snapshot's metadata from the repository's location.
func GetSnapshot(repo *Repository, snapshotName string) (*SnapshotInfo, error) {
	if repo == nil {
		return nil, fmt.Errorf("repository is nil")
	}

	metaFile := filepath.Join(repo.Location, snapshotName, "_snapshot.json")
	data, err := os.ReadFile(metaFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("snapshot [%s] not found in repository [%s]", snapshotName, repo.Name)
		}
		return nil, fmt.Errorf("read snapshot metadata: %w", err)
	}

	var info SnapshotInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("unmarshal snapshot metadata: %w", err)
	}
	return &info, nil
}
