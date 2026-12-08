package integration_action

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
)

const (
	tUpdateActionId     = "custom_-_11111111-2222-3333-4444-555555555555"
	tUpdateIntegration  = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	tUpdateDraftVersion = 7
	tUpdateZipId        = "zip-2"
	tCollectionDraftId  = "custom_-_99999999-9999-9999-9999-999999999999"
)

// fakeIntegrationsAPI serves the Genesys Cloud API calls made while updating a function data action
// and records every request, so tests can check which endpoints were called and with which id.
type fakeIntegrationsAPI struct {
	t              *testing.T
	mu             sync.Mutex
	requests       []string
	bodies         map[string]map[string]any
	createDraftErr int  // when set, POST .../{id}/draft returns this status
	noDraftVersion bool // when set, GET .../{id}/draft returns a draft without a version
	config         *platformclientv2.Configuration
}

func newFakeIntegrationsAPI(t *testing.T) *fakeIntegrationsAPI {
	t.Helper()
	f := &fakeIntegrationsAPI{t: t, bodies: make(map[string]map[string]any)}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	f.config = platformclientv2.NewConfiguration()
	f.config.BasePath = srv.URL
	f.config.AccessToken = "test-token"
	return f
}

func (f *fakeIntegrationsAPI) serve(w http.ResponseWriter, r *http.Request) {
	key := r.Method + " " + r.URL.Path
	raw, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.requests = append(f.requests, key)
	if len(raw) > 0 {
		body := map[string]any{}
		if err := json.Unmarshal(raw, &body); err == nil {
			f.bodies[key] = body
		}
	}
	createDraftErr, noDraftVersion := f.createDraftErr, f.noDraftVersion
	f.mu.Unlock()

	base := "/api/v2/integrations/actions/"
	action := base + tUpdateActionId
	write := func(code int, body string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}
	function := `{"function":{"description":"d","handler":"index.handler","runtime":"nodejs22.x","timeoutSeconds":15,"zipId":"` + tUpdateZipId + `"}}`

	switch {
	case key == "POST "+base+"drafts":
		// Collection endpoint: mints a new action id. The update must never call it.
		write(http.StatusOK, `{"id":"`+tCollectionDraftId+`","version":1}`)
	case key == "POST "+action+"/draft":
		if createDraftErr != 0 {
			write(createDraftErr, `{"status":`+itoa(createDraftErr)+`,"message":"error"}`)
			return
		}
		write(http.StatusOK, `{"id":"`+tUpdateActionId+`","version":1}`)
	case key == "GET "+action+"/draft":
		if noDraftVersion {
			write(http.StatusOK, `{"id":"`+tUpdateActionId+`"}`)
			return
		}
		write(http.StatusOK, `{"id":"`+tUpdateActionId+`","version":`+itoa(tUpdateDraftVersion)+`}`)
	case key == "PATCH "+action+"/draft":
		write(http.StatusOK, `{"id":"`+tUpdateActionId+`","version":`+itoa(tUpdateDraftVersion+1)+`}`)
	case key == "GET "+action+"/draft/function", key == "GET "+action+"/function":
		write(http.StatusOK, function)
	case key == "PUT "+action+"/draft/function":
		write(http.StatusOK, function)
	case key == "POST "+action+"/draft/publish":
		write(http.StatusOK, `{"id":"`+tUpdateActionId+`"}`)
	case key == "GET "+action:
		write(http.StatusOK, `{"id":"`+tUpdateActionId+`","name":"Function action","category":"Function","integrationId":"`+tUpdateIntegration+`","secure":false,
			"config":{"timeoutSeconds":10,"request":{"requestUrlTemplate":"`+tUpdateActionId+`","requestType":"POST","headers":{}},"response":{"translationMap":{}}}}`)
	case strings.HasPrefix(key, "GET "+action+"/templates/"):
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("${input.rawRequest}"))
	default:
		f.t.Errorf("unexpected request %s", key)
		write(http.StatusBadRequest, `{"message":"unexpected request"}`)
	}
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

func (f *fakeIntegrationsAPI) calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.requests...)
}

func (f *fakeIntegrationsAPI) body(key string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies[key]
}

