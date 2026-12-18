package dependent_consumers

import (
	"os"
	"strings"
	"testing"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
)

// TestAccDependentConsumerMapInSyncWithDependencyTrackingTypes calls
// GET /api/v2/architect/dependencytracking/types and fails if Architect
// dependency tracking supports an object type that is neither mapped in
// dependentConsumerMap nor listed in UnmappedDependencyTypes. Unmapped types
// are silently skipped when the exporter resolves flow depends_on.
func TestAccDependentConsumerMapInSyncWithDependencyTrackingTypes(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("set TF_ACC=1 to run; requires a live Genesys Cloud org")
	}
	util.TestAccPreCheck(t)

	config, err := provider.AuthorizeSdk()
	if err != nil {
		t.Fatalf("failed to authorize SDK client: %v", err)
	}

	typeIds, err := GetDependentConsumerProxy(config).getDependencyTrackingTypeIds()
	if err != nil {
		t.Fatal(err)
	}
	if len(typeIds) == 0 {
		t.Fatal("dependency tracking types API returned no types")
	}

	unhandled := FindUnhandledDependencyTypes(typeIds, SetDependentObjectMaps(), UnmappedDependencyTypes)
	if len(unhandled) > 0 {
		t.Fatalf("Architect dependency tracking supports types not handled by dependentConsumerMap: %s\n"+
			"For each one, add a dependentConsumerMap entry in dependent_consumers.go, "+
			"or add it to UnmappedDependencyTypes with the reason it is not mapped.",
			strings.Join(unhandled, ", "))
	}
}
