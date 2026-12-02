package idp_purecloud

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/stretchr/testify/assert"
)

// rawConfigObject builds the cty value the SDK would hand the provider for a configuration in which only the
// given attributes are set. Attributes left out are null, i.e. unconfigured.
func rawConfigObject(attrs map[string]cty.Value) cty.Value {
	full := map[string]cty.Value{
		"id":                               cty.NullVal(cty.String),
		"disabled":                         cty.NullVal(cty.Bool),
		"native_login_exceptions_enabled":  cty.NullVal(cty.Bool),
		"native_login_exception_group_ids": cty.NullVal(cty.Set(cty.String)),
	}
	for k, v := range attrs {
		full[k] = v
	}
	return cty.ObjectVal(full)
}

func stringSet(values ...string) cty.Value {
	if len(values) == 0 {
		return cty.SetValEmpty(cty.String)
	}
	elements := make([]cty.Value, len(values))
	for i, v := range values {
		elements[i] = cty.StringVal(v)
	}
	return cty.SetVal(elements)
}

func resourceDataWithConfig(t *testing.T, rawConfig cty.Value) *schema.ResourceData {
	d, err := schema.InternalMap(ResourceIdpPurecloud().Schema).Data(&terraform.InstanceState{
		ID:        resourceId,
		RawConfig: rawConfig,
	}, nil)
	if err != nil {
		t.Fatalf("failed to construct ResourceData: %v", err)
	}
	return d
}

func testMeta() *provider.ProviderMeta {
	return &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}
}

func TestUnitBuildIdpPurecloudRequestKeepsUnconfiguredFlags(t *testing.T) {
	current := &platformclientv2.Purecloud{
		Disabled:                     platformclientv2.Bool(true),
		NativeLoginExceptionsEnabled: platformclientv2.Bool(true),
		NativeLoginExceptionGroupIds: &[]string{uuid.NewString()},
	}

	request := buildIdpPurecloudRequest(rawConfigObject(nil), current)

	assert.Equal(t, true, *request.Disabled)
	assert.Equal(t, true, *request.NativeLoginExceptionsEnabled)
	assert.Nil(t, request.NativeLoginExceptionGroupIds, "unconfigured groups are left out so the API keeps the stored list")
}

func TestUnitBuildIdpPurecloudRequestSendsConfiguredValues(t *testing.T) {
	groupId := uuid.NewString()
	current := &platformclientv2.Purecloud{
		Disabled:                     platformclientv2.Bool(true),
		NativeLoginExceptionsEnabled: platformclientv2.Bool(true),
	}

	request := buildIdpPurecloudRequest(rawConfigObject(map[string]cty.Value{
		"disabled":                         cty.False,
		"native_login_exceptions_enabled":  cty.False,
		"native_login_exception_group_ids": stringSet(groupId),
	}), current)

	assert.Equal(t, false, *request.Disabled, "an explicit false must be sent")
	assert.Equal(t, false, *request.NativeLoginExceptionsEnabled, "an explicit false must be sent")
	if assert.NotNil(t, request.NativeLoginExceptionGroupIds) {
		assert.Equal(t, []string{groupId}, *request.NativeLoginExceptionGroupIds)
	}
}

func TestUnitBuildIdpPurecloudRequestSendsAnEmptyGroupList(t *testing.T) {
	request := buildIdpPurecloudRequest(rawConfigObject(map[string]cty.Value{
		"native_login_exception_group_ids": stringSet(),
	}), &platformclientv2.Purecloud{NativeLoginExceptionGroupIds: &[]string{uuid.NewString()}})

	if assert.NotNil(t, request.NativeLoginExceptionGroupIds, "an explicit empty list must be sent to clear the groups") {
		assert.Empty(t, *request.NativeLoginExceptionGroupIds)
	}
}

func TestUnitBuildIdpPurecloudRequestIgnoresUnknownAndMissingConfiguration(t *testing.T) {
	tests := []struct {
		name      string
		rawConfig cty.Value
	}{
		{name: "no configuration", rawConfig: cty.NilVal},
		{name: "null configuration", rawConfig: cty.NullVal(rawConfigObject(nil).Type())},
		{name: "unknown values", rawConfig: rawConfigObject(map[string]cty.Value{
			"disabled":                         cty.UnknownVal(cty.Bool),
			"native_login_exception_group_ids": cty.SetVal([]cty.Value{cty.UnknownVal(cty.String)}),
		})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := buildIdpPurecloudRequest(tt.rawConfig, nil)

			assert.Nil(t, request.Disabled)
			assert.Nil(t, request.NativeLoginExceptionsEnabled)
			assert.Nil(t, request.NativeLoginExceptionGroupIds)
		})
	}
}

func TestUnitResourceIdpPurecloudRead(t *testing.T) {
	groupId := uuid.NewString()
	internalProxy = &idpPurecloudProxy{
		getIdpPurecloudAttr: func(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.Purecloud, *platformclientv2.APIResponse, error) {
			return &platformclientv2.Purecloud{
				Disabled:                     platformclientv2.Bool(true),
				NativeLoginExceptionsEnabled: platformclientv2.Bool(true),
				NativeLoginExceptionGroupIds: &[]string{groupId},
			}, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
		},
	}
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceIdpPurecloud().Schema, map[string]interface{}{})
	d.SetId(resourceId)

	diag := readIdpPurecloud(context.Background(), d, testMeta())
	assert.False(t, diag.HasError(), "%v", diag)
	assert.Equal(t, true, d.Get("disabled"))
	assert.Equal(t, true, d.Get("native_login_exceptions_enabled"))
	assert.Equal(t, []interface{}{groupId}, d.Get("native_login_exception_group_ids").(*schema.Set).List())
}

