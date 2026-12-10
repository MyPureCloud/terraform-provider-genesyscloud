package resource_exporter

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"encoding/json"

	"github.com/google/uuid"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/mrmo"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/constants"
)

type customMemberGroupTest struct {
	MemberGroupID   string
	MemberGroupType string
	GroupName       string
	ExpectedRefType string
}

type propertyGroupTest struct {
	Skills               string
	SkillName            string
	ExporterResourceType string
	ExpectedResult       string
}

func TestUnitOmitUnresolvedGuidFromConfigMap(t *testing.T) {
	guid := uuid.NewString()
	configMap := map[string]interface{}{
		"contact_list_id": guid,
	}

	OmitUnresolvedGuidFromConfigMap(configMap, "contact_list_id")
	if _, ok := configMap["contact_list_id"]; ok {
		t.Fatal("expected unresolved GUID to be omitted from config map")
	}

	configMap = map[string]interface{}{
		"contact_list_id": "${genesyscloud_outbound_contact_list.example.id}",
	}
	OmitUnresolvedGuidFromConfigMap(configMap, "contact_list_id")
	if configMap["contact_list_id"] == nil {
		t.Fatal("expected resolved reference to be kept in config map")
	}
}

// TestUnitExporterCustomMemberGroup uses a table based approach to test the three different types of groups that can be resolved.
// We currently support SKILLGROUP and GROUP.  Team has not been implemented yet so the custom resolver should return keep the original id associated the config map.
func TestUnitExporterCustomMemberGroup(t *testing.T) {
	teamID := uuid.NewString()
	testResults := []*customMemberGroupTest{
		{MemberGroupID: uuid.NewString(), MemberGroupType: "SKILLGROUP", GroupName: "test_skill_group_name", ExpectedRefType: "genesyscloud_routing_skill_group"},
		{MemberGroupID: uuid.NewString(), MemberGroupType: "GROUP", GroupName: "test_group_name", ExpectedRefType: "genesyscloud_group"},
		{MemberGroupID: teamID, MemberGroupType: "TEAM", GroupName: "test_team_name", ExpectedRefType: "genesyscloud_team"},
	}

	for _, testResult := range testResults {
		configMap := make(map[string]interface{})

		//Make the config map object
		configMap["member_group_type"] = testResult.MemberGroupType
		configMap["member_group_id"] = testResult.MemberGroupID

		//Pre-Check to make sure the member_group_id has been set to the GUID I have at the start of the test
		if configMap["member_group_id"] != testResult.MemberGroupID {
			t.Errorf("The member_group_id set in the config map was %v,but  wanted %v", configMap["member_group_id"], testResult.MemberGroupID)
		}

		refType, err := MemberGroupsResolver(configMap)
		if err != nil {
			t.Errorf("Received an unexpected error while calling MemberGroupsResolver: %v", err)
		}

		if refType != testResult.ExpectedRefType {
			t.Errorf("Expected ref type %v but got %v", testResult.ExpectedRefType, refType)
		}
	}

}

func TestUnitExporterCustomMemberGroupMissingOrInvalidType(t *testing.T) {
	_, err := MemberGroupsResolver(map[string]interface{}{})
	if err == nil {
		t.Error("expected error for missing member_group_type")
	}

	_, err = MemberGroupsResolver(map[string]interface{}{"member_group_type": 123})
	if err == nil {
		t.Error("expected error for non-string member_group_type")
	}

	_, err = MemberGroupsResolver(map[string]interface{}{"member_group_type": "NOPE"})
	if err == nil {
		t.Error("expected error for unknown member_group_type")
	}
}

