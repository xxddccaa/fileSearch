package indexer

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/charlievieth/fastwalk"
)

// BuildIndexOptions contains options for building the index
type BuildIndexOptions struct {
	RootDir      string
	ExcludeDirs  []string
	ProgressFunc func(current, total int)
}

// BuildIndex builds the file index by scanning the directory
func BuildIndex(index *FileIndex, opts BuildIndexOptions) error {
	var count int64
	excludeMap := make(map[string]bool)
	for _, dir := range opts.ExcludeDirs {
		excludeMap[strings.ToLower(dir)] = true
	}

	// Check if directory exists
	if _, err := os.Stat(opts.RootDir); os.IsNotExist(err) {
		return err
	}

	// Walk directory using fastwalk for better performance
	config := &fastwalk.Config{
		Follow: false,
	}
	
	err := fastwalk.Walk(config, opts.RootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip errors, continue scanning
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		// Skip excluded directories
		baseName := filepath.Base(path)
		if excludeMap[strings.ToLower(baseName)] {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		// Skip hidden files/directories (starting with .)
		if strings.HasPrefix(baseName, ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		// Add file to index
		index.AddFile(path, info.Name(), info.Size(), info.ModTime(), d.IsDir())

		// Update progress
		current := int(atomic.AddInt64(&count, 1))
		if opts.ProgressFunc != nil && current%1000 == 0 {
			opts.ProgressFunc(current, 0) // total unknown during walk
		}

		return nil
	})

	index.SetIndexed(true)
	return err
}
