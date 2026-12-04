package idp_purecloud

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/consistency_checker"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/constants"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/lists"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
The resource_genesyscloud_idp_purecloud.go contains all of the methods that perform the core logic for a resource.
*/

// getAllIdpPurecloud retrieves the Genesys Cloud identity provider and is used for the exporter
func getAllIdpPurecloud(ctx context.Context, clientConfig *platformclientv2.Configuration) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
	// Although this resource has only a single instance, we fetch it from the API
	// to verify the user's permission to access this resource's API endpoint(s).
	proxy := getIdpPurecloudProxy(clientConfig)
	resources := make(resourceExporter.ResourceIDMetaMap)

	_, resp, err := proxy.getIdpPurecloud(ctx)
	if err != nil {
		if util.IsStatus404(resp) {
			return resources, nil
		}
		return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get IDP purecloud error: %s", err), resp)
	}

	resources[resourceId] = &resourceExporter.ResourceMeta{BlockLabel: resourceId}
	return resources, nil
}

// createIdpPurecloud is used by the idp_purecloud resource to manage the Genesys Cloud identity provider
func createIdpPurecloud(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("Creating IDP purecloud")
	d.SetId(resourceId)
	return updateIdpPurecloud(ctx, d, meta)
}

// readIdpPurecloud is used by the idp_purecloud resource to read the Genesys Cloud identity provider
func readIdpPurecloud(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getIdpPurecloudProxy(sdkConfig)
	cc := consistency_checker.NewConsistencyCheck(ctx, d, meta, ResourceIdpPurecloud(), constants.ConsistencyChecks(), ResourceType)

	log.Printf("Reading idp purecloud %s", d.Id())

	return util.WithRetriesForReadCustomTimeout(ctx, d.Timeout(schema.TimeoutRead), d, func() *retry.RetryError {
		purecloud, resp, getErr := proxy.getIdpPurecloud(ctx)
		if getErr != nil {
			if util.IsStatus404(resp) {
				return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Failed to read IDP purecloud: %s", getErr), resp))
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Failed to read IDP purecloud: %s", getErr), resp))
		}

		flattenIdpPurecloud(d, purecloud)

		log.Printf("Read idp purecloud")
		return cc.CheckState(d)
	})
}

// updateIdpPurecloud is used by the idp_purecloud resource to update the Genesys Cloud identity provider
func updateIdpPurecloud(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getIdpPurecloudProxy(sdkConfig)

	current, resp, err := proxy.getIdpPurecloud(ctx)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to read idp purecloud before update: %s", err), resp)
	}

	purecloud := buildIdpPurecloudRequest(d.GetRawConfig(), current)

	log.Printf("Updating idp purecloud")
	resp, err = proxy.updateIdpPurecloud(ctx, &purecloud)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update idp purecloud: %s", err), resp)
	}

	log.Printf("Updated idp purecloud")
	return readIdpPurecloud(ctx, d, meta)
}

// deleteIdpPurecloud is used by the idp_purecloud resource to delete the stored Genesys Cloud identity provider.
// Afterwards the organization uses the default provider, which allows Genesys Cloud login.
func deleteIdpPurecloud(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getIdpPurecloudProxy(sdkConfig)

	resp, err := proxy.deleteIdpPurecloud(ctx)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to delete idp purecloud: %s", err), resp)
	}

	return util.WithRetries(ctx, 60*time.Second, func() *retry.RetryError {
		purecloud, resp, err := proxy.getIdpPurecloud(ctx)
		if err != nil {
			if util.IsStatus404(resp) {
				log.Printf("Deleted IDP purecloud")
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Error deleting IDP purecloud: %s", err), resp))
		}
		if purecloud.Disabled == nil || !*purecloud.Disabled {
			log.Printf("Deleted IDP purecloud")
			return nil
		}
		return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, "IDP purecloud is still disabled", resp))
	})
}

// flattenIdpPurecloud sets the resource data from a Genesys Cloud identity provider
func flattenIdpPurecloud(d *schema.ResourceData, purecloud *platformclientv2.Purecloud) {
	resourcedata.SetNillableValue(d, "disabled", purecloud.Disabled)
	resourcedata.SetNillableValue(d, "native_login_exceptions_enabled", purecloud.NativeLoginExceptionsEnabled)
	if purecloud.NativeLoginExceptionGroupIds == nil {
		_ = d.Set("native_login_exception_group_ids", nil)
	} else {
		_ = d.Set("native_login_exception_group_ids", lists.StringListToSet(*purecloud.NativeLoginExceptionGroupIds))
	}
}