func TestUnitRuleSetPropertyGroup(t *testing.T) {

	uuid := uuid.NewString()

	jsonData, err := json.Marshal([]string{uuid})
	if err != nil {
		t.Errorf("Received an unexpected error converting json:  %v", err)
	}
	jsonString := string(jsonData)

	testResults := []*propertyGroupTest{
		{Skills: jsonString, SkillName: "test_skill_name", ExporterResourceType: "genesyscloud_routing_skill", ExpectedResult: "[\"${genesyscloud_routing_skill.test_skill_name.id}\"]"},
	}

	for _, testResult := range testResults {
		configMap := make(map[string]interface{})
		exporters := make(map[string]*ResourceExporter)

		//Make the config map object
		configMap["skills"] = testResult.Skills

		//Create an exporter
		skillSanitizedResourceMap := make(map[string]*ResourceMeta)
		skillSanitizedResourceMap[uuid] = &ResourceMeta{BlockLabel: testResult.SkillName}

		firstResourceExport := &ResourceExporter{
			SanitizedResourceMap: skillSanitizedResourceMap,
		}
		exporters[testResult.ExporterResourceType] = firstResourceExport

		//Pre-Check to make sure the member_group_id has been set to the GUID I have at the start of the test
		if configMap["skills"] != testResult.Skills {
			t.Errorf("The skills set in the config map was %v,but  wanted %v", configMap["skills"], testResult.Skills)
		}

		//Invoke the resolver
		err := RuleSetSkillPropertyResolver(configMap, exporters, testResult.ExporterResourceType)

		if err != nil {
			t.Errorf("Received an unexpected error while calling RuleSetSkillPropertyResolver:  %v", err)
		}

		if configMap["skills"].(string) != testResult.ExpectedResult {
			t.Errorf("The skills set in the config map was %v,but  wanted %v", configMap["skills"], testResult.ExpectedResult)
		}
	}

}

// TestUnitReplyEmailAddressSelfReferenceRouteExporterResolver verifies DEVTOOLING-1565: when a route
// self-references as its reply address, the export resolver must set self_reference_route=true and
// clear route_id and domain_id. Leaving domain_id in place conflicts with self_reference_route
// and causes terraform plan to fail.
func TestUnitReplyEmailAddressSelfReferenceRouteExporterResolver(t *testing.T) {
	resourceLabel := "example_email_route"
	configMap := map[string]interface{}{
		"domain_id": "${data.genesyscloud_routing_email_domain.example_email_domain.id}",
		"route_id":  fmt.Sprintf("${genesyscloud_routing_email_route.%s.id}", resourceLabel),
	}

	err := ReplyEmailAddressSelfReferenceRouteExporterResolver(configMap, nil, resourceLabel)
	if err != nil {
		t.Fatalf("unexpected error from resolver: %v", err)
	}

	selfReferenceRoute, ok := configMap["self_reference_route"].(bool)
	if !ok || !selfReferenceRoute {
		t.Fatalf("expected self_reference_route=true, got %#v", configMap["self_reference_route"])
	}

	if configMap["route_id"] != nil {
		t.Fatalf("expected route_id to be cleared, got %#v", configMap["route_id"])
	}

	if configMap["domain_id"] != nil {
		t.Fatalf("expected domain_id to be cleared, got %#v", configMap["domain_id"])
	}
}

// fakeScriptsAPI serves GET /api/v2/scripts/published/{id} with the status set for each id
// (200 if not listed) and counts the calls per id. Any other request fails the test.
type fakeScriptsAPI struct {
	mu     sync.Mutex
	status map[string]int
	calls  map[string]int
	config *platformclientv2.Configuration
}

func newFakeScriptsAPI(t *testing.T, status map[string]int) *fakeScriptsAPI {
	t.Helper()
	f := &fakeScriptsAPI{status: status, calls: make(map[string]int)}
	const prefix = "/api/v2/scripts/published/"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, prefix) {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, prefix)
		f.mu.Lock()
		f.calls[id]++
		code, ok := f.status[id]
		f.mu.Unlock()
		if !ok {
			code = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if code == http.StatusOK {
			_, _ = fmt.Fprintf(w, `{"id":%q,"name":"Example script"}`, id)
			return
		}
		_, _ = fmt.Fprintf(w, `{"status":%d,"message":"error"}`, code)
	}))
	t.Cleanup(srv.Close)

	f.config = platformclientv2.NewConfiguration()
	f.config.BasePath = srv.URL
	f.config.AccessToken = "test-token"
	return f
}

