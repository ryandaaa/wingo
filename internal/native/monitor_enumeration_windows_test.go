//go:build windows

package native

import (
	"sync"
	"testing"
)

func TestConcurrentNativeReadOnlyEnumeration(t *testing.T) {
	// Actual Windows runtime test, no changes to shell/windows or settings.
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				monitors := listMonitors()
				seen := map[string]bool{}
				for _, m := range monitors {
					if m.Device == "" || seen[m.Device] {
						t.Errorf("invalid monitor snapshot")
					}
					seen[m.Device] = true
				}
				windows := windowList(0)
				ids := map[uintptr]bool{}
				for _, w := range windows {
					if ids[w.Handle] || !w.Identity.Valid() {
						t.Errorf("enumeration mixed invalid snapshots")
					}
					ids[w.Handle] = true
				}
			}
		}()
	}
	wg.Wait()
}
