package routing_queue_outbound_email_address

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	featureToggles "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/feature_toggles"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitResourceRoutingQueueOutboundEmailAddressUpdate(t *testing.T) {
	tQueueId := uuid.NewString()
	tDomainId := uuid.NewString()
	tRouteId := uuid.NewString()

	tId := tQueueId

	if !featureToggles.OEAToggleExists() {
		t.Skipf("Skipping because env variable %s is not set", featureToggles.OEAToggleName())
	}

	groupRoutingProxy := &routingQueueOutboundEmailAddressProxy{}
	groupRoutingProxy.updateRoutingQueueOutboundEmailAddressAttr = func(ctx context.Context, p *routingQueueOutboundEmailAddressProxy, queueId string, address *platformclientv2.Queueemailaddress) (*platformclientv2.Queueemailaddress, *platformclientv2.APIResponse, error) {
		assert.Equal(t, tDomainId, *address.Domain.Id)
		assert.Equal(t, tRouteId, *(*address.Route).Id)

		apiResponse := platformclientv2.APIResponse{StatusCode: http.StatusOK}
		return address, &apiResponse, nil
	}

	groupRoutingProxy.getRoutingQueueOutboundEmailAddressAttr = func(ctx context.Context, p *routingQueueOutboundEmailAddressProxy, queueId string) (*platformclientv2.Queueemailaddress, *platformclientv2.APIResponse, error) {
		apiResponse := platformclientv2.APIResponse{StatusCode: http.StatusOK}

		route := &platformclientv2.Inboundroute{
			Id: &tRouteId,
		}
		address := platformclientv2.Queueemailaddress{
			Domain: &platformclientv2.Domainentityref{Id: &tDomainId},
			Route:  &route,
		}

		return &address, &apiResponse, nil
	}

	internalProxy = groupRoutingProxy
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	//Grab our defined schema
	resourceSchema := ResourceRoutingQueueOutboundEmailAddress().Schema

	//Setup a map of values
	resourceDataMap := buildOutboundEmailAddressResourceMap(tQueueId, tDomainId, tRouteId)

	d := schema.TestResourceDataRaw(t, resourceSchema, resourceDataMap)
	d.SetId(tId)

	diag := updateRoutingQueueOutboundEmailAddress(ctx, d, gcloud)
	assert.Equal(t, false, diag.HasError(), diag)
	assert.Equal(t, tId, d.Id())
	assert.Equal(t, tQueueId, d.Get("queue_id").(string))
	assert.Equal(t, tRouteId, d.Get("route_id").(string))
	assert.Equal(t, tDomainId, d.Get("domain_id").(string))
}

func TestUnitResourceRoutingQueueOutboundEmailAddressRead(t *testing.T) {
	tQueueId := uuid.NewString()
	tDomainId := uuid.NewString()
	tRouteId := uuid.NewString()
	tId := tQueueId

	if !featureToggles.OEAToggleExists() {
		t.Skipf("Skipping because env variable %s is not set", featureToggles.OEAToggleName())
	}

	groupRoutingProxy := &routingQueueOutboundEmailAddressProxy{}

	groupRoutingProxy.getRoutingQueueOutboundEmailAddressAttr = func(ctx context.Context, p *routingQueueOutboundEmailAddressProxy, queueId string) (*platformclientv2.Queueemailaddress, *platformclientv2.APIResponse, error) {
		apiResponse := platformclientv2.APIResponse{StatusCode: http.StatusOK}

		route := &platformclientv2.Inboundroute{
			Id: &tRouteId,
		}
		address := platformclientv2.Queueemailaddress{
			Domain: &platformclientv2.Domainentityref{Id: &tDomainId},
			Route:  &route,
		}

		return &address, &apiResponse, nil
	}

	internalProxy = groupRoutingProxy
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	//Grab our defined schema
	resourceSchema := ResourceRoutingQueueOutboundEmailAddress().Schema

	//Setup a map of values
	resourceDataMap := buildOutboundEmailAddressResourceMap(tQueueId, tDomainId, tRouteId)

	d := schema.TestResourceDataRaw(t, resourceSchema, resourceDataMap)
	d.SetId(tId)

	diag := readRoutingQueueOutboundEmailAddress(ctx, d, gcloud)
	assert.Equal(t, false, diag.HasError(), diag)
	assert.Equal(t, tId, d.Id())
	assert.Equal(t, tQueueId, d.Get("queue_id").(string))
	assert.Equal(t, tDomainId, d.Get("domain_id").(string))
	assert.Equal(t, tRouteId, d.Get("route_id").(string))
}

