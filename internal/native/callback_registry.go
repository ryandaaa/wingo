package native

import (
	"sync"
	"sync/atomic"
)

// Windows enumeration callbacks accept an integer LPARAM. A per-invocation
// registry avoids passing Go pointers through the OS or sharing mutable
// enumeration buffers between simultaneous UI and worker calls.
type callbackRegistry[T any] struct {
	sequence atomic.Uintptr
	items    sync.Map
}

func (r *callbackRegistry[T]) add(data *T) uintptr {
	for {
		id := r.sequence.Add(1)
		if id == 0 {
			continue
		}
		if _, loaded := r.items.LoadOrStore(id, data); !loaded {
			return id
		}
	}
}
func (r *callbackRegistry[T]) get(id uintptr) (*T, bool) {
	data, ok := r.items.Load(id)
	if !ok {
		return nil, false
	}
	return data.(*T), true
}
func (r *callbackRegistry[T]) remove(id uintptr) { r.items.Delete(id) }
