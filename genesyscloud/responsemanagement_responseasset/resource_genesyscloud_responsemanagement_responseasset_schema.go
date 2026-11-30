package responsemanagement_responseasset

// @team: Response Management
// @chat: #genesys-cloud-canned-responses
// @pm: Marudhu Pandian
// @jira: RESPONSES
// @description: Response management provides the ability to support 'canned' responses to commonly asked questions for contact center users. The responses are designed to be used with email, chat, SMS, etc.

import (
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	registrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/validators"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
resource_genesycloud_responsemanagement_responseasset_schema.go holds four functions within it:

1.  The registration code that registers the Datasource, Resource and Exporter for the package.
2.  The resource schema definitions for the responsemanagement_responseasset resource.
3.  The datasource schema definitions for the responsemanagement_responseasset datasource.
4.  The resource exporter configuration for the responsemanagement_responseasset exporter.
*/

const ResourceType = "genesyscloud_responsemanagement_responseasset"
const S3Enabled = true

// SetRegistrar registers all of the resources, datasources and exporters in the package
func SetRegistrar(regInstance registrar.Registrar) {
	regInstance.RegisterResource(ResourceType, ResourceResponseManagementResponseAsset())
	regInstance.RegisterDataSource(ResourceType, DataSourceResponseManagementResponseAsset())
	regInstance.RegisterExporter(ResourceType, ExporterResponseManagementResponseAsset())
}

// ResourceResponsemanagementResponseasset registers the genesyscloud_responsemanagement_responseasset resource with Terraform
func ResourceResponseManagementResponseAsset() *schema.Resource {
	return &schema.Resource{
		Description: `Genesys Cloud responsemanagement response asset.

The file type is detected from the file content, not the file name. Images (jpg/jpeg, png, gif) up to 25 MB are always supported. When file attachments are enabled for the organization, the following types are also supported up to 100 MB: bmp, tiff, svg, pdf, doc, docx, txt, xls, xlsx, csv, xml, json, vcf, ics, mp4, mov, webm, mpeg, mpg, 3gp, m4a, aac, mp3 and wav. Genesys Cloud validates the file after upload; if it is rejected, the apply fails with the error code and message returned by the API (for example UNSUPPORTED_FILE_FORMAT or FILE_SIZE_EXCEEDED).`,

		CreateContext: provider.CreateWithPooledClient(createRespManagementRespAsset),
		ReadContext:   provider.ReadWithPooledClient(readRespManagementRespAsset),
		UpdateContext: provider.UpdateWithPooledClient(updateRespManagementRespAsset),
		DeleteContext: provider.DeleteWithPooledClient(deleteRespManagementRespAsset),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: customdiff.All(
			customdiff.ComputedIf("file_content_hash", validators.ValidateFileContentHashChanged("filename", "file_content_hash", S3Enabled)),
		),
		SchemaVersion: 1,
		Schema: map[string]*schema.Schema{
			`filename`: {
				Description:      "Name of the file to upload. Changing the name attribute will cause the existing response asset to be dropped and recreated with a new ID. It must not start with a dot and not end with a forward slash. If the referenced file is stored on S3, it will be downloaded to temporary storage to satisfy API requirements. When referencing a local file, the following characters are not allowed: \\{^}%`]\">[~<#|",
				Required:         true,
				ForceNew:         true,
				Type:             schema.TypeString,
				ValidateDiagFunc: validators.ValidateResponseAssetName,
			},
			`division_id`: {
				Description: `Division to associate to this asset. Can only be used with this division.`,
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeString,
			},
			"file_content_hash": {
				Description: "Hash value of the response asset file content. Used to detect changes. Note: If the file content hash changes, the existing response asset will be dropped and recreated with a new ID",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
			},
			"content_location": {
				Description: "Location URL of the response asset file content.",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
			},
			`name`: {
				Description: "Name of the response asset. Can be optionally defined to replace the name given in the filename. Changing the name attribute will cause the existing response asset to be dropped and recreated with a new ID. It must not start with a dot and not end with a forward slash. The following characters are not allowed: \\{^}%`]\">[~<#|,",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// Suppress diff when the only difference is path separators (backslash vs forward slash)
					// or a Windows drive letter prefix, since these are normalized before sending to the API.
					return normalizeAssetName(old) == normalizeAssetName(new)
				},
			},
		},
	}
}

func DataSourceResponseManagementResponseAsset() *schema.Resource {
	return &schema.Resource{
		Description: "Data source for Genesys Cloud Response Management Response Assets. Select a response asset by name.",
		ReadContext: provider.ReadWithPooledClient(dataSourceResponseManagementResponseAssetRead),
		Schema: map[string]*schema.Schema{
			"name": {
				Description: "Response asset name.",
				Type:        schema.TypeString,
				Required:    true,
			},
		},
	}
}

func ExporterResponseManagementResponseAsset() *resourceExporter.ResourceExporter {
	return &resourceExporter.ResourceExporter{
		GetResourcesFunc: provider.GetAllWithPooledClient(getAllResponseAssets),
		RefAttrs: map[string]*resourceExporter.RefAttrSettings{
			"division_id": {RefType: "genesyscloud_auth_division"},
		},
		CustomFileWriter: resourceExporter.CustomFileWriterSettings{
			RetrieveAndWriteFilesFunc: responsemanagementResponseassetResolver,
			SubDirectory:              "response_assets",
		},
		ThirdPartyRefAttrs: []string{
			"filename",
			"file_content_hash",
		},
	}
}
