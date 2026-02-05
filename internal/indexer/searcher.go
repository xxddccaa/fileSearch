package indexer

import (
	"strings"
)

// SearchOptions contains search options
type SearchOptions struct {
	Query       string
	MaxResults  int
	MatchMode   string // "prefix", "fuzzy", "exact"
}

// SearchResult represents a search result
type SearchResult struct {
	Entry *FileEntry `json:"entry"`
	Score float64    `json:"score"` // relevance score
}

// Search performs a search on the index
func (idx *FileIndex) Search(opts SearchOptions) []*SearchResult {
	idx.mutex.RLock()
	defer idx.mutex.RUnlock()

	if opts.Query == "" {
		return []*SearchResult{}
	}

	query := strings.ToLower(strings.TrimSpace(opts.Query))
	var results []*SearchResult

	switch opts.MatchMode {
	case "exact":
		results = idx.searchExact(query, opts.MaxResults)
	case "prefix":
		results = idx.searchPrefix(query, opts.MaxResults)
	default:
		results = idx.searchFuzzy(query, opts.MaxResults)
	}

	return results
}

// searchExact performs exact match search
func (idx *FileIndex) searchExact(query string, maxResults int) []*SearchResult {
	var results []*SearchResult
	paths, exists := idx.nameIndex[query]
	if !exists {
		return results
	}

	for _, path := range paths {
		if entry, ok := idx.files[path]; ok {
			results = append(results, &SearchResult{
				Entry: entry,
				Score: 1.0,
			})
			if len(results) >= maxResults {
				break
			}
		}
	}
	return results
}

// searchPrefix performs prefix match search using trie
func (idx *FileIndex) searchPrefix(query string, maxResults int) []*SearchResult {
	var results []*SearchResult
	paths := idx.trie.SearchPrefix(query)

	for _, path := range paths {
		if entry, ok := idx.files[path]; ok {
			// Calculate score based on prefix length
			score := float64(len(query)) / float64(len(entry.Name))
			results = append(results, &SearchResult{
				Entry: entry,
				Score: score,
			})
			if len(results) >= maxResults {
				break
			}
		}
	}
	return results
}

// searchFuzzy performs fuzzy match search
func (idx *FileIndex) searchFuzzy(query string, maxResults int) []*SearchResult {
	var results []*SearchResult
	queryLower := strings.ToLower(query)

	// First try prefix match for better performance
	prefixPaths := idx.trie.SearchPrefix(query)
	prefixMap := make(map[string]bool)
	for _, path := range prefixPaths {
		prefixMap[path] = true
	}

	// Then search all files for fuzzy matches
	for path, entry := range idx.files {
		// Skip if already in prefix results
		if prefixMap[path] {
			continue
		}

		nameLower := strings.ToLower(entry.Name)
		if strings.Contains(nameLower, queryLower) {
			// Calculate fuzzy score
			score := calculateFuzzyScore(queryLower, nameLower)
			results = append(results, &SearchResult{
				Entry: entry,
				Score: score,
			})
		}
	}

	// Combine prefix and fuzzy results, sort by score
	allResults := make([]*SearchResult, 0, len(prefixPaths)+len(results))
	
	// Add prefix results with high score
	for _, path := range prefixPaths {
		if entry, ok := idx.files[path]; ok {
			score := float64(len(query)) / float64(len(entry.Name))
			allResults = append(allResults, &SearchResult{
				Entry: entry,
				Score: score + 0.5, // Boost prefix matches
			})
		}
	}
	
	// Add fuzzy results
	allResults = append(allResults, results...)

	// Sort by score (simple insertion sort for small results)
	for i := 1; i < len(allResults); i++ {
		j := i
		for j > 0 && allResults[j-1].Score < allResults[j].Score {
			allResults[j-1], allResults[j] = allResults[j], allResults[j-1]
			j--
		}
	}

	// Limit results
	if len(allResults) > maxResults {
		allResults = allResults[:maxResults]
	}

	return allResults
}

// calculateFuzzyScore calculates a relevance score for fuzzy matching
func calculateFuzzyScore(query, text string) float64 {
	if query == text {
		return 1.0
	}
	if strings.HasPrefix(text, query) {
		return 0.8
	}
	if strings.Contains(text, query) {
		// Score based on position (earlier is better)
		pos := strings.Index(text, query)
		return 0.5 * (1.0 - float64(pos)/float64(len(text)))
	}
	return 0.1
}

// GetFileByPath returns a file entry by path
func (idx *FileIndex) GetFileByPath(path string) *FileEntry {
	idx.mutex.RLock()
	defer idx.mutex.RUnlock()
	return idx.files[path]
}
