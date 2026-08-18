package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type cancellingReader011 struct {
	reader *bytes.Reader
	cancel context.CancelFunc
	done   bool
}

func (r *cancellingReader011) Read(buffer []byte) (int, error) {
	if !r.done {
		r.done = true
		n, err := r.reader.Read(buffer[:min(len(buffer), 4)])
		r.cancel()
		return n, err
	}
	return r.reader.Read(buffer)
}

func TestCancelledSaveLeavesNoPublishedOrTemporaryFile011(t *testing.T) {
	root := t.TempDir()
	store, err := NewLocalStore(root, 1024)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	reader := &cancellingReader011{reader: bytes.NewReader([]byte("cancelled-upload-body")), cancel: cancel}
	_, err = store.Save(ctx, "proof-011.json", "proof.json", "application/json", reader)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(root, "proof-011.json")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("cancelled upload was published: %v", statErr)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("temporary upload leaked after cancellation: %v", names)
	}
	_, _ = io.Discard.Write(nil)
}
