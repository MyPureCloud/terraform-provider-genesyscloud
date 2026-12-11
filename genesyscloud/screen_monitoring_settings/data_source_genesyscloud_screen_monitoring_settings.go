package screen_monitoring_settings

import (
	"context"
	"fmt"
	"time"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
   The data_source_genesyscloud_screen_monitoring_settings.go contains the data source implementation for the resource.

   Note: This code should contain no code for doing the actual lookup in Genesys Cloud. Instead,
   it should be added to the _proxy.go file for the class using our proxy pattern.
*/

func dataSourceScreenMonitoringSettingsRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sdkConfig := m.(*provider.ProviderMeta).ClientConfig
	proxy := getScreenMonitoringSettingsProxy(sdkConfig)

	return util.WithRetries(ctx, 15*time.Second, func() *retry.RetryError {
		settings, resp, err := proxy.getScreenMonitoringSettings(ctx)
		if err != nil {
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("error requesting screen monitoring settings | error: %s", err), resp))
		}

		// The organization screen monitoring settings are a singleton; assign the fixed ID.
		d.SetId(screenMonitoringSettingsId)
		setScreenMonitoringSettingsToResourceData(d, settings)
		return nil
	})
}
