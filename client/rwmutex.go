package client

import (
	"sync"
)

type StdRWMutex[K comparable, V any] struct {
	client map[K]V
	mu     sync.RWMutex
}

func (std *StdRWMutex[K, V]) Init(capacity int) {
	std.client = make(map[K]V, capacity)
}

func (std *StdRWMutex[K, V]) Name() string {
	return "std-rw-mutex"
}

func (std *StdRWMutex[K, V]) Get(key K) (V, bool) {
	std.mu.RLock()
	defer std.mu.RUnlock()
	value, ok := std.client[key]
	return value, ok
}

func (std *StdRWMutex[K, V]) Set(key K, value V) {
	std.mu.Lock()
	defer std.mu.Unlock()
	std.client[key] = value
}

func (std *StdRWMutex[K, V]) Close() {
	std.client = nil
}