// functionActionConfig builds the raw resource config for a function data action.
func functionActionConfig(name, zipPath string) map[string]interface{} {
	return map[string]interface{}{
		"name":                   name,
		"category":               "Function",
		"integration_id":         tUpdateIntegration,
		"secure":                 false,
		"config_timeout_seconds": 10,
		"contract_input":         `{"type":"object","properties":{}}`,
		"contract_output":        `{"type":"object","properties":{}}`,
		"config_request": []interface{}{map[string]interface{}{
			"request_type":     "POST",
			"request_template": "${input.rawRequest}",
		}},
		"config_response": []interface{}{map[string]interface{}{
			"success_template": "${rawResult}",
		}},
		"function_config": []interface{}{map[string]interface{}{
			"description":     "d",
			"handler":         "index.handler",
			"runtime":         "nodejs22.x",
			"timeout_seconds": 15,
			"file_path":       zipPath,
		}},
	}
}

// updateResourceData returns ResourceData for an existing action (state from oldRaw) being updated to
// newRaw, so d.HasChange reports only the attributes that differ between the two.
func updateResourceData(t *testing.T, oldRaw, newRaw map[string]interface{}) *schema.ResourceData {
	t.Helper()
	sm := schema.InternalMap(ResourceIntegrationAction().Schema)
	old := schema.TestResourceDataRaw(t, ResourceIntegrationAction().Schema, oldRaw)
	old.SetId(tUpdateActionId)
	state := old.State()
	diff, err := sm.Diff(context.Background(), state, terraform.NewResourceConfigRaw(newRaw), nil, nil, true)
	if err != nil {
		t.Fatalf("failed to build diff: %v", err)
	}
	d, err := sm.Data(state, diff)
	if err != nil {
		t.Fatalf("failed to build resource data: %v", err)
	}
	return d
}

// TestUnitUpdateFunctionDataActionDraftPreservesActionId is a regression test for DEVTOOLING-1886 /
// GitHub #2638. It runs the real updateFunctionDataActionDraft, with the real proxy, against a fake
// Genesys Cloud API, and checks that updating the zip (and optionally the name) keeps the action id:
//   - the draft is created from the existing action (POST .../actions/{id}/draft); the collection
//     endpoint (POST .../actions/drafts), which mints a new action id, is never called,
//   - d.Id() is unchanged, and upload, function update and publish all use the same id,
//   - the draft PATCH runs only when name/category/config changed, with the draft's current version,
//   - publish uses the draft's current version.
//
// Only the zip upload is stubbed: it uses a presigned S3 URL rather than the Genesys Cloud API.
func TestUnitUpdateFunctionDataActionDraftPreservesActionId(t *testing.T) {
	zipV1, _ := createTempTestZipFile(t, "function_v1.zip")
	zipV2, _ := createTempTestZipFile(t, "function_v2.zip")

	tests := []struct {
		name      string
		newName   string
		wantPatch bool
	}{
		{name: "zip changed only", newName: "Function action", wantPatch: false},
		{name: "zip and name changed", newName: "Function action renamed", wantPatch: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeIntegrationsAPI(t)
			proxy := newIntegrationActionsProxy(api.config)
			var uploadedFor, uploadedPath string
			proxy.uploadIntegrationActionDraftFunctionAttr = func(_ context.Context, _ *integrationActionsProxy, actionId string, filePath string) (*platformclientv2.APIResponse, error) {
				uploadedFor, uploadedPath = actionId, filePath
				return &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
			}
			internalProxy = proxy
			t.Cleanup(func() { internalProxy = nil })

			d := updateResourceData(t,
				functionActionConfig("Function action", zipV1),
				functionActionConfig(tc.newName, zipV2))
			meta := &provider.ProviderMeta{ClientConfig: api.config}

			diags := updateFunctionDataActionDraft(context.Background(), d, meta, proxy)
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}

			calls := api.calls()
			base := "/api/v2/integrations/actions/"
			has := func(key string) bool {
				for _, c := range calls {
					if c == key {
						return true
					}
				}
				return false
			}
			if has("POST " + base + "drafts") {
				t.Fatalf("update must not use the drafts collection endpoint (it mints a new action id); calls: %v", calls)
			}
			if !has("POST " + base + tUpdateActionId + "/draft") {
				t.Fatalf("expected the draft to be created from the existing action; calls: %v", calls)
			}
			if d.Id() != tUpdateActionId {
				t.Fatalf("expected action id %q to be preserved, got %q", tUpdateActionId, d.Id())
			}
			if uploadedFor != tUpdateActionId || uploadedPath != zipV2 {
				t.Fatalf("expected new zip %q uploaded to %q, got %q to %q", zipV2, tUpdateActionId, uploadedPath, uploadedFor)
			}
			for _, key := range []string{"PUT " + base + tUpdateActionId + "/draft/function", "POST " + base + tUpdateActionId + "/draft/publish"} {
				if !has(key) {
					t.Fatalf("expected %s; calls: %v", key, calls)
				}
			}
			// The zip itself is attached by the upload; the function update sends the function settings.
			if fn := api.body("PUT " + base + tUpdateActionId + "/draft/function"); fn == nil || fn["handler"] != "index.handler" || fn["runtime"] != "nodejs22.x" {
				t.Fatalf("expected function update with the configured handler and runtime, got %v", fn)
			}
			if pub := api.body("POST " + base + tUpdateActionId + "/draft/publish"); pub == nil || pub["version"] != float64(tUpdateDraftVersion) {
				t.Fatalf("expected publish with draft version %d, got %v", tUpdateDraftVersion, pub)
			}

			patchKey := "PATCH " + base + tUpdateActionId + "/draft"
			if has(patchKey) != tc.wantPatch {
				t.Fatalf("expected draft PATCH called=%v; calls: %v", tc.wantPatch, calls)
			}
			if tc.wantPatch {
				patch := api.body(patchKey)
				if patch["name"] != tc.newName || patch["version"] != float64(tUpdateDraftVersion) {
					t.Fatalf("expected PATCH with name %q and version %d, got %v", tc.newName, tUpdateDraftVersion, patch)
				}
			}
		})
	}
}

