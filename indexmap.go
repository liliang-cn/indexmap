package indexmap

import "fmt"

// entry holds the key and value.
type entry[K comparable, V any] struct {
	key   K
	value V
}

// IndexMap implements a map that preserves insertion order and allows indexing.
// It is not safe for concurrent use.
type IndexMap[K comparable, V any] struct {
	entries []entry[K, V]
	indices map[K]int
}

// New creates a new instance of IndexMap.
func New[K comparable, V any](capacity ...int) *IndexMap[K, V] {
	cap := 0
	if len(capacity) > 0 {
		cap = capacity[0]
	}
	return &IndexMap[K, V]{
		entries: make([]entry[K, V], 0, cap),
		indices: make(map[K]int, cap),
	}
}

// Set adds or updates a key-value pair.
func (m *IndexMap[K, V]) Set(key K, value V) {
	if idx, ok := m.indices[key]; ok {
		m.entries[idx].value = value
		return
	}
	m.indices[key] = len(m.entries)
	m.entries = append(m.entries, entry[K, V]{key: key, value: value})
}

// Get retrieves a value by key.
func (m *IndexMap[K, V]) Get(key K) (V, bool) {
	idx, ok := m.indices[key]
	if !ok {
		var zero V
		return zero, false
	}
	return m.entries[idx].value, true
}

// GetAt retrieves a key and value by index.
// Panics if index is out of bounds.
func (m *IndexMap[K, V]) GetAt(index int) (K, V) {
	if index < 0 || index >= len(m.entries) {
		panic(fmt.Sprintf("index out of range: %d", index))
	}
	e := m.entries[index]
	return e.key, e.value
}

// Len returns the number of items in the map.
func (m *IndexMap[K, V]) Len() int {
	return len(m.entries)
}

// Remove removes a key from the map, preserving the order of remaining items.
// This operation is O(N).
func (m *IndexMap[K, V]) Remove(key K) bool {
	idx, ok := m.indices[key]
	if !ok {
		return false
	}

	// Delete from map
	delete(m.indices, key)

	// Remove from slice (shift elements to preserve order)
	copy(m.entries[idx:], m.entries[idx+1:])
	m.entries = m.entries[:len(m.entries)-1]

	// Update indices for shifted elements
	for i := idx; i < len(m.entries); i++ {
		m.indices[m.entries[i].key] = i
	}

	return true
}

// SwapRemove removes a key from the map by swapping it with the last element.
// This operation is O(1) but does not preserve the order of the remaining items.
func (m *IndexMap[K, V]) SwapRemove(key K) bool {
	idx, ok := m.indices[key]
	if !ok {
		return false
	}

	delete(m.indices, key)

	lastIdx := len(m.entries) - 1
	if idx < lastIdx {
		// Swap with the last element
		lastEntry := m.entries[lastIdx]
		m.entries[idx] = lastEntry
		m.indices[lastEntry.key] = idx
	}

	// Remove the last element
	m.entries = m.entries[:lastIdx]

	return true
}

// Range iterates over the map in insertion order.
// If f returns false, iteration is stopped.
func (m *IndexMap[K, V]) Range(f func(key K, value V) bool) {
	for _, e := range m.entries {
		if !f(e.key, e.value) {
			break
		}
	}
}

// ReverseRange iterates over the map in reverse insertion order.
// If f returns false, iteration is stopped.
func (m *IndexMap[K, V]) ReverseRange(f func(key K, value V) bool) {
	for i := len(m.entries) - 1; i >= 0; i-- {
		e := m.entries[i]
		if !f(e.key, e.value) {
			break
		}
	}
}

// MoveToFront moves the element with the given key to the beginning of the map.
// If the key does not exist, it returns false.
// This operation is O(N).
func (m *IndexMap[K, V]) MoveToFront(key K) bool {
	idx, ok := m.indices[key]
	if !ok || idx == 0 {
		return ok
	}

	e := m.entries[idx]

	// Shift elements from 0 to idx-1 to the right
	copy(m.entries[1:], m.entries[0:idx])

	m.entries[0] = e

	// Update indices
	for i := 0; i <= idx; i++ {
		m.indices[m.entries[i].key] = i
	}

	return true
}

// MoveToBack moves the element with the given key to the end of the map.
// If the key does not exist, it returns false.
// This operation is O(N).
func (m *IndexMap[K, V]) MoveToBack(key K) bool {
	idx, ok := m.indices[key]
	if !ok || idx == len(m.entries)-1 {
		return ok
	}

	e := m.entries[idx]

	// Shift elements from idx+1 to end to the left
	copy(m.entries[idx:], m.entries[idx+1:])

	m.entries[len(m.entries)-1] = e

	// Update indices
	for i := idx; i < len(m.entries); i++ {
		m.indices[m.entries[i].key] = i
	}

	return true
}

// Keys returns a slice of keys in insertion order.
func (m *IndexMap[K, V]) Keys() []K {
	keys := make([]K, len(m.entries))
	for i, e := range m.entries {
		keys[i] = e.key
	}
	return keys
}

// Values returns a slice of values in insertion order.
func (m *IndexMap[K, V]) Values() []V {
	values := make([]V, len(m.entries))
	for i, e := range m.entries {
		values[i] = e.value
	}
	return values
}
