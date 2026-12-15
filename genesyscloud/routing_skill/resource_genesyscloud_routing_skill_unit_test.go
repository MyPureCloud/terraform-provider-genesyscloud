package routing_skill

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v205/platformclientv2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// updateRoutingSkillWithDivision runs updateRoutingSkill against a mocked proxy and returns the
// request body the proxy was handed.
func updateRoutingSkillWithDivision(t *testing.T, divisionId string) *platformclientv2.Updateskilldivisionrequest {
	t.Helper()

	tId := uuid.NewString()
	tName := "unit test routing skill"

	var capturedRequest *platformclientv2.Updateskilldivisionrequest
	skillProxy := &routingSkillProxy{}
	skillProxy.updateRoutingSkillAttr = func(ctx context.Context, p *routingSkillProxy, skillId string, routingSkill *platformclientv2.Updateskilldivisionrequest) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
		assert.Equal(t, tId, skillId)
		capturedRequest = routingSkill
		return &platformclientv2.Routingskill{
			Id:   platformclientv2.String(tId),
			Name: platformclientv2.String(tName),
		}, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}
	skillProxy.getRoutingSkillByIdAttr = func(ctx context.Context, p *routingSkillProxy, id string) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
		return &platformclientv2.Routingskill{
			Id:   platformclientv2.String(tId),
			Name: platformclientv2.String(tName),
		}, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}

	internalProxy = skillProxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceRoutingSkill().Schema, map[string]interface{}{
		"name":        tName,
		"division_id": divisionId,
	})
	d.SetId(tId)

	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}
	diagErr := updateRoutingSkill(context.Background(), d, gcloud)
	require.False(t, diagErr.HasError(), "update should not error: %v", diagErr)

	require.NotNil(t, capturedRequest, "proxy update should have been called")
	return capturedRequest
}

// marshalledKeys returns the top level JSON keys of the serialized request body.
func marshalledKeys(t *testing.T, request *platformclientv2.Updateskilldivisionrequest) map[string]interface{} {
	t.Helper()

	body, err := json.Marshal(request)
	require.NoError(t, err)

	var decoded map[string]interface{}
	require.NoError(t, json.Unmarshal(body, &decoded))
	return decoded
}

// An empty division must be omitted from the PATCH body. The API rejects {"divisionId": ""}
// with 400 "Invalid division id provided", and createRoutingSkill already skips it.
func TestUnitResourceRoutingSkillUpdateOmitsEmptyDivisionId(t *testing.T) {
	request := updateRoutingSkillWithDivision(t, "")

	assert.Nil(t, request.DivisionId, "divisionId should not be set when the division is empty")

	body := marshalledKeys(t, request)
	_, present := body["divisionId"]
	assert.False(t, present, "divisionId should be absent from the request body, got %v", body)
}

// A division that is set must still be sent, otherwise the update is a no-op.
func TestUnitResourceRoutingSkillUpdateSendsDivisionId(t *testing.T) {
	divisionId := uuid.NewString()
	request := updateRoutingSkillWithDivision(t, divisionId)

	require.NotNil(t, request.DivisionId)
	assert.Equal(t, divisionId, *request.DivisionId)

	body := marshalledKeys(t, request)
	assert.Equal(t, divisionId, body["divisionId"])
}

// createRoutingSkill is the behaviour the update path is being aligned with; pin it so the two
// cannot drift apart again.
func TestUnitResourceRoutingSkillCreateOmitsEmptyDivisionId(t *testing.T) {
	tId := uuid.NewString()
	tName := "unit test routing skill"

	var capturedRequest *platformclientv2.Createroutingskill
	skillProxy := &routingSkillProxy{}
	skillProxy.createRoutingSkillAttr = func(ctx context.Context, p *routingSkillProxy, routingSkill *platformclientv2.Createroutingskill) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
		capturedRequest = routingSkill
		return &platformclientv2.Routingskill{
			Id:   platformclientv2.String(tId),
			Name: platformclientv2.String(tName),
		}, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}
	skillProxy.getRoutingSkillByIdAttr = func(ctx context.Context, p *routingSkillProxy, id string) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
		return &platformclientv2.Routingskill{
			Id:   platformclientv2.String(tId),
			Name: platformclientv2.String(tName),
		}, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}

	internalProxy = skillProxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceRoutingSkill().Schema, map[string]interface{}{
		"name":        tName,
		"division_id": "",
	})

	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}
	diagErr := createRoutingSkill(context.Background(), d, gcloud)
	require.False(t, diagErr.HasError(), "create should not error: %v", diagErr)

	require.NotNil(t, capturedRequest, "proxy create should have been called")
	assert.Nil(t, capturedRequest.DivisionId, "divisionId should not be set when the division is empty")
}
