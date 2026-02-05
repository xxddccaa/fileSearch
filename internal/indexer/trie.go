package indexer

import (
	"strings"
	"sync"
)

// TrieNode represents a node in the trie
type TrieNode struct {
	children map[rune]*TrieNode
	paths    []string // paths that match this prefix
	mutex    sync.RWMutex
}

// Trie is a prefix tree for fast prefix matching
type Trie struct {
	root *TrieNode
}

// NewTrie creates a new trie
func NewTrie() *Trie {
	return &Trie{
		root: &TrieNode{
			children: make(map[rune]*TrieNode),
			paths:    []string{},
		},
	}
}

// Insert adds a key-value pair to the trie
func (t *Trie) Insert(key string, path string) {
	node := t.root
	for _, char := range strings.ToLower(key) {
		if node.children[char] == nil {
			node.children[char] = &TrieNode{
				children: make(map[rune]*TrieNode),
				paths:    []string{},
			}
		}
		node = node.children[char]
	}
	node.mutex.Lock()
	node.paths = append(node.paths, path)
	node.mutex.Unlock()
}

// Remove removes a key-value pair from the trie
func (t *Trie) Remove(key string, path string) {
	node := t.root
	for _, char := range strings.ToLower(key) {
		if node.children[char] == nil {
			return
		}
		node = node.children[char]
	}
	node.mutex.Lock()
	defer node.mutex.Unlock()
	for i, p := range node.paths {
		if p == path {
			node.paths = append(node.paths[:i], node.paths[i+1:]...)
			break
		}
	}
}

// SearchPrefix finds all paths that match the given prefix
func (t *Trie) SearchPrefix(prefix string) []string {
	node := t.root
	lowerPrefix := strings.ToLower(prefix)

	// Navigate to the prefix node
	for _, char := range lowerPrefix {
		if node.children[char] == nil {
			return []string{} // No matches
		}
		node = node.children[char]
	}

	// Collect all paths from this node and its children
	return t.collectPaths(node)
}

// collectPaths recursively collects all paths from a node and its children
func (t *Trie) collectPaths(node *TrieNode) []string {
	node.mutex.RLock()
	defer node.mutex.RUnlock()

	paths := make([]string, 0, len(node.paths))
	paths = append(paths, node.paths...)

	// Collect from children
	for _, child := range node.children {
		paths = append(paths, t.collectPaths(child)...)
	}

	return paths
}
