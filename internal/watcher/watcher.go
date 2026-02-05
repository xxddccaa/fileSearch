package watcher

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"fileSearch/internal/indexer"
)

// Watcher monitors file system changes and updates the index
type Watcher struct {
	watcher *fsnotify.Watcher
	index   *indexer.FileIndex
	rootDir string
	exclude map[string]bool
}

// NewWatcher creates a new file system watcher
func NewWatcher(index *indexer.FileIndex, rootDir string, excludeDirs []string) (*Watcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	excludeMap := make(map[string]bool)
	for _, dir := range excludeDirs {
		excludeMap[strings.ToLower(dir)] = true
	}

	w := &Watcher{
		watcher: watcher,
		index:   index,
		rootDir: rootDir,
		exclude: excludeMap,
	}

	return w, nil
}

// Start starts watching the file system
func (w *Watcher) Start() error {
	// Add root directory to watcher
	if err := w.watcher.Add(w.rootDir); err != nil {
		return err
	}

	go w.watch()
	return nil
}

// watch processes file system events
func (w *Watcher) watch() {
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleEvent(event)
		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			// Log error but continue watching
			_ = err
		}
	}
}

// handleEvent handles a file system event
func (w *Watcher) handleEvent(event fsnotify.Event) {
	baseName := filepath.Base(event.Name)
	
	// Skip excluded directories
	if w.exclude[strings.ToLower(baseName)] {
		return
	}

	// Skip hidden files
	if strings.HasPrefix(baseName, ".") {
		return
	}

	switch {
	case event.Op&fsnotify.Create == fsnotify.Create:
		w.handleCreate(event.Name)
	case event.Op&fsnotify.Remove == fsnotify.Remove:
		w.handleRemove(event.Name)
	case event.Op&fsnotify.Rename == fsnotify.Rename:
		w.handleRemove(event.Name) // Treat rename as remove
	case event.Op&fsnotify.Write == fsnotify.Write:
		w.handleWrite(event.Name)
	}
}

// handleCreate handles file/directory creation
func (w *Watcher) handleCreate(path string) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return
	}

	stat, err := os.Stat(absPath)
	if err != nil {
		return
	}

	// Add to index
	w.index.AddFile(absPath, stat.Name(), stat.Size(), stat.ModTime(), stat.IsDir())

	// If it's a directory, add it to watcher
	if stat.IsDir() {
		_ = w.watcher.Add(absPath)
	}
}

// handleRemove handles file/directory removal
func (w *Watcher) handleRemove(path string) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return
	}
	w.index.RemoveFile(absPath)
}

// handleWrite handles file write events
func (w *Watcher) handleWrite(path string) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return
	}

	stat, err := os.Stat(absPath)
	if err != nil {
		return
	}

	// Update index entry
	w.index.RemoveFile(absPath)
	w.index.AddFile(absPath, stat.Name(), stat.Size(), stat.ModTime(), stat.IsDir())
}

// Close stops watching
func (w *Watcher) Close() error {
	return w.watcher.Close()
}
