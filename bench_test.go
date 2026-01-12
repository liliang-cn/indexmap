package indexmap

import (
	"testing"
)

// BenchmarkMap_Set benchmarks adding new elements.
func BenchmarkMap_Set(b *testing.B) {
	m := New[int, int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Set(i, i)
	}
}

// BenchmarkMap_Get benchmarks retrieving existing elements.
func BenchmarkMap_Get(b *testing.B) {
	m := New[int, int]()
	for i := 0; i < 1000; i++ {
		m.Set(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Get(i % 1000)
	}
}

// BenchmarkMap_GetAt benchmarks retrieving by index.
func BenchmarkMap_GetAt(b *testing.B) {
	m := New[int, int]()
	for i := 0; i < 1000; i++ {
		m.Set(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.GetAt(i % 1000)
	}
}

// BenchmarkMap_Remove_WorstCase benchmarks removing from the front (O(N) shift).
// This represents the worst-case scenario for stable removal where all elements must be shifted.
func BenchmarkMap_Remove_WorstCase(b *testing.B) {
	m := New[int, int]()
	size := 1000
	// Pre-fill
	for i := 0; i < size; i++ {
		m.Set(i, i)
	}

	head := 0
	tail := size

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Add one at the end
		m.Set(tail, tail)
		tail++

		// Remove from the front (shifts 1000 elements)
		m.Remove(head)
		head++
	}
}

// BenchmarkMap_SwapRemove benchmarks the throughput using SwapRemove (O(1)).
func BenchmarkMap_SwapRemove(b *testing.B) {
	m := New[int, int]()
	size := 1000
	for i := 0; i < size; i++ {
		m.Set(i, i)
	}

	head := 0
	tail := size

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Add one at the end
		m.Set(tail, tail)
		tail++

		// SwapRemove (O(1))
		m.SwapRemove(head)
		head++
	}
}
