package morefields

import (
	"bytes"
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

func (d *memoryDriver) Process(fs []*files.FileMetadata, tmpDirectory string) (string, error) {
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
	d.put(d.temp, tmpDirectory, uid, &memoryFile{name: fs[0].FilenameUnsafe, mime: fs[0].MIMEType, data: data})
	return uid, nil
}

func (d *memoryDriver) ProcessForOwner(fs []*files.FileMetadata, tmpDirectory, owner string) (string, error) {
	return d.Process(fs, ownerDir(tmpDirectory, owner))
}

func (d *memoryDriver) move(fileUID, from, to string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.storage[to][fileUID]; ok {
		return nil // a resubmission
	}
	f, ok := d.temp[from][fileUID]
	if !ok {
		return fmt.Errorf("no file %s", fileUID)
	}
	delete(d.temp[from], fileUID)
	d.put(d.storage, to, fileUID, f)
	return nil
}

func (d *memoryDriver) MoveProcessed(fileUID, filePath string) error {
	return d.move(fileUID, filePath, filePath)
}

func (d *memoryDriver) MoveProcessedForOwner(fileUID, filePath, owner string) error {
	return d.move(fileUID, ownerDir(filePath, owner), filePath)
}

func (d *memoryDriver) Revert(fileUID, tmpDirectory string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.temp[tmpDirectory], fileUID)
	return nil
}

func (d *memoryDriver) RevertForOwner(fileUID, tmpDirectory, owner string) error {
	return d.Revert(fileUID, ownerDir(tmpDirectory, owner))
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

func (d *memoryDriver) Delete(fileUID, storageDirectory string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.storage[storageDirectory], fileUID)
	return nil
}

func (d *memoryDriver) FindFileByUUID(fileUID string, searchDir ...string) (string, string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, bucket := range []map[string]map[string]*memoryFile{d.temp, d.storage} {
		for dir, fs := range bucket {
			if f, ok := fs[fileUID]; ok {
				return filepath.Join(dir, f.name), f.name, nil
			}
		}
	}
	return "", "", fmt.Errorf("no file %s", fileUID)
}

func (d *memoryDriver) list(bucket map[string]map[string]*memoryFile, dir string) map[string]*files.FileReadData {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[string]*files.FileReadData{}
	for uid, f := range bucket[dir] {
		out[uid] = &files.FileReadData{Name: f.name, Size: int64(len(f.data)), MIME: f.mime, Extension: filepath.Ext(f.name)}
	}
	return out
}

func (d *memoryDriver) ListStorageFiles(storageDirectory string) (map[string]*files.FileReadData, error) {
	return d.list(d.storage, storageDirectory), nil
}

func (d *memoryDriver) ListTempFiles(tmpDirectory string) (map[string]*files.FileReadData, error) {
	return d.list(d.temp, tmpDirectory), nil
}

func (d *memoryDriver) ListTempFilesForOwner(tmpDirectory, owner string) (map[string]*files.FileReadData, error) {
	return d.list(d.temp, ownerDir(tmpDirectory, owner)), nil
}

func (d *memoryDriver) CountStorageFiles(storagePath string) (int, error) {
	return len(d.list(d.storage, storagePath)), nil
}

func (d *memoryDriver) CountTmpFiles(tmpDirectory string) (int, error) {
	return len(d.list(d.temp, tmpDirectory)), nil
}
