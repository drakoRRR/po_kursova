package index

import "sync"

type Updater struct {
	idx *InvertedIndex
	mu  sync.Mutex
}

func NewUpdater(idx *InvertedIndex) *Updater {
	return &Updater{idx: idx}
}

// Update додає нові документи в індекс
func (u *Updater) Update(files []string) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	for _, f := range files {
		if err := u.idx.BuildIndex(f); err != nil {
			return err
		}
	}
	return nil
}
