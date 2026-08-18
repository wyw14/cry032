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

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (cr *ctxReader) Read(p []byte) (int, error) {
	if err := cr.ctx.Err(); err != nil {
		return 0, err
	}
	return cr.r.Read(p)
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
	written, copyErr := io.Copy(io.MultiWriter(temporary, hash), io.LimitReader(&ctxReader{ctx: ctx, r: reader}, s.maxBytes+1))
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
	if err := os.Rename(temporaryName, target); err != nil {
		return Metadata{}, err
	}
	return Metadata{Key: key, Name: name, ContentType: contentType, Size: written, SHA256: hex.EncodeToString(hash.Sum(nil))}, nil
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
