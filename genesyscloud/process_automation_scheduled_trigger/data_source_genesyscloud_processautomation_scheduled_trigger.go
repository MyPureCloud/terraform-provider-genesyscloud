package process_automation_scheduled_trigger

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
)

func dataSourceScheduledTriggerRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	proxy := getScheduledTriggerProxy(m.(*provider.ProviderMeta).ClientConfig)
	name := d.Get("name").(string)

	return util.WithRetries(ctx, 15*time.Second, func() *retry.RetryError {
		id, retryable, resp, err := proxy.getScheduledTriggerIdByName(ctx, name)
		if err != nil {
			diagErr := util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Error requesting scheduled trigger %s | error: %s", name, err), resp)
			if retryable {
				return retry.RetryableError(diagErr)
			}
			return retry.NonRetryableError(diagErr)
		}
		d.SetId(id)
		return nil
	})
}