func (f *fakeScriptsAPI) callCount(id string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[id]
}

// TestUnitRemoveUnresolvedScriptGuidsResolver verifies default_script_ids cleanup on export, using the
// real script lookup against a fake scripts API:
//   - resolved ${...} references are kept, with no lookup,
//   - built-in default script ids are stripped, with no lookup,
//   - a published script (200) is KEPT (DEVTOOLING-1890 / #2639 -- no destructive drop),
//   - a deleted/unpublished script (404) is stripped,
//   - a script whose lookup fails (500) is KEPT,
//   - an inner map that becomes empty is removed entirely,
//   - unrelated top-level attributes are never touched.
func TestUnitRemoveUnresolvedScriptGuidsResolver(t *testing.T) {
	resolvedRef := "${genesyscloud_script.example.id}"
	genuineGuid := uuid.NewString()
	deletedGuid := uuid.NewString()
	flakyGuid := uuid.NewString()

	api := newFakeScriptsAPI(t, map[string]int{
		deletedGuid: http.StatusNotFound,
		flakyGuid:   http.StatusInternalServerError,
	})
	resolver := RemoveUnresolvedScriptGuidsResolver(NewScriptPublishedCache())

	configMap := map[string]interface{}{
		"default_script_ids": map[string]interface{}{
			"CHAT":     resolvedRef,
			"CALL":     genuineGuid,
			"EMAIL":    deletedGuid,
			"MESSAGE":  constants.DefaultInboundScriptID, // built-in default -> drop
			"CALLBACK": flakyGuid,
		},
	}
	if err := resolver(configMap, nil, api.config); err != nil {
		t.Fatalf("unexpected error from resolver: %v", err)
	}
	innerMap, ok := configMap["default_script_ids"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected default_script_ids to remain a map, got %#v", configMap["default_script_ids"])
	}
	if innerMap["CHAT"] != resolvedRef {
		t.Fatalf("expected resolved reference to be kept, got %#v", innerMap["CHAT"])
	}
	if innerMap["CALL"] != genuineGuid {
		t.Fatalf("expected genuine published script GUID to be kept, got %#v", innerMap["CALL"])
	}
	if _, exists := innerMap["EMAIL"]; exists {
		t.Fatalf("expected deleted/unpublished script GUID to be stripped, got %#v", innerMap["EMAIL"])
	}
	if _, exists := innerMap["MESSAGE"]; exists {
		t.Fatalf("expected built-in default script id to be stripped, got %#v", innerMap["MESSAGE"])
	}
	if innerMap["CALLBACK"] != flakyGuid {
		t.Fatalf("expected script with a failed lookup to be kept, got %#v", innerMap["CALLBACK"])
	}
	// Only raw, non-built-in GUIDs are looked up.
	for id, want := range map[string]int{genuineGuid: 1, deletedGuid: 1, flakyGuid: 1, constants.DefaultInboundScriptID: 0} {
		if got := api.callCount(id); got != want {
			t.Fatalf("expected %d lookup(s) of %s, got %d", want, id, got)
		}
	}

	// All entries non-exportable: the now-empty inner map should be removed entirely.
	configMap = map[string]interface{}{
		"default_script_ids": map[string]interface{}{
			"CALL": deletedGuid,
		},
	}
	if err := resolver(configMap, nil, api.config); err != nil {
		t.Fatalf("unexpected error from resolver: %v", err)
	}
	if _, exists := configMap["default_script_ids"]; exists {
		t.Fatalf("expected empty default_script_ids to be removed, got %#v", configMap["default_script_ids"])
	}

	// No default_script_ids map present: resolver must not touch unrelated top-level attributes.
	queueFlowGuid := uuid.NewString()
	configMap = map[string]interface{}{
		"queue_flow_id":      queueFlowGuid,
		"default_script_ids": nil,
	}
	if err := resolver(configMap, nil, api.config); err != nil {
		t.Fatalf("unexpected error from resolver: %v", err)
	}
	if configMap["queue_flow_id"] != queueFlowGuid {
		t.Fatalf("expected unrelated attribute to be untouched, got %#v", configMap["queue_flow_id"])
	}
}

