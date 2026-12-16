package provider_registrar

import (
	"sync"
	"testing"
)

// TestConcurrentFirstUse hammers every accessor from many goroutines on a cold registry.
// Run with -race. Before the sync.Once guard this crashed with "concurrent map writes"
// or returned half-built maps (MRMO-779).
func TestConcurrentFirstUse(t *testing.T) {
	const workers = 20
	var wg sync.WaitGroup
	errs := make(chan string, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			switch i % 4 {
			case 0:
				res, ds := GetProviderResources()
				if len(res) == 0 || len(ds) == 0 {
					errs <- "empty provider resources/datasources"
				}
			case 1:
				if len(GetResourceExporters()) == 0 {
					errs <- "empty exporters"
				}
			case 2:
				if GetResourceExporterByResourceType("genesyscloud_user") == nil {
					errs <- "genesyscloud_user exporter not found"
				}
			case 3:
				if len(GetResourceTypeNames()) == 0 {
					errs <- "empty resource type names"
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}
