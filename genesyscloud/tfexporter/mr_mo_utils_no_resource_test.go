package tfexporter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const noResourceTestType = "genesyscloud_routing_skill_group"

// A 404/410 read records nothing, so the caller still gets the "not found"
// text it uses to detect an entity that was deleted.
func TestUnitDiagNoResourceExportedForMrMo_NotFound(t *testing.T) {
	g := &GenesysCloudResourceExporter{ctx: context.Background()}

	diags := g.diagNoResourceExportedForMrMo(noResourceTestType, "abc")

	require.True(t, diags.HasError())
	assert.Equal(t, "Resource abc not found", diags[0].Summary)
}

// MRMO-996: a read that failed with a non-404 error (here a 403) must surface
// that error instead of being reported as "not found".
func TestUnitDiagNoResourceExportedForMrMo_ReadErrorIsSurfaced(t *testing.T) {
	g := &GenesysCloudResourceExporter{ctx: context.Background()}
	g.recordResourceErrors(noResourceTestType, []ResourceErrorInfo{{
		ResourceType: noResourceTestType,
		ResourceID:   "abc",
		ErrorMessage: "Non-retryable error: API Error: 403 - missing.any.division.permissions",
	}})

	diags := g.diagNoResourceExportedForMrMo(noResourceTestType, "abc")

	require.True(t, diags.HasError())
	assert.Contains(t, diags[0].Summary, "API Error: 403")
	assert.NotContains(t, diags[0].Summary, "not found")
}

// An error recorded for a different instance must not change the answer.
func TestUnitDiagNoResourceExportedForMrMo_OtherInstanceError(t *testing.T) {
	g := &GenesysCloudResourceExporter{ctx: context.Background()}
	g.recordResourceErrors(noResourceTestType, []ResourceErrorInfo{{ResourceID: "other", ErrorMessage: "boom"}})

	diags := g.diagNoResourceExportedForMrMo(noResourceTestType, "abc")

	assert.Equal(t, "Resource abc not found", diags[0].Summary)
}
