package artifactstore

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

type Store struct {
	root string
}

func Open(root string) (*Store, error) {
	root = filepath.Clean(strings.TrimSpace(root))
	if root == "." || !filepath.IsAbs(root) {
		return nil, errors.New("Artifact storage directory must be an absolute path")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("Artifact storage directory is unsafe")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("Artifact storage directory is accessible to another account")
	}
	return &Store{root: root}, nil
}

func (store *Store) Write(
	ctx context.Context,
	uploadID string,
	maxBytes uint64,
	source io.Reader,
) (handlers.ArtifactObjectReceipt, error) {
	if store == nil || ctx == nil || source == nil || !safeComponent(uploadID) || maxBytes == 0 || maxBytes >= math.MaxInt64 {
		return handlers.ArtifactObjectReceipt{}, domain.ErrInvalid
	}
	var suffix [12]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return handlers.ArtifactObjectReceipt{}, errors.New("secure temporary artifact identity generation failed")
	}
	temporaryName := uploadID + ".tmp-" + base64.RawURLEncoding.EncodeToString(suffix[:])
	temporaryPath := filepath.Join(store.root, temporaryName)
	finalName := uploadID + ".tar"
	finalPath := filepath.Join(store.root, finalName)
	file, err := os.OpenFile(temporaryPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return handlers.ArtifactObjectReceipt{}, err
	}
	committed := false
	defer func() {
		_ = file.Close()
		if !committed {
			_ = os.Remove(temporaryPath)
		}
	}()
	digest := sha256.New()
	limited := &io.LimitedReader{R: source, N: int64(maxBytes) + 1}
	written, err := io.Copy(io.MultiWriter(file, digest), &contextReader{ctx: ctx, source: limited})
	if err != nil {
		return handlers.ArtifactObjectReceipt{}, err
	}
	if written <= 0 || uint64(written) > maxBytes {
		return handlers.ArtifactObjectReceipt{}, errors.New("Artifact upload size is invalid")
	}
	if err := file.Sync(); err != nil {
		return handlers.ArtifactObjectReceipt{}, err
	}
	if err := file.Close(); err != nil {
		return handlers.ArtifactObjectReceipt{}, err
	}
	if _, err := os.Lstat(finalPath); !errors.Is(err, os.ErrNotExist) {
		return handlers.ArtifactObjectReceipt{}, errors.New("Artifact upload target already exists")
	}
	if err := os.Rename(temporaryPath, finalPath); err != nil {
		return handlers.ArtifactObjectReceipt{}, err
	}
	committed = true
	return handlers.ArtifactObjectReceipt{
		RelativePath: finalName, ContentDigest: "sha256:" + hex.EncodeToString(digest.Sum(nil)), SizeBytes: uint64(written),
	}, nil
}

func (store *Store) Remove(_ context.Context, relativePath string) error {
	if store == nil || filepath.Base(relativePath) != relativePath || strings.Contains(relativePath, "..") {
		return domain.ErrInvalid
	}
	path := filepath.Join(store.root, relativePath)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("Artifact object is unsafe")
	}
	return os.Remove(path)
}

func safeComponent(value string) bool {
	if len(value) < 8 || len(value) > domain.MaxIdentifierBytes {
		return false
	}
	for _, character := range value {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' ||
			character == '-' || character == '_' {
			continue
		}
		return false
	}
	return true
}

type contextReader struct {
	ctx    context.Context
	source io.Reader
}

func (reader *contextReader) Read(buffer []byte) (int, error) {
	select {
	case <-reader.ctx.Done():
		return 0, fmt.Errorf("Artifact upload cancelled: %w", reader.ctx.Err())
	default:
		return reader.source.Read(buffer)
	}
}
