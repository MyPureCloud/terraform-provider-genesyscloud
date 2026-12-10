package routing_queue

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	architectFlow "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_flow"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
)

func TestRoutingQueueExporter_InactivityTimeoutFlowIdIsRefAttr(t *testing.T) {
	exporter := RoutingQueueExporter()
	if exporter == nil || exporter.RefAttrs == nil {
		t.Fatalf("expected exporter RefAttrs to be defined")
	}

	key := "media_settings_message.inactivity_timeout_settings.flow_id"
	settings, ok := exporter.RefAttrs[key]
	if !ok || settings == nil {
		t.Fatalf("expected RefAttrs to include %q", key)
	}
	if settings.RefType != architectFlow.ResourceType {
		t.Fatalf("expected %q RefType %q, got %q", key, architectFlow.ResourceType, settings.RefType)
	}
}

// TestUnitRoutingQueueExporterResetsScriptCachePerExport verifies that the default_script_ids script
// lookups are cached within one export run but not across runs: the queue exporter resets the cache
// whenever an export starts listing queues, by either listing function (DEVTOOLING-1890 review).
func TestUnitRoutingQueueExporterResetsScriptCachePerExport(t *testing.T) {
	scriptId := uuid.NewString()
	var mu sync.Mutex
	lookups := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/scripts/published/"+scriptId {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		lookups++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + scriptId + `","name":"Example script"}`))
	}))
	defer srv.Close()

	cfg := platformclientv2.NewConfiguration()
	cfg.BasePath = srv.URL
	cfg.AccessToken = "test-token"

	exporter := RoutingQueueExporter()
	resolver := exporter.CustomAttributeResolver["default_script_ids"].ResolverWithClientConfigFunc
	if resolver == nil {
		t.Fatalf("expected a default_script_ids resolver with client config")
	}
	resolveQueue := func() {
		t.Helper()
		configMap := map[string]interface{}{"default_script_ids": map[string]interface{}{"CALL": scriptId}}
		if err := resolver(configMap, nil, cfg); err != nil {
			t.Fatalf("unexpected error from resolver: %v", err)
		}
		if got := configMap["default_script_ids"].(map[string]interface{})["CALL"]; got != scriptId {
			t.Fatalf("expected published script to be kept, got %#v", got)
		}
	}
	lookupCount := func() int {
		mu.Lock()
		defer mu.Unlock()
		return lookups
	}

	// One export run: two queues share the script, so it is looked up once.
	resolveQueue()
	resolveQueue()
	if got := lookupCount(); got != 1 {
		t.Fatalf("expected 1 lookup within one export run, got %d", got)
	}

	// A new export run that lists queues by ID (empty list, so no queue API calls) resets the cache.
	_, _ = exporter.GetResourcesByIdsFunc(context.Background(), nil)
	resolveQueue()
	if got := lookupCount(); got != 2 {
		t.Fatalf("expected a new lookup after GetResourcesByIdsFunc, got %d lookups", got)
	}

}

// TestUnitResetScriptCacheOnList verifies both wrapped listing functions reset the script cache before
// listing and pass the original result through. GetResourcesFunc needs a client pool, so it is tested
// here with stub listing functions instead of through RoutingQueueExporter.
func TestUnitResetScriptCacheOnList(t *testing.T) {
	scriptId := uuid.NewString()
	lookups := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lookups++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + scriptId + `"}`))
	}))
	defer srv.Close()
	cfg := platformclientv2.NewConfiguration()
	cfg.BasePath = srv.URL
	cfg.AccessToken = "test-token"

	cache := resourceExporter.NewScriptPublishedCache()
	resolver := resourceExporter.RemoveUnresolvedScriptGuidsResolver(cache)
	resolveQueue := func() {
		t.Helper()
		configMap := map[string]interface{}{"default_script_ids": map[string]interface{}{"CALL": scriptId}}
		if err := resolver(configMap, nil, cfg); err != nil {
			t.Fatalf("unexpected error from resolver: %v", err)
		}
	}

	all := resourceExporter.ResourceIDMetaMap{"q1": {BlockLabel: "queue_1"}}
	byIds := resourceExporter.ResourceIDMetaMap{"q2": {BlockLabel: "queue_2"}}
	getAll, getByIds := resetScriptCacheOnList(cache,
		func(context.Context) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) { return all, nil },
		func(context.Context, []string) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
			return byIds, nil
		},
	)

	resolveQueue()
	resolveQueue()
	if lookups != 1 {
		t.Fatalf("expected 1 lookup before any reset, got %d", lookups)
	}

	got, _ := getAll(context.Background())
	if len(got) != 1 || got["q1"] == nil {
		t.Fatalf("expected GetResourcesFunc result to pass through, got %#v", got)
	}
	resolveQueue()
	if lookups != 2 {
		t.Fatalf("expected a new lookup after GetResourcesFunc, got %d lookups", lookups)
	}

	got, _ = getByIds(context.Background(), []string{"q2"})
	if len(got) != 1 || got["q2"] == nil {
		t.Fatalf("expected GetResourcesByIdsFunc result to pass through, got %#v", got)
	}
	resolveQueue()
	if lookups != 3 {
		t.Fatalf("expected a new lookup after GetResourcesByIdsFunc, got %d lookups", lookups)
	}
}
