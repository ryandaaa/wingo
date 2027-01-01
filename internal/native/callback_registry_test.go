package native

import (
	"sync"
	"testing"
)

func TestCallbackRegistryIsolatesConcurrentEnumerators(t *testing.T) {
	var registry callbackRegistry[int]
	var wg sync.WaitGroup
	for i := 0; i < 160; i++ {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			c := v
			id := registry.add(&c)
			for j := 0; j < 10; j++ {
				if p, ok := registry.get(id); !ok || p == nil || *p != v {
					t.Errorf("wrong context %d", v)
				}
			}
			registry.remove(id)
			if _, ok := registry.get(id); ok {
				t.Error("stale callback context")
			}
		}(i)
	}
	wg.Wait()
	if _, ok := registry.get(0); ok {
		t.Fatal("zero callback token registered")
	}
}