// TestUnitResourceRoutingQueueOutboundEmailAddressDelete is a regression test for AS-5904.
// Delete must call removeRoutingQueueOutboundEmailAddress (which clears both the deprecated
// default and the all_outbound_email_addresses list), return an error if that fails, and then
// verify with the semantic isQueueEmailAddressEmpty check.
func TestUnitResourceRoutingQueueOutboundEmailAddressDelete(t *testing.T) {
	if !featureToggles.OEAToggleExists() {
		t.Skipf("Skipping because env variable %s is not set", featureToggles.OEAToggleName())
	}

	tQueueId := uuid.NewString()
	tDomainId := uuid.NewString()
	tRouteId := uuid.NewString()
	route := &platformclientv2.Inboundroute{Id: &tRouteId}
	populated := &platformclientv2.Queueemailaddress{
		Domain: &platformclientv2.Domainentityref{Id: &tDomainId},
		Route:  &route,
	}

	tests := []struct {
		name        string
		removeErr   error
		afterRemove *platformclientv2.Queueemailaddress // what the verify read returns
		wantErr     string
	}{
		{
			// An empty but non-nil address must count as removed (isQueueEmailAddressEmpty, not a nil check).
			name:        "address removed",
			afterRemove: &platformclientv2.Queueemailaddress{},
		},
		{
			name:      "remove fails",
			removeErr: fmt.Errorf("failed to remove outbound email address for routing queue %s", tQueueId),
			wantErr:   "failed to remove outbound email address from queue",
		},
		{
			name:        "address still exists after remove",
			afterRemove: populated,
			wantErr:     "outbound email address still exists for queue",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			removeCalled := false
			getCallCount := 0

			groupRoutingProxy := &routingQueueOutboundEmailAddressProxy{}

			// The pre-check read returns a populated address; the verify read returns tc.afterRemove.
			groupRoutingProxy.getRoutingQueueOutboundEmailAddressAttr = func(ctx context.Context, p *routingQueueOutboundEmailAddressProxy, queueId string) (*platformclientv2.Queueemailaddress, *platformclientv2.APIResponse, error) {
				getCallCount++
				apiResponse := &platformclientv2.APIResponse{StatusCode: http.StatusOK}
				if getCallCount == 1 {
					return populated, apiResponse, nil
				}
				return tc.afterRemove, apiResponse, nil
			}

			groupRoutingProxy.removeRoutingQueueOutboundEmailAddressAttr = func(ctx context.Context, p *routingQueueOutboundEmailAddressProxy, queueId string) (*platformclientv2.APIResponse, error) {
				removeCalled = true
				assert.Equal(t, tQueueId, queueId)
				if tc.removeErr != nil {
					return &platformclientv2.APIResponse{StatusCode: http.StatusBadRequest}, tc.removeErr
				}
				return &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
			}

			internalProxy = groupRoutingProxy
			defer func() { internalProxy = nil }()

			ctx := context.Background()
			gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

			resourceSchema := ResourceRoutingQueueOutboundEmailAddress().Schema
			resourceDataMap := buildOutboundEmailAddressResourceMap(tQueueId, tDomainId, tRouteId)
			d := schema.TestResourceDataRaw(t, resourceSchema, resourceDataMap)
			d.SetId(tQueueId)

			diags := deleteRoutingQueueOutboundEmailAddress(ctx, d, gcloud)
			assert.True(t, removeCalled, "expected removeRoutingQueueOutboundEmailAddress to be called")
			if tc.wantErr == "" {
				assert.False(t, diags.HasError(), diags)
				return
			}
			require.True(t, diags.HasError(), "expected an error")
			assert.Contains(t, diags[0].Summary, tc.wantErr)
		})
	}
}