func TestUnitResourceIdpPurecloudReadWithoutExceptionFields(t *testing.T) {
	// With the SSO-only exceptions toggle off, the API leaves the exception fields out of the response.
	internalProxy = &idpPurecloudProxy{
		getIdpPurecloudAttr: func(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.Purecloud, *platformclientv2.APIResponse, error) {
			return &platformclientv2.Purecloud{Disabled: platformclientv2.Bool(false)}, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
		},
	}
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceIdpPurecloud().Schema, map[string]interface{}{})
	d.SetId(resourceId)

	diag := readIdpPurecloud(context.Background(), d, testMeta())
	assert.False(t, diag.HasError(), "%v", diag)
	assert.Equal(t, false, d.Get("disabled"))
	assert.Equal(t, false, d.Get("native_login_exceptions_enabled"))
	assert.Equal(t, 0, d.Get("native_login_exception_group_ids").(*schema.Set).Len())
}

func TestUnitResourceIdpPurecloudUpdateReadsTheProviderBack(t *testing.T) {
	groupId := uuid.NewString()
	stored := &platformclientv2.Purecloud{
		Disabled:                     platformclientv2.Bool(false),
		NativeLoginExceptionsEnabled: platformclientv2.Bool(false),
	}
	var sent *platformclientv2.Purecloud

	internalProxy = &idpPurecloudProxy{
		getIdpPurecloudAttr: func(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.Purecloud, *platformclientv2.APIResponse, error) {
			return stored, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
		},
		updateIdpPurecloudAttr: func(ctx context.Context, p *idpPurecloudProxy, purecloud *platformclientv2.Purecloud) (*platformclientv2.APIResponse, error) {
			sent = purecloud
			stored = &platformclientv2.Purecloud{
				Disabled:                     purecloud.Disabled,
				NativeLoginExceptionsEnabled: purecloud.NativeLoginExceptionsEnabled,
				NativeLoginExceptionGroupIds: purecloud.NativeLoginExceptionGroupIds,
			}
			return &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
		},
	}
	defer func() { internalProxy = nil }()

	d := resourceDataWithConfig(t, rawConfigObject(map[string]cty.Value{
		"disabled":                         cty.True,
		"native_login_exceptions_enabled":  cty.True,
		"native_login_exception_group_ids": stringSet(groupId),
	}))

	diag := createIdpPurecloud(context.Background(), d, testMeta())
	assert.False(t, diag.HasError(), "%v", diag)
	assert.Equal(t, resourceId, d.Id())

	if assert.NotNil(t, sent) {
		assert.Equal(t, true, *sent.Disabled)
		assert.Equal(t, true, *sent.NativeLoginExceptionsEnabled)
		assert.Equal(t, []string{groupId}, *sent.NativeLoginExceptionGroupIds)
	}
	assert.Equal(t, true, d.Get("disabled"))
	assert.Equal(t, true, d.Get("native_login_exceptions_enabled"))
	assert.Equal(t, []interface{}{groupId}, d.Get("native_login_exception_group_ids").(*schema.Set).List())
}

func TestUnitResourceIdpPurecloudDeleteWaitsForTheDefaultProvider(t *testing.T) {
	deleted := false
	internalProxy = &idpPurecloudProxy{
		deleteIdpPurecloudAttr: func(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.APIResponse, error) {
			deleted = true
			return &platformclientv2.APIResponse{StatusCode: http.StatusNoContent}, nil
		},
		getIdpPurecloudAttr: func(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.Purecloud, *platformclientv2.APIResponse, error) {
			return &platformclientv2.Purecloud{Disabled: platformclientv2.Bool(false)}, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
		},
	}
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceIdpPurecloud().Schema, map[string]interface{}{})
	d.SetId(resourceId)

	diag := deleteIdpPurecloud(context.Background(), d, testMeta())
	assert.False(t, diag.HasError(), "%v", diag)
	assert.True(t, deleted)
}

func TestUnitResourceIdpPurecloudGroupIdValidation(t *testing.T) {
	groupIds := ResourceIdpPurecloud().Schema["native_login_exception_group_ids"]

	assert.Equal(t, maxNativeLoginExceptionGroups, groupIds.MaxItems)

	validate := groupIds.Elem.(*schema.Schema).ValidateFunc
	_, errs := validate(uuid.NewString(), "native_login_exception_group_ids")
	assert.Empty(t, errs)
	_, errs = validate("not-a-uuid", "native_login_exception_group_ids")
	assert.NotEmpty(t, errs)
}

func TestUnitIdpPurecloudExporter(t *testing.T) {
	exporter := IdpPurecloudExporter()

	assert.True(t, exporter.IsSingleton)
	assert.Equal(t, ResourceType, exporter.ExportId)
	if assert.Contains(t, exporter.RefAttrs, "native_login_exception_group_ids") {
		assert.Equal(t, "genesyscloud_group", exporter.RefAttrs["native_login_exception_group_ids"].RefType)
	}
}
