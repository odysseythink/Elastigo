package translog

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

// OpType represents the operation type in a translog entry.
type OpType byte

const (
	OpIndex  OpType = 1
	OpDelete OpType = 2
	OpUpdate OpType = 3
)

// Entry represents a single operation in the translog.
type Entry struct {
	SeqNo  int64  `json:"seq_no"`
	Op     OpType `json:"op"`
	DocID  string `json:"doc_id"`
	Source []byte `json:"source"`
}

// Translog implements a write-ahead log for crash-safe shard mutations.
type Translog struct {
	mu     sync.Mutex
	file   *os.File
	writer *bufio.Writer
	path   string
	seqNo  int64
}

// Open opens or creates a translog at the given path, recovering the last seqNo.
func Open(path string) (*Translog, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("open translog file: %w", err)
	}

	tlog := &Translog{
		file:   file,
		writer: bufio.NewWriter(file),
		path:   path,
		seqNo:  0,
	}

	// Recover the last seqNo by reading all entries.
	if err := tlog.recover(); err != nil {
		_ = file.Close()
		return nil, err
	}

	return tlog, nil
}

// recover reads all entries from the file to determine the last seqNo.
func (t *Translog) recover() error {
	// Seek to beginning to read all entries.
	if _, err := t.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("seek to start: %w", err)
	}

	var maxSeqNo int64 = 0
	reader := bufio.NewReader(t.file)

	for {
		var lenBuf [4]byte
		n, err := reader.Read(lenBuf[:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("read length: %w", err)
		}
		if n != 4 {
			break
		}

		dataLen := binary.BigEndian.Uint32(lenBuf[:])
		data := make([]byte, dataLen)
		n, err = reader.Read(data)
		if err != nil {
			return fmt.Errorf("read data: %w", err)
		}
		if n != int(dataLen) {
			return fmt.Errorf("incomplete entry read: expected %d bytes, got %d", dataLen, n)
		}

		var entry Entry
		if err := json.Unmarshal(data, &entry); err != nil {
			return fmt.Errorf("unmarshal entry: %w", err)
		}

		if entry.SeqNo > maxSeqNo {
			maxSeqNo = entry.SeqNo
		}
	}

	t.seqNo = maxSeqNo

	// Seek back to end.
	if _, err := t.file.Seek(0, io.SeekEnd); err != nil {
		return fmt.Errorf("seek to end: %w", err)
	}

	return nil
}

// Append appends an entry to the translog with an incremented seqNo.
func (t *Translog) Append(entry Entry) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.seqNo++
	entry.SeqNo = t.seqNo

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal entry: %w", err)
	}

	// Write 4-byte big-endian length prefix followed by data.
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, uint32(len(data)))

	if _, err := t.writer.Write(lenBuf); err != nil {
		return fmt.Errorf("write length: %w", err)
	}

	if _, err := t.writer.Write(data); err != nil {
		return fmt.Errorf("write data: %w", err)
	}

	return nil
}

// Sync flushes the writer and syncs the file to disk.
func (t *Translog) Sync() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if err := t.writer.Flush(); err != nil {
		return fmt.Errorf("flush writer: %w", err)
	}

	if err := t.file.Sync(); err != nil {
		return fmt.Errorf("sync file: %w", err)
	}

	return nil
}

// ReadAll reads all entries from the translog.
func (t *Translog) ReadAll() ([]Entry, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Flush before reading.
	if err := t.writer.Flush(); err != nil {
		return nil, fmt.Errorf("flush writer: %w", err)
	}

	// Seek to beginning.
	if _, err := t.file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seek to start: %w", err)
	}

	var entries []Entry
	reader := bufio.NewReader(t.file)

	for {
		var lenBuf [4]byte
		n, err := reader.Read(lenBuf[:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("read length: %w", err)
		}
		if n != 4 {
			break
		}

		dataLen := binary.BigEndian.Uint32(lenBuf[:])
		data := make([]byte, dataLen)
		n, err = reader.Read(data)
		if err != nil {
			return nil, fmt.Errorf("read data: %w", err)
		}
		if n != int(dataLen) {
			return nil, fmt.Errorf("incomplete entry read: expected %d bytes, got %d", dataLen, n)
		}

		var entry Entry
		if err := json.Unmarshal(data, &entry); err != nil {
			return nil, fmt.Errorf("unmarshal entry: %w", err)
		}

		entries = append(entries, entry)
	}

	// Seek back to end.
	if _, err := t.file.Seek(0, io.SeekEnd); err != nil {
		return nil, fmt.Errorf("seek to end: %w", err)
	}

	return entries, nil
}

// LastSeqNo returns the last sequence number.
func (t *Translog) LastSeqNo() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.seqNo
}

// Checkpoint truncates the translog and resets the seqNo to 0.
func (t *Translog) Checkpoint() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Flush before closing.
	if err := t.writer.Flush(); err != nil {
		return fmt.Errorf("flush writer: %w", err)
	}

	// Close the current file.
	if err := t.file.Close(); err != nil {
		return fmt.Errorf("close file: %w", err)
	}

	// Truncate the file using os.Create.
	file, err := os.Create(t.path)
	if err != nil {
		return fmt.Errorf("create file for truncate: %w", err)
	}

	t.file = file
	t.writer = bufio.NewWriter(file)
	t.seqNo = 0

	return nil
}

// Close closes the translog file.
func (t *Translog) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if err := t.writer.Flush(); err != nil {
		return fmt.Errorf("flush writer: %w", err)
	}

	if err := t.file.Close(); err != nil {
		return fmt.Errorf("close file: %w", err)
	}

	return nil
}
