package index

import "sync"

type InvertedIndex struct {
	data map[string][]string
	mu   sync.RWMutex
}

func New() *InvertedIndex {
	return &InvertedIndex{
		data: make(map[string][]string),
	}
}

func (idx *InvertedIndex) Add(word, doc string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.data[word] = append(idx.data[word], doc)
}

func (idx *InvertedIndex) Search(word string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.data[word]
}
