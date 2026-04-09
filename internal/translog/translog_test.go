package translog

import (
	"os"
	"testing"
)

func TestTranslogWriteAndRead(t *testing.T) {
	// Create a temporary file for testing.
	tmpFile, err := os.CreateTemp("", "translog-*.log")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	tmpFile.Close()
	path := tmpFile.Name()
	defer os.Remove(path)

	// Open translog and write 2 entries.
	tlog, err := Open(path)
	if err != nil {
		t.Fatalf("open translog: %v", err)
	}

	entry1 := Entry{
		Op:     OpIndex,
		DocID:  "doc1",
		Source: []byte(`{"name":"Alice"}`),
	}
	entry2 := Entry{
		Op:    OpDelete,
		DocID: "doc2",
	}

	if err := tlog.Append(entry1); err != nil {
		t.Fatalf("append entry1: %v", err)
	}
	if err := tlog.Append(entry2); err != nil {
		t.Fatalf("append entry2: %v", err)
	}

	if err := tlog.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	if err := tlog.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// Reopen and verify entries.
	tlog2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen translog: %v", err)
	}
	defer tlog2.Close()

	entries, err := tlog2.ReadAll()
	if err != nil {
		t.Fatalf("read all: %v", err)
	}

	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}

	if entries[0].Op != OpIndex {
		t.Errorf("expected op OpIndex, got %d", entries[0].Op)
	}
	if entries[0].DocID != "doc1" {
		t.Errorf("expected docID doc1, got %s", entries[0].DocID)
	}
	if string(entries[0].Source) != `{"name":"Alice"}` {
		t.Errorf("expected source, got %s", string(entries[0].Source))
	}

	if entries[1].Op != OpDelete {
		t.Errorf("expected op OpDelete, got %d", entries[1].Op)
	}
	if entries[1].DocID != "doc2" {
		t.Errorf("expected docID doc2, got %s", entries[1].DocID)
	}
}

func TestTranslogCheckpoint(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "translog-*.log")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	tmpFile.Close()
	path := tmpFile.Name()
	defer os.Remove(path)

	tlog, err := Open(path)
	if err != nil {
		t.Fatalf("open translog: %v", err)
	}

	// Write 5 entries.
	for i := 0; i < 5; i++ {
		entry := Entry{
			Op:    OpIndex,
			DocID: "doc" + string(rune('0'+i)),
		}
		if err := tlog.Append(entry); err != nil {
			t.Fatalf("append entry %d: %v", i, err)
		}
	}

	if err := tlog.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	// Checkpoint should truncate the log.
	if err := tlog.Checkpoint(); err != nil {
		t.Fatalf("checkpoint: %v", err)
	}

	// ReadAll should return 0 entries.
	entries, err := tlog.ReadAll()
	if err != nil {
		t.Fatalf("read all: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("expected 0 entries after checkpoint, got %d", len(entries))
	}

	if err := tlog.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

func TestTranslogRecovery(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "translog-*.log")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	tmpFile.Close()
	path := tmpFile.Name()
	defer os.Remove(path)

	tlog, err := Open(path)
	if err != nil {
		t.Fatalf("open translog: %v", err)
	}

	// Write 2 entries.
	entry1 := Entry{
		Op:     OpIndex,
		DocID:  "doc1",
		Source: []byte(`{"name":"Bob"}`),
	}
	entry2 := Entry{
		Op:    OpDelete,
		DocID: "doc2",
	}

	if err := tlog.Append(entry1); err != nil {
		t.Fatalf("append entry1: %v", err)
	}
	if err := tlog.Append(entry2); err != nil {
		t.Fatalf("append entry2: %v", err)
	}

	// Sync but do not close (simulating a crash).
	if err := tlog.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	// Reopen a new handle and read all entries.
	tlog2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen translog: %v", err)
	}
	defer tlog2.Close()

	entries, err := tlog2.ReadAll()
	if err != nil {
		t.Fatalf("read all: %v", err)
	}

	if len(entries) != 2 {
		t.Errorf("expected 2 entries after recovery, got %d", len(entries))
	}

	// Verify the entries match what was written.
	if entries[0].Op != OpIndex || entries[0].DocID != "doc1" {
		t.Error("entry1 mismatch after recovery")
	}
	if entries[1].Op != OpDelete || entries[1].DocID != "doc2" {
		t.Error("entry2 mismatch after recovery")
	}

	_ = tlog.Close()
}
