package knowledge_document_variation

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	knowledgeDocument "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_document"
	knowledgeKnowledgebase "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_knowledgebase"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	rc "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_cache"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/tfexporter_state"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
)

// TestAccResourceKnowledgeDocumentVariationExportKeepsPublished reproduces the TS5362 failure.
//
// A variation is created with published = true. The exporter (and import) read it with `published`
// unset, after the variation list call has filled the variation cache. The read must still report the
// variation as published (it has a document version), otherwise the exported config says
// published = false and a later apply only saves a draft.
func TestAccResourceKnowledgeDocumentVariationExportKeepsPublished(t *testing.T) {
	var (
		variationResourceLabel = "test-variation-published-state"
		knowledgeBaseLabel     = "test-knowledgebase-published-state"
		knowledgeBaseName      = "Test-Terraform-Knowledge-Base" + uuid.NewString()
		knowledgeBaseDesc      = "test-knowledgebase-description"
		coreLanguage           = "en-US"
		knowledgeDocLabel      = "test-knowledge-document-published-state"
		title                  = "Terraform Knowledge Document"
		phrase                 = "Terraform Knowledge Document"
		bodyBlockType          = "Paragraph"
		contentBlockType       = "Text"
		imageUrl               = "https://example.com/image"
		hyperlink              = "https://example.com/hyperlink"
		videoUrl               = "https://example.com/video"
		listType               = "ListItem"
		marks                  = []string{"Bold"}
		name                   = "Terraform Test Knowledge Document Variation"
		priority               = 1
		contextId              = uuid.NewString()
		valueId                = uuid.NewString()
		textOld                = "old text"
		textNew                = "new text"
		properties             = map[string]string{
			"fSize":   "Large",
			"fType":   "Heading1",
			"tColor":  "#FFFFFF",
			"bgColor": "#000000",
			"align":   "Right",
			"indent":  "3.14",
		}
	)

	config := func(text string) string {
		return knowledgeKnowledgebase.GenerateKnowledgeKnowledgebaseResource(
			knowledgeBaseLabel, knowledgeBaseName, knowledgeBaseDesc, coreLanguage,
		) +
			generateKnowledgeDocumentBasic(knowledgeDocLabel, knowledgeBaseLabel, title, true, false, phrase, true) +
			generateKnowledgeDocumentVariation(
				variationResourceLabel, knowledgeBaseLabel, knowledgeDocLabel, true,
				bodyBlockType, contentBlockType, imageUrl, hyperlink, videoUrl, listType,
				text, marks, name, priority, contextId, valueId, properties,
			)
	}
	fullResource := ResourceType + "." + variationResourceLabel

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, nil),
		Steps: []resource.TestStep{
			{
				// Create published, then read the way the exporter does
				Config: config(textOld),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(fullResource, "published", "true"),
					testVariationReadsAsPublishedAfterListing(fullResource),
				),
			},
			{
				// Update published, the new text must be visible on a published read (the TS5362 assertion)
				Config: config(textNew),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(fullResource, "published", "true"),
					testPublishedVariationText(fullResource, textNew),
					testVariationReadsAsPublishedAfterListing(fullResource),
				),
			},
			{
				// Import reads with `published` unset
				ResourceName:      fullResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyKnowledgeDocumentVariationDestroyed,
	})
}

