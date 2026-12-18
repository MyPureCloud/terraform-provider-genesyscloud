package idp_purecloud

// @team: GC IAM (Auth/Donut)
// @chat: #gc-iam-auth-donut
// @jira: IAM
// @pm: David Murray
// @description: Manages the Genesys Cloud (native login) identity provider: whether single sign-on is required and which groups may still log in with Genesys Cloud credentials.

import (
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	registrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"
)

/*
resource_genesycloud_idp_purecloud_schema.go holds three functions within it:

1.  The registration code that registers the Resource and Exporter for the package.
2.  The resource schema definitions for the idp_purecloud resource.
3.  The resource exporter configuration for the idp_purecloud exporter.
*/
const ResourceType = "genesyscloud_idp_purecloud"

// resourceId is the ID of the single Genesys Cloud identity provider in an organization
const resourceId = "purecloud"

// maxNativeLoginExceptionGroups is the most exception groups the API accepts
const maxNativeLoginExceptionGroups = 25

// SetRegistrar registers all of the resources, datasources and exporters in the package
func SetRegistrar(regInstance registrar.Registrar) {
	regInstance.RegisterResource(ResourceType, ResourceIdpPurecloud())
	regInstance.RegisterExporter(ResourceType, IdpPurecloudExporter())
}

// ResourceIdpPurecloud registers the genesyscloud_idp_purecloud resource with Terraform
func ResourceIdpPurecloud() *schema.Resource {
	return &schema.Resource{
		Description: "Genesys Cloud identity provider, which controls login with Genesys Cloud credentials. " +
			"There is one per organization. Attributes left out of the configuration keep the organization's current value. " +
			"Destroying the resource deletes the stored settings, which re-enables Genesys Cloud login and clears the native login exception settings.",

		CreateContext: provider.CreateWithPooledClient(createIdpPurecloud),
		ReadContext:   provider.ReadWithPooledClient(readIdpPurecloud),
		UpdateContext: provider.UpdateWithPooledClient(updateIdpPurecloud),
		DeleteContext: provider.DeleteWithPooledClient(deleteIdpPurecloud),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		SchemaVersion: 1,
		Timeouts: &schema.ResourceTimeout{
			Update: schema.DefaultTimeout(8 * time.Minute),
			Read:   schema.DefaultTimeout(8 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			`disabled`: {
				Description: `True if login with Genesys Cloud credentials is disabled, so users must log in with single sign-on. At least one single sign-on identity provider must be configured.`,
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeBool,
			},
			`native_login_exceptions_enabled`: {
				Description: `True if members of the groups in native_login_exception_group_ids can still log in with Genesys Cloud credentials while single sign-on is required. Exception users must use multi-factor authentication. Requires the organization to have SSO-only exceptions available.`,
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeBool,
			},
			`native_login_exception_group_ids`: {
				Description: `IDs of the groups whose members can log in with Genesys Cloud credentials while single sign-on is required and native_login_exceptions_enabled is true. At most 25. The groups are kept when either setting is turned off. Set to an empty list to remove them.`,
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeSet,
				MaxItems:    maxNativeLoginExceptionGroups,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.IsUUID,
				},
			},
		},
	}
}

// IdpPurecloudExporter returns the resourceExporter object used to hold the genesyscloud_idp_purecloud exporter's config
func IdpPurecloudExporter() *resourceExporter.ResourceExporter {
	return &resourceExporter.ResourceExporter{
		GetResourcesFunc: provider.GetAllWithPooledClient(getAllIdpPurecloud),
		IsSingleton:      true,
		ExportId:         ResourceType,
		RefAttrs: map[string]*resourceExporter.RefAttrSettings{
			"native_login_exception_group_ids": {RefType: "genesyscloud_group"},
		},
	}
}
