package idp_purecloud

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/group"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
)

// TestAccResourceIdpPurecloud needs an org with the IAM-4943_sso_only_exceptions toggle enabled. It keeps
// disabled false: requiring single sign-on needs a working SSO provider in the org, and the exception
// settings can be managed without it.
func TestAccResourceIdpPurecloud(t *testing.T) {
	var (
		resourceLabel = "purecloud"
		resourcePath  = ResourceType + "." + resourceLabel
		group1Label   = "exception_group_1"
		group2Label   = "exception_group_2"
		groups        = group.GenerateBasicGroupResource(group1Label, "Terraform exception group 1 "+uuid.NewString()) +
			group.GenerateBasicGroupResource(group2Label, "Terraform exception group 2 "+uuid.NewString())
		group1Id = group.ResourceType + "." + group1Label + ".id"
		group2Id = group.ResourceType + "." + group2Label + ".id"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create with exceptions on and one group
				Config: groups + generateIdpPurecloudResource(resourceLabel, util.FalseValue, util.TrueValue, "["+group1Id+"]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "disabled", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "native_login_exceptions_enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "native_login_exception_group_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourcePath, "native_login_exception_group_ids.*", group.ResourceType+"."+group1Label, "id"),
				),
			},
			{
				// Turn exceptions off and add a group; the groups are kept
				Config: groups + generateIdpPurecloudResource(resourceLabel, util.FalseValue, util.FalseValue, "["+group1Id+", "+group2Id+"]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "native_login_exceptions_enabled", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "native_login_exception_group_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(resourcePath, "native_login_exception_group_ids.*", group.ResourceType+"."+group1Label, "id"),
					resource.TestCheckTypeSetElemAttrPair(resourcePath, "native_login_exception_group_ids.*", group.ResourceType+"."+group2Label, "id"),
				),
			},
			{
				// An empty list clears the groups
				Config: groups + generateIdpPurecloudResource(resourceLabel, util.FalseValue, util.FalseValue, "[]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "native_login_exception_group_ids.#", "0"),
				),
			},
			{
				// Import/Read
				ResourceName:      resourcePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyIdpPurecloudDestroyed,
	})
}

func generateIdpPurecloudResource(resourceLabel, disabled, exceptionsEnabled, groupIds string) string {
	return fmt.Sprintf(`resource "%s" "%s" {
	disabled                         = %s
	native_login_exceptions_enabled  = %s
	native_login_exception_group_ids = %s
}
`, ResourceType, resourceLabel, disabled, exceptionsEnabled, groupIds)
}

func testVerifyIdpPurecloudDestroyed(state *terraform.State) error {
	idpAPI := platformclientv2.NewIdentityProviderApi()
	for _, rs := range state.RootModule().Resources {
		if rs.Type != ResourceType {
			continue
		}

		purecloud, resp, err := idpAPI.GetIdentityprovidersPurecloud()
		if err != nil {
			if util.IsStatus404(resp) {
				continue
			}
			return fmt.Errorf("unexpected error: %s", err)
		}
		if purecloud.Disabled != nil && *purecloud.Disabled {
			return fmt.Errorf("Genesys Cloud login is still disabled after destroy")
		}
	}
	return nil
}
