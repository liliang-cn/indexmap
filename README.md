# IndexMap

`indexmap` is a Go library providing a generic map implementation that preserves insertion order and supports O(1) access by index. It is inspired by Rust's `indexmap` crate and Python's `OrderedDict`.

## Features

- **Order Preservation:** Iteration order matches insertion order.
- **Indexed Access:** Get key/value pairs by their integer index (0-based).
- **Generic:** Works with any `comparable` key and `any` value.
- **Dual Removal Strategies:**
    - `Remove(key)`: Stable removal (O(N)), preserves order of remaining elements.
    - `SwapRemove(key)`: Fast removal (O(1)), moves the last element to the removed spot (changes order).
- **Manipulation:** Move elements to front or back (O(N)).
- **Concurrency:** Thread-safe wrapper available via `NewSafe`.

## Installation

```bash
go get github.com/liliang-cn/indexmap
```

## Usage

### Basic Usage

```go
package main

import (
	"fmt"
	"github.com/liliang-cn/indexmap"
)

func main() {
	// Create a new IndexMap
	m := indexmap.New[string, int]()

	// 1. Set values (maintains insertion order)
	m.Set("apple", 10)
	m.Set("banana", 20)
	m.Set("cherry", 30)

	// 2. Get by Key
	if val, ok := m.Get("banana"); ok {
		fmt.Println("banana:", val) // 20
	}

	// 3. Get by Index
	key, val := m.GetAt(1)
	fmt.Printf("Index 1: %s=%d\n", key, val) // banana=20

	// 4. Iterate (Forward)
	fmt.Println("Forward:")
	m.Range(func(k string, v int) bool {
		fmt.Printf("%s: %d\n", k, v)
		return true
	})
	
	// 5. Iterate (Backward)
	fmt.Println("Backward:")
	m.ReverseRange(func(k string, v int) bool {
		fmt.Printf("%s: %d\n", k, v)
		return true
	})
}
```

### Advanced Manipulation

```go
// Move "cherry" to the front (O(N))
m.MoveToFront("cherry")
// Order: cherry, apple, banana

// Move "apple" to the back (O(N))
m.MoveToBack("apple")
// Order: cherry, banana, apple

// Remove "banana" keeping order (O(N))
m.Remove("banana")
// Order: cherry, apple
```

### Concurrent Usage

For thread-safe operations, use `NewSafe`. It uses `sync.RWMutex` internally.

```go
func main() {
	// Create a thread-safe IndexMap
	sm := indexmap.NewSafe[string, int]()

	// Safe for concurrent goroutines
	go func() {
		sm.Set("key1", 100)
	}()

	go func() {
		if val, ok := sm.Get("key1"); ok {
			fmt.Println(val)
		}
	}()
}
```

## Performance Note

- **Get / Set / GetAt**: O(1)
- **SwapRemove**: O(1) - Use this if you don't care about order preservation after removal.
- **Remove / Move**: O(N) - These operations require shifting elements in the underlying slice.

## License

MIT