// TestUnitRemoveRoutingQueueOutboundEmailAddressFn tests the real remove function against a mocked API (AS-5904).
// The API rejects the clear unless the PUT body drops the default outboundEmailAddress (it must be omitted, not
// sent as {}) and also sends an empty allOutboundEmailAddresses list. The rest of the queue must be sent unchanged.
func TestUnitRemoveRoutingQueueOutboundEmailAddressFn(t *testing.T) {
	const (
		queueId   = "queue-1"
		queueName = "Support Queue"
		address   = `{"domain":{"id":"domain-1"},"route":{"id":"route-1"}}`
	)

	tests := []struct {
		name      string
		getBody   string
		putStatus int
		wantErr   bool
		// wantEmailList is true when the GET has email media settings, so the PUT must send an empty list.
		wantEmailList bool
	}{
		{
			name: "queue with email media settings",
			getBody: `{"id":"` + queueId + `","name":"` + queueName + `","outboundEmailAddress":` + address + `,
				"mediaSettings":{"call":{"alertingTimeoutSeconds":8},"email":{"alertingTimeoutSeconds":300,"allOutboundEmailAddresses":[` + address + `]}}}`,
			putStatus:     http.StatusOK,
			wantEmailList: true,
		},
		{
			name: "queue without email media settings",
			getBody: `{"id":"` + queueId + `","name":"` + queueName + `","outboundEmailAddress":` + address + `,
				"mediaSettings":{"call":{"alertingTimeoutSeconds":8}}}`,
			putStatus: http.StatusOK,
		},
		{
			name: "PUT rejected by the API",
			getBody: `{"id":"` + queueId + `","name":"` + queueName + `","outboundEmailAddress":` + address + `,
				"mediaSettings":{"call":{"alertingTimeoutSeconds":8},"email":{"allOutboundEmailAddresses":[` + address + `]}}}`,
			putStatus:     http.StatusBadRequest,
			wantErr:       true,
			wantEmailList: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var putBody map[string]any
			putCalls := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path != "/api/v2/routing/queues/"+queueId {
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				switch r.Method {
				case http.MethodGet:
					_, _ = w.Write([]byte(tc.getBody))
				case http.MethodPut:
					putCalls++
					raw, _ := io.ReadAll(r.Body)
					require.NoError(t, json.Unmarshal(raw, &putBody))
					w.WriteHeader(tc.putStatus)
					if tc.putStatus != http.StatusOK {
						_, _ = w.Write([]byte(`{"message":"Default outbound email address missing from outbound email address list.","status":400}`))
						return
					}
					_, _ = w.Write([]byte(`{"id":"` + queueId + `","name":"` + queueName + `"}`))
				default:
					t.Errorf("unexpected method %s", r.Method)
				}
			}))
			defer srv.Close()

			cfg := platformclientv2.NewConfiguration()
			cfg.BasePath = srv.URL
			cfg.AccessToken = "test-token"
			proxy := &routingQueueOutboundEmailAddressProxy{routingApi: platformclientv2.NewRoutingApiWithConfig(cfg)}

			_, err := removeRoutingQueueOutboundEmailAddressFn(context.Background(), proxy, queueId)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, 1, putCalls, "expected exactly one PUT")
			assert.NotContains(t, putBody, "outboundEmailAddress", "the deprecated default must be omitted, not sent as {}")
			assert.Equal(t, queueName, putBody["name"], "the queue name must be sent, or the API returns 400")

			mediaSettings, ok := putBody["mediaSettings"].(map[string]any)
			require.True(t, ok, "mediaSettings must be sent")
			assert.Equal(t, map[string]any{"alertingTimeoutSeconds": float64(8)}, mediaSettings["call"], "other media settings must be kept")

			if !tc.wantEmailList {
				assert.NotContains(t, mediaSettings, "email")
				return
			}
			email, ok := mediaSettings["email"].(map[string]any)
			require.True(t, ok, "email media settings must be sent")
			list, ok := email["allOutboundEmailAddresses"]
			require.True(t, ok, "allOutboundEmailAddresses must be sent as an empty list, not omitted")
			assert.Equal(t, []any{}, list)
		})
	}
}

func buildOutboundEmailAddressResourceMap(queueId string, domainId string, routeId string) map[string]interface{} {
	resourceDataMap := map[string]interface{}{
		"queue_id":  queueId,
		"domain_id": domainId,
		"route_id":  routeId,
	}

	return resourceDataMap
}
