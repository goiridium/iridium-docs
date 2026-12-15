package morefields

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/goiridium/iridium/core/files"
)

// memoryDriver is a files.FilePondDriver that keeps uploads in memory. The
// docs' live examples run in the reader's browser, where there is no disk for
// Iridium's local driver to write to. It isn't shown in the docs.
type memoryDriver struct {
	mu      sync.Mutex
	temp    map[string]map[string]*memoryFile // dir (+ owner) -> uid -> file
	storage map[string]map[string]*memoryFile
}

type memoryFile struct {
	name string
	mime string
	data []byte
}

func newMemoryDriver() *memoryDriver {
	return &memoryDriver{
		temp:    map[string]map[string]*memoryFile{},
		storage: map[string]map[string]*memoryFile{},
	}
}

var _ files.FilePondDriver = (*memoryDriver)(nil)

func ownerDir(dir, owner string) string { return dir + "\x00" + owner }

func (d *memoryDriver) put(bucket map[string]map[string]*memoryFile, dir, uid string, f *memoryFile) {
	if bucket[dir] == nil {
		bucket[dir] = map[string]*memoryFile{}
	}
	bucket[dir][uid] = f
}

// Process keeps one upload in owner's namespace under tmpDirectory.
func (d *memoryDriver) Process(_ context.Context, fs []*files.FileMetadata, tmpDirectory, owner string) (string, error) {
	if len(fs) != 1 {
		return "", fmt.Errorf("expected exactly one file, got %d", len(fs))
	}
	src, err := fs[0].FileHeader.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()
	data, err := io.ReadAll(src)
	if err != nil {
		return "", err
	}
	uid := rand.Text()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.put(d.temp, ownerDir(tmpDirectory, owner), uid, &memoryFile{name: fs[0].FilenameUnsafe, mime: fs[0].MIMEType, data: data})
	return uid, nil
}

// MoveProcessed moves an upload from owner's namespace into storage. A file
// already stored (a resubmission) is files.ErrAlreadyStored.
func (d *memoryDriver) MoveProcessed(_ context.Context, fileUID, storageDirectory, owner string) error {
	from := ownerDir(storageDirectory, owner)
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.storage[storageDirectory][fileUID]; ok {
		return files.ErrAlreadyStored
	}
	f, ok := d.temp[from][fileUID]
	if !ok {
		return fmt.Errorf("no file %s", fileUID)
	}
	delete(d.temp[from], fileUID)
	d.put(d.storage, storageDirectory, fileUID, f)
	return nil
}

func (d *memoryDriver) Revert(_ context.Context, fileUID, tmpDirectory, owner string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.temp[ownerDir(tmpDirectory, owner)], fileUID)
	return nil
}

func (d *memoryDriver) Load(w http.ResponseWriter, r *http.Request, fileUID, targetedPath string) error {
	d.mu.Lock()
	f, ok := d.storage[targetedPath][fileUID]
	d.mu.Unlock()
	if !ok {
		return fmt.Errorf("no file %s", fileUID)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", f.name))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, f.name, time.Time{}, bytes.NewReader(f.data))
	return nil
}

func (d *memoryDriver) Delete(_ context.Context, fileUID, storageDirectory string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.storage[storageDirectory], fileUID)
	return nil
}

func readData(f *memoryFile) *files.FileReadData {
	return &files.FileReadData{Name: f.name, Size: int64(len(f.data)), MIME: f.mime, Extension: filepath.Ext(f.name)}
}

// StatStorageFile is the stored file fileUID, or nil when there is none.
func (d *memoryDriver) StatStorageFile(_ context.Context, fileUID, storageDirectory string) (*files.FileReadData, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	f, ok := d.storage[storageDirectory][fileUID]
	if !ok {
		return nil, nil
	}
	return readData(f), nil
}

func (d *memoryDriver) list(bucket map[string]map[string]*memoryFile, dir string) map[string]*files.FileReadData {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[string]*files.FileReadData{}
	for uid, f := range bucket[dir] {
		out[uid] = readData(f)
	}
	return out
}

func (d *memoryDriver) ListStorageFiles(_ context.Context, storageDirectory string) (map[string]*files.FileReadData, error) {
	return d.list(d.storage, storageDirectory), nil
}

func (d *memoryDriver) ListTempFiles(_ context.Context, tmpDirectory, owner string) (map[string]*files.FileReadData, error) {
	return d.list(d.temp, ownerDir(tmpDirectory, owner)), nil
}
