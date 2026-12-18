package tfexporter

import (
	"testing"

	idpPurecloud "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_purecloud"
)

func TestUnitIdpPurecloudExporterRegistered(t *testing.T) {
	if resourceExporters[idpPurecloud.ResourceType] == nil {
		t.Fatalf("no exporter registered for %s", idpPurecloud.ResourceType)
	}
	if providerResources[idpPurecloud.ResourceType] == nil {
		t.Fatalf("no resource registered for %s", idpPurecloud.ResourceType)
	}
	exporter := idpPurecloud.IdpPurecloudExporter()
	if !exporter.IsSingleton {
		t.Fatal("idp purecloud exporter must be a singleton")
	}
	if ref := exporter.RefAttrs["native_login_exception_group_ids"]; ref == nil || ref.RefType != "genesyscloud_group" {
		t.Errorf("native_login_exception_group_ids must reference genesyscloud_group, got %+v", ref)
	}
}