// TestUnitUpdateFunctionDataActionDraftCreateDraftFails verifies that a failed draft create stops the
// update with an error, before any zip is uploaded, and leaves the id unchanged.
func TestUnitUpdateFunctionDataActionDraftCreateDraftFails(t *testing.T) {
	zipV1, _ := createTempTestZipFile(t, "function_v1.zip")
	zipV2, _ := createTempTestZipFile(t, "function_v2.zip")

	api := newFakeIntegrationsAPI(t)
	api.createDraftErr = http.StatusNotFound
	proxy := newIntegrationActionsProxy(api.config)
	uploaded := false
	proxy.uploadIntegrationActionDraftFunctionAttr = func(context.Context, *integrationActionsProxy, string, string) (*platformclientv2.APIResponse, error) {
		uploaded = true
		return &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}
	internalProxy = proxy
	t.Cleanup(func() { internalProxy = nil })

	d := updateResourceData(t, functionActionConfig("Function action", zipV1), functionActionConfig("Function action", zipV2))
	diags := updateFunctionDataActionDraft(context.Background(), d, &provider.ProviderMeta{ClientConfig: api.config}, proxy)

	if !diags.HasError() {
		t.Fatal("expected an error when creating the draft fails")
	}
	if !strings.Contains(diags[0].Summary, "Failed to create draft for integration action") {
		t.Fatalf("unexpected error: %v", diags[0].Summary)
	}
	if uploaded {
		t.Fatal("zip must not be uploaded when the draft could not be created")
	}
	if d.Id() != tUpdateActionId {
		t.Fatalf("expected action id %q to be unchanged, got %q", tUpdateActionId, d.Id())
	}
}

// TestUnitUpdateFunctionDataActionDraftMissingVersion verifies that when the draft version cannot be
// read before publishing, the update returns an error instead of publishing with a stale version.
func TestUnitUpdateFunctionDataActionDraftMissingVersion(t *testing.T) {
	zipV1, _ := createTempTestZipFile(t, "function_v1.zip")
	zipV2, _ := createTempTestZipFile(t, "function_v2.zip")

	api := newFakeIntegrationsAPI(t)
	api.noDraftVersion = true
	proxy := newIntegrationActionsProxy(api.config)
	proxy.uploadIntegrationActionDraftFunctionAttr = func(context.Context, *integrationActionsProxy, string, string) (*platformclientv2.APIResponse, error) {
		return &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}
	internalProxy = proxy
	t.Cleanup(func() { internalProxy = nil })

	// Zip-only change, so the only draft read is the version read before publish.
	d := updateResourceData(t, functionActionConfig("Function action", zipV1), functionActionConfig("Function action", zipV2))
	diags := updateFunctionDataActionDraft(context.Background(), d, &provider.ProviderMeta{ClientConfig: api.config}, proxy)

	if !diags.HasError() {
		t.Fatal("expected an error when the draft version is missing")
	}
	if !strings.Contains(diags[0].Summary, "Failed to read draft version") {
		t.Fatalf("unexpected error: %v", diags[0].Summary)
	}
	for _, c := range api.calls() {
		if c == "POST /api/v2/integrations/actions/"+tUpdateActionId+"/draft/publish" {
			t.Fatal("must not publish when the draft version could not be read")
		}
	}
}