// TestUnitRemoveUnresolvedScriptGuidsResolver_SkipsWhenMrmoActive verifies that MRMO's export path
// is exempt: MRMO never substitutes a "${...}" reference for a resolved GUID (it resolves
// source-to-target IDs separately on apply, via its own archetype/replica mapping), so every raw
// script GUID would otherwise look unresolved and get stripped unconditionally.
func TestUnitRemoveUnresolvedScriptGuidsResolver_SkipsWhenMrmoActive(t *testing.T) {
	t.Setenv(mrmo.MRMO_CXASCODE_INTEGRATION_ENABLED, "true")
	t.Cleanup(mrmo.Reset)

	rawGuid := uuid.NewString()
	api := newFakeScriptsAPI(t, map[string]int{rawGuid: http.StatusNotFound})
	configMap := map[string]interface{}{
		"default_script_ids": map[string]interface{}{
			"EMAIL": rawGuid,
		},
	}
	if err := RemoveUnresolvedScriptGuidsResolver(NewScriptPublishedCache())(configMap, nil, api.config); err != nil {
		t.Fatalf("unexpected error from resolver: %v", err)
	}
	if got := api.callCount(rawGuid); got != 0 {
		t.Fatalf("expected no script lookups under MRMO, got %d", got)
	}

	innerMap, ok := configMap["default_script_ids"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected default_script_ids to remain a map under MRMO, got %#v", configMap["default_script_ids"])
	}
	if innerMap["EMAIL"] != rawGuid {
		t.Fatalf("expected raw GUID to survive under MRMO, got %#v", innerMap["EMAIL"])
	}
}

// TestUnitScriptPublishedCache verifies the default_script_ids lookup cache:
//   - a 200 or 404 answer is reused, so many queues sharing a script cause one lookup,
//   - a failed lookup (500) is not cached, so it is retried,
//   - Reset (called when an export run starts) forgets earlier answers.
func TestUnitScriptPublishedCache(t *testing.T) {
	genuineGuid := uuid.NewString()
	deletedGuid := uuid.NewString()
	flakyGuid := uuid.NewString()
	api := newFakeScriptsAPI(t, map[string]int{
		deletedGuid: http.StatusNotFound,
		flakyGuid:   http.StatusInternalServerError,
	})
	cache := NewScriptPublishedCache()
	resolver := RemoveUnresolvedScriptGuidsResolver(cache)

	exportQueue := func() {
		t.Helper()
		configMap := map[string]interface{}{
			"default_script_ids": map[string]interface{}{
				"CALL":     genuineGuid,
				"EMAIL":    deletedGuid,
				"CALLBACK": flakyGuid,
			},
		}
		if err := resolver(configMap, nil, api.config); err != nil {
			t.Fatalf("unexpected error from resolver: %v", err)
		}
	}

	// Two queues in the same export run.
	exportQueue()
	exportQueue()
	for id, want := range map[string]int{genuineGuid: 1, deletedGuid: 1, flakyGuid: 2} {
		if got := api.callCount(id); got != want {
			t.Fatalf("same export run: expected %d lookup(s) of %s, got %d", want, id, got)
		}
	}

	// A new export run starts: earlier answers must not be reused.
	cache.Reset()
	exportQueue()
	for id, want := range map[string]int{genuineGuid: 2, deletedGuid: 2, flakyGuid: 3} {
		if got := api.callCount(id); got != want {
			t.Fatalf("after reset: expected %d lookup(s) of %s, got %d", want, id, got)
		}
	}
}
