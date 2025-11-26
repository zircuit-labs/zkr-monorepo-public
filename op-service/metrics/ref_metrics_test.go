package metrics

import (
	"sync"
	"testing"

	"github.com/zircuit-labs/l2-geth/common"
)

// TestRefMetrics_MapRace checks if the RefMetrics RecordRef method is concurrency safe
func TestRefMetrics_MapRace(t *testing.T) {
	registry := NewRegistry()
	factory := With(registry)
	m := MakeRefMetrics("", factory)

	const goroutines = 50
	const iterations = 2000

	wg := sync.WaitGroup{}
	wg.Add(goroutines)

	// all goroutines will hammer the same labels at once
	// labels := []string{"l2", "head"}
	h := common.BytesToHash([]byte("race!"))

	for range goroutines {
		go func() {
			defer wg.Done()
			for i := range iterations {
				// This calls recordRefWithLabels → WithLabelValues
				m.RecordRef("l2", "head", uint64(i), uint64(i+1), h)
			}
		}()
	}

	wg.Wait()
}
