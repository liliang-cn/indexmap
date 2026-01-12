package indexmap

import (
	"reflect"
	"testing"
)

func TestIndexMap_Basic(t *testing.T) {
	m := New[string, int]()

	m.Set("a", 1)
	m.Set("b", 2)
	m.Set("c", 3)

	if m.Len() != 3 {
		t.Errorf("expected len 3, got %d", m.Len())
	}

	val, ok := m.Get("b")
	if !ok || val != 2 {
		t.Errorf("expected 2, got %d (ok: %v)", val, ok)
	}

	// Update existing
	m.Set("b", 20)
	val, ok = m.Get("b")
	if !ok || val != 20 {
		t.Errorf("expected 20, got %d", val)
	}

	// Verify order hasn't changed on update
	keys := m.Keys()
	expectedKeys := []string{"a", "b", "c"}
	if !reflect.DeepEqual(keys, expectedKeys) {
		t.Errorf("expected keys %v, got %v", expectedKeys, keys)
	}
}

func TestIndexMap_GetAt(t *testing.T) {
	m := New[string, int]()
	m.Set("one", 1)
	m.Set("two", 2)

	k, v := m.GetAt(1)
	if k != "two" || v != 2 {
		t.Errorf("GetAt(1) expected (two, 2), got (%s, %d)", k, v)
	}
}

func TestIndexMap_Remove_Stable(t *testing.T) {
	m := New[string, int]()
	keys := []string{"a", "b", "c", "d", "e"}
	for i, k := range keys {
		m.Set(k, i)
	}

	// Remove middle element 'c'
	m.Remove("c")

	// Verify order: a, b, d, e
	expected := []string{"a", "b", "d", "e"}
	if !reflect.DeepEqual(m.Keys(), expected) {
		t.Errorf("After Remove('c'), expected %v, got %v", expected, m.Keys())
	}

	// Verify indices map is updated implicitly by checking correct key at index
	// 'd' should be at index 2
	if key, _ := m.GetAt(2); key != "d" {
		t.Errorf("Index 2 should be 'd', got %s", key)
	}
}

func TestIndexMap_SwapRemove(t *testing.T) {
	m := New[string, int]()
	keys := []string{"a", "b", "c", "d", "e"}
	for i, k := range keys {
		m.Set(k, i)
	}

	// SwapRemove 'b' (index 1). Should replace 'b' with 'e' (last).
	m.SwapRemove("b")

	// Order might be: a, e, c, d (since 'e' moved to 'b's spot)
	expected := []string{"a", "e", "c", "d"}
	if !reflect.DeepEqual(m.Keys(), expected) {
		t.Errorf("After SwapRemove('b'), expected %v, got %v", expected, m.Keys())
	}

	// Verify indices map is updated implicitly
	// 'e' should be at index 1
	if key, _ := m.GetAt(1); key != "e" {
		t.Errorf("Index 1 should be 'e', got %s", key)
	}
}

func TestIndexMap_Range(t *testing.T) {
	m := New[string, int]()
	m.Set("x", 10)
	m.Set("y", 20)
	m.Set("z", 30)

	var keys []string
	m.Range(func(k string, v int) bool {
		keys = append(keys, k)
		return k != "y" // Stop after 'y'
	})

	expected := []string{"x", "y"}
	if !reflect.DeepEqual(keys, expected) {
		t.Errorf("Range iteration expected %v, got %v", expected, keys)
	}
}

func TestIndexMap_Values(t *testing.T) {
	m := New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)

	vals := m.Values()
	expected := []int{1, 2}
	if !reflect.DeepEqual(vals, expected) {
		t.Errorf("Values expected %v, got %v", expected, vals)
	}
}

func TestIndexMap_EdgeCases(t *testing.T) {
	m := New[string, int]()

	// Empty map
	if _, ok := m.Get("a"); ok {
		t.Error("Get on empty map should fail")
	}
	if m.Remove("a") {
		t.Error("Remove on empty map should fail")
	}
	if m.SwapRemove("a") {
		t.Error("SwapRemove on empty map should fail")
	}
	if m.Len() != 0 {
		t.Errorf("Empty map len should be 0, got %d", m.Len())
	}

	// Duplicate Keys
	m.Set("a", 1)
	m.Set("a", 2)
	if m.Len() != 1 {
		t.Errorf("Duplicate key should not increase len, got %d", m.Len())
	}
	if v, _ := m.Get("a"); v != 2 {
		t.Errorf("Duplicate key should update value to 2, got %d", v)
	}

	// Move non-existent
	if m.MoveToFront("z") {
		t.Error("MoveToFront on non-existent key should return false")
	}
}

func TestIndexMap_Move(t *testing.T) {
	// Setup: a, b, c, d, e
	setup := func() *IndexMap[string, int] {
		m := New[string, int]()
		keys := []string{"a", "b", "c", "d", "e"}
		for i, k := range keys {
			m.Set(k, i)
		}
		return m
	}

	// MoveToFront Middle
	m := setup()
	m.MoveToFront("c") // Expected: c, a, b, d, e
	expected := []string{"c", "a", "b", "d", "e"}
	if !reflect.DeepEqual(m.Keys(), expected) {
		t.Errorf("MoveToFront('c') expected %v, got %v", expected, m.Keys())
	}
	// Verify Index Integrity
	// 'a' should be at index 1
	if key, _ := m.GetAt(1); key != "a" {
		t.Errorf("Index 1 should be 'a', got %s", key)
	}

	// MoveToFront First (No-op)
	m = setup()
	m.MoveToFront("a")
	expected = []string{"a", "b", "c", "d", "e"}
	if !reflect.DeepEqual(m.Keys(), expected) {
		t.Errorf("MoveToFront('a') expected %v, got %v", expected, m.Keys())
	}

	// MoveToBack Middle
	m = setup()
	m.MoveToBack("c") // Expected: a, b, d, e, c
	expected = []string{"a", "b", "d", "e", "c"}
	if !reflect.DeepEqual(m.Keys(), expected) {
		t.Errorf("MoveToBack('c') expected %v, got %v", expected, m.Keys())
	}

	// MoveToBack Last (No-op)
	m = setup()
	m.MoveToBack("e")
	expected = []string{"a", "b", "c", "d", "e"}
	if !reflect.DeepEqual(m.Keys(), expected) {
		t.Errorf("MoveToBack('e') expected %v, got %v", expected, m.Keys())
	}
}

func TestIndexMap_ReverseRange(t *testing.T) {
	m := New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	m.Set("c", 3)

	var keys []string
	m.ReverseRange(func(k string, v int) bool {
		keys = append(keys, k)
		return true
	})

	expected := []string{"c", "b", "a"}
	if !reflect.DeepEqual(keys, expected) {
		t.Errorf("ReverseRange expected %v, got %v", expected, keys)
	}
}
