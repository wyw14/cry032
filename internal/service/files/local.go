package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var ErrRejectedFile = errors.New("file rejected")

type Metadata struct {
	Key, Name, ContentType, SHA256 string
	Size                           int64
}

type LocalStore struct {
	root     string
	maxBytes int64
}

func NewLocalStore(root string, maxBytes int64) (*LocalStore, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if maxBytes <= 0 {
		maxBytes = 5 << 20
	}
	if err := os.MkdirAll(absolute, 0o750); err != nil {
		return nil, err
	}
	return &LocalStore{root: absolute, maxBytes: maxBytes}, nil
}

func (s *LocalStore) Save(ctx context.Context, key, name, contentType string, reader io.Reader) (Metadata, error) {
	if err := ctx.Err(); err != nil {
		return Metadata{}, err
	}
	if strings.Contains(key, "..") || strings.ContainsAny(key, `/\\`) || filepath.Base(name) != name {
		return Metadata{}, ErrRejectedFile
	}
	allowed := map[string]bool{"text/csv": true, "application/json": true, "application/pdf": true}
	if !allowed[contentType] {
		return Metadata{}, ErrRejectedFile
	}
	target := filepath.Join(s.root, key)
	if filepath.Dir(target) != s.root {
		return Metadata{}, ErrRejectedFile
	}
	temporary, err := os.CreateTemp(s.root, ".upload-*")
	if err != nil {
		return Metadata{}, err
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	hash := sha256.New()
	written, copyErr := copyWithContext(ctx, io.MultiWriter(temporary, hash), reader, s.maxBytes+1)
	closeErr := temporary.Close()
	if copyErr != nil {
		return Metadata{}, copyErr
	}
	if closeErr != nil {
		return Metadata{}, closeErr
	}
	if written > s.maxBytes {
		return Metadata{}, fmt.Errorf("%w: exceeds %d bytes", ErrRejectedFile, s.maxBytes)
	}
	if err := ctx.Err(); err != nil {
		return Metadata{}, err
	}
	if err := os.Rename(temporaryName, target); err != nil {
		return Metadata{}, err
	}
	return Metadata{Key: key, Name: name, ContentType: contentType, Size: written, SHA256: hex.EncodeToString(hash.Sum(nil))}, nil
}

func copyWithContext(ctx context.Context, destination io.Writer, source io.Reader, limit int64) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	buffer := make([]byte, 32*1024)
	remaining := limit
	var written int64
	for remaining > 0 {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		chunk := int64(len(buffer))
		if remaining < chunk {
			chunk = remaining
		}
		read, readErr := source.Read(buffer[:chunk])
		if read > 0 {
			if err := ctx.Err(); err != nil {
				return written, err
			}
			count, writeErr := destination.Write(buffer[:read])
			written += int64(count)
			remaining -= int64(count)
			if writeErr != nil {
				return written, writeErr
			}
			if count != read {
				return written, io.ErrShortWrite
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return written, nil
			}
			return written, readErr
		}
		if read == 0 {
			return written, io.ErrNoProgress
		}
	}
	return written, nil
}

func (s *LocalStore) Open(ctx context.Context, key string) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.Contains(key, "..") || strings.ContainsAny(key, `/\\`) {
		return nil, ErrRejectedFile
	}
	return os.Open(filepath.Join(s.root, key))
}