// testVariationReadsAsPublishedAfterListing mimics the exporter. The variation cache is only used while the
// exporter is active, so the check turns exporter mode on. It first runs the exporter's real sequence (list
// documents with includeDrafts, then list variations with the document state the list reported). It then
// forces each listing state, so the case where the cache holds the Draft copy is always covered. After each
// listing it reads the variation with `published` unset and expects the published variation.
func testVariationReadsAsPublishedAfterListing(resourcePath string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourcePath]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourcePath)
		}
		ids, err := parseResourceIDs(rs.Primary.ID)
		if err != nil {
			return err
		}

		ctx := context.Background()
		proxy := getVariationRequestProxy(platformclientv2.GetDefaultConfiguration())

		tfexporter_state.ActivateExporterState()
		defer func() {
			rc.DeleteCacheItem(proxy.variationCache, ids.knowledgeDocumentVariationID)
			tfexporter_state.ResetExporterStateForTests()
		}()

		exporterState := documentStateFromExporterList(ctx, ids)

		for _, listState := range []string{exporterState, "", "Published", "Draft"} {
			rc.DeleteCacheItem(proxy.variationCache, ids.knowledgeDocumentVariationID)
			// The list call can legitimately fail (e.g. 404 when no draft exists). The cache is only
			// filled on success, so ignore the error and continue.
			_, _, _ = proxy.getAllVariations(ctx, ids.knowledgeBaseID, ids.knowledgeDocumentID, listState, nil)

			variation, _, readErr := proxy.getVariationRequestByIdAndState(ctx, ids, "")
			if readErr != nil {
				return fmt.Errorf("reading variation after listing with state %q: %v", listState, readErr)
			}
			if variation.DocumentVersion == nil || variation.DocumentVersion.Id == nil || *variation.DocumentVersion.Id == "" {
				return fmt.Errorf("variation %s read as a draft (no document version) after listing with state %q, an export would write published = false", ids.knowledgeDocumentVariationID, listState)
			}
		}
		return nil
	}
}

// documentStateFromExporterList returns the state the exporter would use for this document, taken from the
// same document list call the exporter makes. Returns "" if the document is not found or has no valid state.
func documentStateFromExporterList(ctx context.Context, ids *resourceIDs) string {
	docProxy := knowledgeDocument.GetKnowledgeDocumentProxy(platformclientv2.GetDefaultConfiguration())
	docs, _, err := docProxy.GetAllKnowledgeDocumentEntities(ctx, &platformclientv2.Knowledgebase{Id: &ids.knowledgeBaseID})
	if err != nil || docs == nil {
		return ""
	}
	for _, doc := range *docs {
		if doc.Id != nil && *doc.Id == ids.knowledgeDocumentID && doc.State != nil {
			if strings.EqualFold(*doc.State, "Published") || strings.EqualFold(*doc.State, "Draft") {
				return *doc.State
			}
		}
	}
	return ""
}

// testPublishedVariationText reads the Published variation straight from the API and checks the text.
func testPublishedVariationText(resourcePath, expectedText string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourcePath]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourcePath)
		}
		ids, err := parseResourceIDs(rs.Primary.ID)
		if err != nil {
			return err
		}

		knowledgeAPI := platformclientv2.NewKnowledgeApi()
		retryErr := util.WithRetries(context.Background(), 60*time.Second, func() *retry.RetryError {
			variation, _, getErr := knowledgeAPI.GetKnowledgeKnowledgebaseDocumentVariation(
				ids.knowledgeDocumentVariationID, ids.knowledgeDocumentID, ids.knowledgeBaseID, "Published", nil)
			if getErr != nil {
				return retry.RetryableError(getErr)
			}
			text := publishedParagraphText(variation)
			if text != expectedText {
				return retry.RetryableError(fmt.Errorf("published variation text is %q, expected %q", text, expectedText))
			}
			return nil
		})
		if retryErr != nil {
			return fmt.Errorf("%v", retryErr)
		}
		return nil
	}
}

func publishedParagraphText(v *platformclientv2.Documentvariationresponse) string {
	if v == nil || v.Body == nil || v.Body.Blocks == nil || len(*v.Body.Blocks) == 0 {
		return ""
	}
	paragraph := (*v.Body.Blocks)[0].Paragraph
	if paragraph == nil || paragraph.Blocks == nil || len(*paragraph.Blocks) == 0 {
		return ""
	}
	text := (*paragraph.Blocks)[0].Text
	if text == nil || text.Text == nil {
		return ""
	}
	return *text.Text
}
