package store

import "sync"

var (
	urlMap = make(map[string]string)
	mu     sync.RWMutex
)

func Save(short string, long string) {
	mu.Lock()
	defer mu.Unlock()
	urlMap[short] = long
}

func Get(short string) (string, bool) {
	mu.RLock()
	defer mu.RUnlock()
	long, found := urlMap[short]
	return long, found
}
