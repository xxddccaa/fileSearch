package main

import (
	"context"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"sync"

	"fileSearch/internal/indexer"
	"fileSearch/internal/watcher"
)

// App struct
type App struct {
	ctx          context.Context
	index        *indexer.FileIndex
	watcher      *watcher.Watcher
	indexing     bool
	indexMutex   sync.RWMutex
	indexDir     string
	excludeDirs  []string
	onProgress   func(current, total int)
}

// NewApp creates a new App application struct
func NewApp() *App {
	// Default to home directory
	homeDir := ""
	if u, err := user.Current(); err == nil {
		homeDir = u.HomeDir
	}

	return &App{
		index:       indexer.NewFileIndex(),
		indexDir:    homeDir,
		excludeDirs: []string{"node_modules", ".git", "Library", "Applications"},
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Auto-start indexing on startup
	go a.StartIndexing(a.indexDir)
}

// SetIndexDirectory sets the directory to index
func (a *App) SetIndexDirectory(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return err
	}
	
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	
	a.indexDir = absDir
	return nil
}

// GetIndexDirectory returns the current index directory
func (a *App) GetIndexDirectory() string {
	return a.indexDir
}

// StartIndexing starts building the file index
func (a *App) StartIndexing(rootDir string) error {
	a.indexMutex.Lock()
	if a.indexing {
		a.indexMutex.Unlock()
		return nil // Already indexing
	}
	a.indexing = true
	a.indexMutex.Unlock()

	// Create new index
	a.index = indexer.NewFileIndex()

	// Build index
	opts := indexer.BuildIndexOptions{
		RootDir:     rootDir,
		ExcludeDirs: a.excludeDirs,
		ProgressFunc: func(current, total int) {
			if a.onProgress != nil {
				a.onProgress(current, total)
			}
		},
	}

	err := indexer.BuildIndex(a.index, opts)
	if err != nil {
		a.indexMutex.Lock()
		a.indexing = false
		a.indexMutex.Unlock()
		return err
	}

	// Start file watcher
	if a.watcher != nil {
		_ = a.watcher.Close()
	}
	
	w, err := watcher.NewWatcher(a.index, rootDir, a.excludeDirs)
	if err == nil {
		a.watcher = w
		_ = w.Start()
	}

	a.indexMutex.Lock()
	a.indexing = false
	a.indexMutex.Unlock()

	return nil
}

// IsIndexing returns whether indexing is in progress
func (a *App) IsIndexing() bool {
	a.indexMutex.RLock()
	defer a.indexMutex.RUnlock()
	return a.indexing
}

// GetIndexStatus returns the index status
func (a *App) GetIndexStatus() map[string]interface{} {
	a.indexMutex.RLock()
	defer a.indexMutex.RUnlock()
	
	return map[string]interface{}{
		"indexing": a.indexing,
		"indexed":  a.index.IsIndexed(),
		"count":    a.index.GetFileCount(),
	}
}

// Search performs a file search
func (a *App) Search(query string, maxResults int, matchMode string) []*indexer.SearchResult {
	if maxResults <= 0 {
		maxResults = 100
	}
	if matchMode == "" {
		matchMode = "fuzzy"
	}

	opts := indexer.SearchOptions{
		Query:      query,
		MaxResults: maxResults,
		MatchMode:  matchMode,
	}

	return a.index.Search(opts)
}

// SetProgressCallback sets a callback for indexing progress
func (a *App) SetProgressCallback(callback func(current, total int)) {
	a.onProgress = callback
}

// OpenFile opens a file in the default application (macOS)
// If path is a directory, opens it in Finder
func (a *App) OpenFile(path string) error {
	// Use macOS open command
	cmd := exec.Command("open", path)
	return cmd.Run()
}

// OpenInFinder opens the parent directory in Finder
func (a *App) OpenInFinder(path string) error {
	dir := filepath.Dir(path)
	cmd := exec.Command("open", dir)
	return cmd.Run()
}

// RevealInFinder reveals the file in Finder and selects it
func (a *App) RevealInFinder(path string) error {
	cmd := exec.Command("open", "-R", path)
	return cmd.Run()
}

// GetFileInfo returns file information
func (a *App) GetFileInfo(path string) *indexer.FileEntry {
	return a.index.GetFileByPath(path)
}
