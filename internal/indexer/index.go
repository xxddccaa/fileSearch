package indexer

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// FileEntry represents a file or directory entry
type FileEntry struct {
	Path    string    `json:"path"`
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	IsDir   bool      `json:"isDir"`
	Ext     string    `json:"ext"`
}

// FileIndex is the main index structure
type FileIndex struct {
	files     map[string]*FileEntry // path -> file entry
	nameIndex map[string][]string   // filename -> paths
	trie      *Trie                 // prefix tree for fast prefix matching
	mutex     sync.RWMutex          // concurrent access protection
	indexed   bool                  // whether indexing is complete
}

// NewFileIndex creates a new file index
func NewFileIndex() *FileIndex {
	return &FileIndex{
		files:     make(map[string]*FileEntry),
		nameIndex: make(map[string][]string),
		trie:      NewTrie(),
	}
}

// AddFile adds a file to the index
func (idx *FileIndex) AddFile(path string, name string, size int64, modTime time.Time, isDir bool) {
	idx.mutex.Lock()
	defer idx.mutex.Unlock()

	ext := strings.ToLower(filepath.Ext(name))
	entry := &FileEntry{
		Path:    path,
		Name:    name,
		Size:    size,
		ModTime: modTime,
		IsDir:   isDir,
		Ext:     ext,
	}

	idx.files[path] = entry

	// Add to name index (case-insensitive)
	lowerName := strings.ToLower(name)
	idx.nameIndex[lowerName] = append(idx.nameIndex[lowerName], path)

	// Add to trie for prefix matching
	idx.trie.Insert(lowerName, path)
}

// RemoveFile removes a file from the index
func (idx *FileIndex) RemoveFile(path string) {
	idx.mutex.Lock()
	defer idx.mutex.Unlock()

	entry, exists := idx.files[path]
	if !exists {
		return
	}

	delete(idx.files, path)

	// Remove from name index
	lowerName := strings.ToLower(entry.Name)
	paths := idx.nameIndex[lowerName]
	for i, p := range paths {
		if p == path {
			idx.nameIndex[lowerName] = append(paths[:i], paths[i+1:]...)
			if len(idx.nameIndex[lowerName]) == 0 {
				delete(idx.nameIndex, lowerName)
			}
			break
		}
	}

	// Remove from trie
	idx.trie.Remove(lowerName, path)
}

// GetFileCount returns the total number of indexed files
func (idx *FileIndex) GetFileCount() int {
	idx.mutex.RLock()
	defer idx.mutex.RUnlock()
	return len(idx.files)
}

// SetIndexed marks the index as complete
func (idx *FileIndex) SetIndexed(complete bool) {
	idx.mutex.Lock()
	defer idx.mutex.Unlock()
	idx.indexed = complete
}

// IsIndexed returns whether indexing is complete
func (idx *FileIndex) IsIndexed() bool {
	idx.mutex.RLock()
	defer idx.mutex.RUnlock()
	return idx.indexed
}
