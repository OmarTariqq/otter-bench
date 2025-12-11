package client

import (
	"sync"
)

type StdMutex[K comparable, V any] struct {
	client map[K]V
	mu     sync.Mutex
}

func (std *StdMutex[K, V]) Init(capacity int) {
	std.client = make(map[K]V, capacity)
}

func (std *StdMutex[K, V]) Name() string {
	return "std-mutex"
}

func (std *StdMutex[K, V]) Get(key K) (V, bool) {
	std.mu.Lock()
	defer std.mu.Unlock()
	value, ok := std.client[key]
	return value, ok
}

func (std *StdMutex[K, V]) Set(key K, value V) {
	std.mu.Lock()
	defer std.mu.Unlock()
	std.client[key] = value
}

func (std *StdMutex[K, V]) Close() {
	std.client = nil
}
