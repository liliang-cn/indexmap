package indexmap

import "sync"

// SafeIndexMap is a thread-safe wrapper around IndexMap using sync.RWMutex.
type SafeIndexMap[K comparable, V any] struct {
	mu sync.RWMutex
	m  *IndexMap[K, V]
}

// NewSafe creates a new instance of SafeIndexMap.
func NewSafe[K comparable, V any](capacity ...int) *SafeIndexMap[K, V] {
	return &SafeIndexMap[K, V]{
		m: New[K, V](capacity...),
	}
}

// Set adds or updates a key-value pair safely.
func (sm *SafeIndexMap[K, V]) Set(key K, value V) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.m.Set(key, value)
}

// Get retrieves a value by key safely.
func (sm *SafeIndexMap[K, V]) Get(key K) (V, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.m.Get(key)
}

// GetAt retrieves a key and value by index safely.
func (sm *SafeIndexMap[K, V]) GetAt(index int) (K, V) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.m.GetAt(index)
}

// Len returns the number of items in the map safely.
func (sm *SafeIndexMap[K, V]) Len() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.m.Len()
}

// Remove removes a key safely (stable).
func (sm *SafeIndexMap[K, V]) Remove(key K) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.m.Remove(key)
}

// SwapRemove removes a key safely (unstable).
func (sm *SafeIndexMap[K, V]) SwapRemove(key K) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.m.SwapRemove(key)
}

// Range iterates over the map safely.
// Note: It holds a read lock during the entire iteration.
func (sm *SafeIndexMap[K, V]) Range(f func(key K, value V) bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	sm.m.Range(f)
}

// Keys returns a slice of keys safely.
func (sm *SafeIndexMap[K, V]) Keys() []K {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.m.Keys()
}

// Values returns a slice of values safely.
func (sm *SafeIndexMap[K, V]) Values() []V {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.m.Values()
}

// ReverseRange iterates over the map in reverse insertion order safely.
func (sm *SafeIndexMap[K, V]) ReverseRange(f func(key K, value V) bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	sm.m.ReverseRange(f)
}

// MoveToFront moves the element with the given key to the beginning of the map safely.
func (sm *SafeIndexMap[K, V]) MoveToFront(key K) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.m.MoveToFront(key)
}

// MoveToBack moves the element with the given key to the end of the map safely.
func (sm *SafeIndexMap[K, V]) MoveToBack(key K) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.m.MoveToBack(key)
}
