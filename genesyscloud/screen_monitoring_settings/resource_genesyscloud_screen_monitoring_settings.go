package screen_monitoring_settings

import (
	"context"
	"fmt"
	"log"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/consistency_checker"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/constants"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
The resource_genesyscloud_screen_monitoring_settings.go contains all the methods that perform the core logic for the resource.
*/

// screenMonitoringSettingsId is the fixed ID assigned to this singleton resource
const screenMonitoringSettingsId = "screen_monitoring_settings"

// getAllScreenMonitoringSettings fetches the organization screen monitoring settings for the exporter.
func getAllScreenMonitoringSettings(ctx context.Context, clientConfig *platformclientv2.Configuration) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
	// Although this resource has only a single instance, we attempt to fetch the data from
	// the API in order to verify the user's permission to access this resource's API endpoint.
	proxy := getScreenMonitoringSettingsProxy(clientConfig)
	resources := make(resourceExporter.ResourceIDMetaMap)

	_, resp, err := proxy.getScreenMonitoringSettings(ctx)
	if err != nil {
		if util.IsStatus404(resp) {
			// Nothing to export
			return resources, nil
		}
		return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get %s resource due to error: %s", ResourceType, err), resp)
	}

	resources[screenMonitoringSettingsId] = &resourceExporter.ResourceMeta{BlockLabel: ResourceType}
	return resources, nil
}

// createScreenMonitoringSettings is used by the screen_monitoring_settings resource to set the Genesys Cloud screen monitoring settings.
// Since the API has no create operation, we assign a fixed ID and delegate to update.
func createScreenMonitoringSettings(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	d.SetId(screenMonitoringSettingsId)
	return updateScreenMonitoringSettings(ctx, d, meta)
}

// readScreenMonitoringSettings is used by the screen_monitoring_settings resource to read the screen monitoring settings from Genesys Cloud
func readScreenMonitoringSettings(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getScreenMonitoringSettingsProxy(sdkConfig)
	cc := consistency_checker.NewConsistencyCheck(ctx, d, meta, ResourceScreenMonitoringSettings(), constants.ConsistencyChecks(), ResourceType)

	log.Printf("Reading screen monitoring settings %s", d.Id())

	return util.WithRetriesForRead(ctx, d, func() *retry.RetryError {
		settings, resp, getErr := proxy.getScreenMonitoringSettings(ctx)
		if getErr != nil {
			if util.IsStatus404(resp) {
				return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Failed to read screen monitoring settings %s | error: %s", d.Id(), getErr), resp))
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Failed to read screen monitoring settings %s | error: %s", d.Id(), getErr), resp))
		}

		setScreenMonitoringSettingsToResourceData(d, settings)

		log.Printf("Read screen monitoring settings %s", d.Id())
		return cc.CheckState(d)
	})
}

// updateScreenMonitoringSettings is used by the screen_monitoring_settings resource to update the screen monitoring settings in Genesys Cloud
func updateScreenMonitoringSettings(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getScreenMonitoringSettingsProxy(sdkConfig)
	request := getScreenMonitoringSettingsFromResourceData(d)

	log.Printf("Updating screen monitoring settings %s", d.Id())

	// The API returns a 400 when max_simultaneous_screen_monitoring_sessions exceeds the concurrent
	// screen monitoring limit of the organization; the API error message is surfaced as-is.
	resp, err := proxy.updateScreenMonitoringSettings(ctx, &request)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update screen monitoring settings: %s", err), resp)
	}

	log.Printf("Updated screen monitoring settings %s", d.Id())
	return readScreenMonitoringSettings(ctx, d, meta)
}

// deleteScreenMonitoringSettings is a no-op for the screen_monitoring_settings resource. The settings always exist
// for an organization (the API has no delete operation); Terraform simply removes them from state.
func deleteScreenMonitoringSettings(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("Deleting screen monitoring settings %s is a no-op; removing from state only", d.Id())
	return nil
}
