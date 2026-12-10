package resource_exporter

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/mrmo"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/constants"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

// SpeechAndTextAnalyticsTopicIdResolver resolves an STT topic GUID into a data source reference
// when genesyscloud_speechandtextanalytics_topic is listed in replace_with_datasource.
// It queries GET /api/v2/speechandtextanalytics/topics/{topicId} to retrieve name + dialect and emits:
//
//	data "genesyscloud_speechandtextanalytics_topic" "<name>_<dialect>" { name = "...", dialect = "..." }
//
// and updates the referencing field to use data source ID. When replace_with_datasource is not set,
// unresolved topic references remain as raw GUIDs.
func SpeechAndTextAnalyticsTopicIdResolver(configMap map[string]interface{}, value any, sdkConfig *platformclientv2.Configuration) (dsType string, dsID string, dsConfig map[string]interface{}, resolve bool) {
	topicId, _ := value.(string)
	if !isValidGuid(topicId) {
		return "", "", nil, false
	}

	api := platformclientv2.NewSpeechTextAnalyticsApiWithConfig(sdkConfig)
	topic, _, err := api.GetSpeechandtextanalyticsTopic(topicId)
	if err != nil || topic == nil || topic.Name == nil || topic.Dialect == nil {
		// If we can't resolve, keep the raw GUID instead of failing export.
		log.Printf("failed to resolve speech and text analytics topic %s: %v", topicId, err)
		return "", "", nil, false
	}

	name := strings.TrimSpace(*topic.Name)
	dialect := strings.TrimSpace(*topic.Dialect)
	if name == "" || dialect == "" {
		return "", "", nil, false
	}

	label := strings.ReplaceAll(fmt.Sprintf("%s_%s", name, dialect), " ", "_")
	ds := map[string]interface{}{
		"name":    name,
		"dialect": dialect,
	}

	return "genesyscloud_speechandtextanalytics_topic", label, ds, true
}

/*
OutboundCampaignAgentScriptResolver
Forces script_id to reference a data source for the Default Outbound Script
and the returns the script resource type "", the data source ID, and the config of the data source for the tfexporter package to add it to the export.
(We can't pass in the map and add the data source here because it causes a cyclic error between packages resource_exporter and tfexporter,
so instead we pass back all the details tfexporter needs to do it itself)
*/
func OutboundCampaignAgentScriptResolver(configMap map[string]interface{}, value any, sdkConfig *platformclientv2.Configuration) (dsType string, dsID string, dsConfig map[string]interface{}, resolve bool) {
	var (
		scriptDataSourceConfig = make(map[string]interface{})
		scriptDataSourceLabel  = strings.Replace(constants.DefaultOutboundScriptName, " ", "_", -1)
	)
	scriptId, _ := value.(string)
	if IsDefaultOutboundScript(scriptId, sdkConfig) {
		scriptDataSourceConfig["name"] = constants.DefaultOutboundScriptName

		configMap["script_id"] = fmt.Sprintf("${data.genesyscloud_script.%s.id}", scriptDataSourceLabel)

		return "genesyscloud_script", scriptDataSourceLabel, scriptDataSourceConfig, true
	}

	return "", "", nil, false
}

/*
IsDefaultOutboundScript
Takes a script ID and checks if the name of the script equals defaultOutboundScriptName.
If the operation fails, we will just log the error and allow the exporter to include the hard-coded GUID, as opposed to failing.
*/
func IsDefaultOutboundScript(scriptId string, sdkConfig *platformclientv2.Configuration) bool {
	if !isValidGuid(scriptId) {
		return false
	}

	apiInstance := platformclientv2.NewScriptsApiWithConfig(sdkConfig)

	log.Printf("reading published script %s", scriptId)
	data, _, err := apiInstance.GetScriptsPublishedScriptId(scriptId, "")
	if err != nil {
		log.Printf("failed to read script %s: %v", scriptId, err)
		return false
	}

	log.Printf("read published script %s %s", scriptId, *data.Name)
	return *data.Name == constants.DefaultOutboundScriptName
}

func isValidGuid(id string) bool {
	matched, err := regexp.MatchString("^[a-z0-9]{8}-[a-z0-9]{4}-[a-z0-9]{4}-[a-z0-9]{4}-[a-z0-9]{12}$", id)
	if err != nil {
		log.Printf("failed to validate format of GUID %s: %v", id, err)
		return false
	}
	return matched
}

// OmitUnresolvedRefResolver marks an attribute for omission when export_omit_unresolved_refs is enabled
// and the attribute value could not be resolved to a Terraform reference.
func OmitUnresolvedRefResolver() *RefAttrCustomResolver {
	return &RefAttrCustomResolver{
		OmitUnresolvedRef: true,
	}
}

// OmitUnresolvedGuidFromConfigMap removes an attribute value that could not be resolved to a Terraform reference.
// Optional reference attributes that still contain a raw GUID after export resolution are omitted from the config.
func OmitUnresolvedGuidFromConfigMap(configMap map[string]interface{}, attributeKey string) {
	val, ok := configMap[attributeKey]
	if !ok {
		return
	}

	strVal, ok := val.(string)
	if !ok || strVal == "" {
		return
	}

	if strings.HasPrefix(strVal, "${") {
		return
	}

	if isValidGuid(strVal) {
		delete(configMap, attributeKey)
	}
}

// isDefaultScriptId reports whether the GUID is one of the three built-in default scripts that
// ship with every org (Inbound/Outbound/Callback). These are platform-owned and are intentionally
// not exported as genesyscloud_script resources, so a reference to one can never be resolved.
// Declared here (rather than reused from genesyscloud/scripts) because scripts imports this package,
// so importing it back would create a cycle; the IDs are stable constants.
func isDefaultScriptId(id string) bool {
	return id == constants.DefaultCallbackScriptID ||
		id == constants.DefaultOutboundScriptID ||
		id == constants.DefaultInboundScriptID
}

// ScriptPublishedCache remembers, for one export run, whether a script GUID is a published script,
// so the default_script_ids resolver does not GET the same script once per queue when many queues
// share it. Only definitive answers are stored (200 = published, 404 = not published); a transient
// error is never stored, so the next lookup retries it.
//
// The owning exporter must call Reset when an export run starts listing its resources (see
// RoutingQueueExporter), so answers from an earlier export in the same provider process are not reused.
type ScriptPublishedCache struct {
	mu        sync.Mutex
	published map[string]bool
}

// NewScriptPublishedCache returns an empty cache.
func NewScriptPublishedCache() *ScriptPublishedCache {
	return &ScriptPublishedCache{published: make(map[string]bool)}
}

// Reset forgets every cached answer.
func (c *ScriptPublishedCache) Reset() {
	c.mu.Lock()
	c.published = make(map[string]bool)
	c.mu.Unlock()
}

func (c *ScriptPublishedCache) get(id string) (published bool, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	published, found = c.published[id]
	return published, found
}

func (c *ScriptPublishedCache) set(id string, published bool) {
	c.mu.Lock()
	c.published[id] = published
	c.mu.Unlock()
}

// isGenuinePublishedScript returns true when GET /api/v2/scripts/published/{id} succeeds, i.e. the
// script exists and is published (the same class of script the script exporter emits), and false on a
// 404 (deleted or unpublished). On any other error (auth, rate limit, 5xx, network) it returns true
// without caching: never drop a script assignment because of a failed lookup, and retry it next time.
func isGenuinePublishedScript(id string, sdkConfig *platformclientv2.Configuration, cache *ScriptPublishedCache) bool {
	if published, found := cache.get(id); found {
		return published
	}

	api := platformclientv2.NewScriptsApiWithConfig(sdkConfig)
	_, resp, err := api.GetScriptsPublishedScriptId(id, "")
	if err == nil {
		cache.set(id, true)
		return true
	}
	if resp != nil && resp.StatusCode == http.StatusNotFound {
		cache.set(id, false)
		return false
	}
	log.Printf("could not determine if script %s is published (keeping it): %v", id, err)
	return true
}

// RemoveUnresolvedScriptGuidsResolver returns the default_script_ids resolver, using cache to avoid
// looking up the same script more than once per export run.
func RemoveUnresolvedScriptGuidsResolver(cache *ScriptPublishedCache) func(map[string]interface{}, any, *platformclientv2.Configuration) error {
	return func(configMap map[string]interface{}, _ any, sdkConfig *platformclientv2.Configuration) error {
		return removeUnresolvedScriptGuids(configMap, sdkConfig, cache)
	}
}

// removeUnresolvedScriptGuids cleans up default_script_ids on export so that
// genuine, user-managed scripts are preserved while references that can never be reproduced are removed.
//
// For each entry whose value is still a raw GUID (i.e. was not rewritten to a ${genesyscloud_script...}
// reference during reference resolution):
//   - a built-in default script id (isDefaultScriptId) is removed -- it is platform-owned and not
//     exportable as a genesyscloud_script (this is the case DEVTOOLING-1816 / #2603 targeted);
//   - a deleted/unpublished script (GET /scripts/published/{id} returns 404) is removed;
//   - a genuine published script is KEPT (as the raw GUID), so re-applying the exported config does
//     not destroy the queue's script assignment (DEVTOOLING-1890 / #2639).
//
// Skipped when MRMO is driving the export: MRMO exports raw GUIDs and resolves source->target ids on
// apply via its own mapping, so every script would otherwise look unresolved here and be stripped.
func removeUnresolvedScriptGuids(configMap map[string]interface{}, sdkConfig *platformclientv2.Configuration, cache *ScriptPublishedCache) error {
	if mrmo.IsActive() {
		return nil
	}
	innerMap, ok := configMap["default_script_ids"].(map[string]interface{})
	if !ok {
		return nil
	}

	for key, raw := range innerMap {
		strVal, ok := raw.(string)
		if !ok || strVal == "" {
			continue
		}
		// Already resolved to a Terraform reference, or not a GUID at all -- leave untouched.
		if strings.HasPrefix(strVal, "${") || !isValidGuid(strVal) {
			continue
		}
		// Still a raw GUID. Keep it only if it is a genuine published script; otherwise drop it.
		if isDefaultScriptId(strVal) {
			delete(innerMap, key)
			continue
		}
		if !isGenuinePublishedScript(strVal, sdkConfig, cache) {
			delete(innerMap, key)
		}
	}

	if len(innerMap) == 0 {
		delete(configMap, "default_script_ids")
	}
	return nil
}

// MemberGroupsResolver resolves the resource type to use for member_group_id based on member_group_type.
// This allows the exporter to use the standard reference resolution pipeline (including data source replacement).
//
// Note: This should be used as a ResolveRefTypeFunc. Avoid hard-setting member_group_id to a reference string in a ResolverFunc,
// because that can bypass or overwrite the standard reference resolution behavior.
func MemberGroupsResolver(configMap map[string]interface{}) (string, error) {
	memberGroupTypeRaw, ok := configMap["member_group_type"]
	if !ok {
		return "", fmt.Errorf("member_group_type is missing from the config map")
	}

	memberGroupType, ok := memberGroupTypeRaw.(string)
	if !ok {
		return "", fmt.Errorf("member_group_type is not a string")
	}

	switch memberGroupType {
	case "SKILLGROUP":
		return "genesyscloud_routing_skill_group", nil
	case "GROUP":
		return "genesyscloud_group", nil
	case "TEAM":
		return "genesyscloud_team", nil
	default:
		return "", fmt.Errorf("the memberGroupType %s cannot be located. Can not resolve to a reference attribute", memberGroupType)
	}
}

/*
RuleSetPropertyResolver
For resource_genesyscloud_outbound_ruleset, there is a property called properties which is a map of stings.
When exporting outbound rulesets, if one of the keys in the map is set to an empty string it will be ignored
by the export process. Example: properties = {"contact.Attempts" = ""}.

During the export process the value associated with the key is set to nil.
This custom exporter checks if a key has a value of nil and if it does sets it to an empty string so it is exported.
*/
func RuleSetPropertyResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {
	if properties, ok := configMap["properties"].(map[string]interface{}); ok {
		for key, value := range properties {
			if value == nil {
				properties[key] = ""
			}
		}
	}

	return nil
}

/*
RuleSetSkillPropertyResolver
This property takes a key 'skills' with an array of skill ids wrapped into a string (Example: {'skills': '['skillIdHere']'} ).
This causes problems with the exporter because our export process expects id to map to a specific resource
and we have an array of attributes wrapped in a string.

This customer custom router will look at the skills array if present and resolve each string id find the appropriate resource out of the exporters and build a reference appropriately.
*/
func RuleSetSkillPropertyResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {

	if exporter, ok := exporters["genesyscloud_routing_skill"]; ok {

		skillIDs, _ := configMap["skills"].(string)

		if len(skillIDs) == 0 {
			return nil
		} else {
			sanitisedSkillIds := []string{}
			skillIDs = skillIDs[1 : len(skillIDs)-1]
			skillIdList := strings.Split(skillIDs, ",")
			exportId := ""

			// Trim the double quotes from each element in the array
			for i := 0; i < len(skillIdList); i++ {
				skillIdList[i] = strings.Trim(skillIdList[i], "\"")
			}

			for _, skillId := range skillIdList {
				// DEVTOOLING-319: Outbound rulesets can reference skills that no longer exist. Plugin crash if we process a skill that doesn't exist in the skill map, making sure of its existence before proceeding.
				value, exists := exporter.SanitizedResourceMap[skillId]
				if exists {
					exportId = value.BlockLabel
					sanitisedSkillIds = append(sanitisedSkillIds, fmt.Sprintf("${genesyscloud_routing_skill.%s.id}", exportId))
				} else {
					log.Printf("Skill '%s' does not exist in the skill map.\n", skillId)
				}
			}

			jsonData, err := json.Marshal(sanitisedSkillIds)
			if err != nil {
				return fmt.Errorf("error converting sanitized skill ids array to JSON: %s", err)
			}
			configMap["skills"] = string(jsonData)
		}
	} else {
		return fmt.Errorf("unable to locate genesyscloud_routing_skill in the exporters array")
	}
	return nil
}

func CampaignStatusResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {
	if configMap["campaign_status"] != "off" && configMap["campaign_status"] != "on" {
		configMap["campaign_status"] = "off"
	}

	return nil
}

func ReplyEmailAddressSelfReferenceRouteExporterResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {

	routeId, _ := configMap["route_id"].(string)
	currentRouteReference := fmt.Sprintf("${genesyscloud_routing_email_route.%s.id}", resourceLabel)
	if routeId == currentRouteReference {
		configMap["self_reference_route"] = true
		configMap["route_id"] = nil
		configMap["domain_id"] = nil
	}
	return nil
}

func ConditionValueResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {
	if value := configMap["condition_value"]; value == nil {
		configMap["condition_value"] = 0
	}

	return nil
}

// RemoveLabelIdsResolver removes the label_ids field after RefAttr resolution has processed it.
func RemoveLabelIdsResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {
	configMap["label_ids"] = nil
	return nil
}

// RemoveCategoryIdResolver removes the category_id field after RefAttr resolution has processed it.
func RemoveCategoryIdResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {
	configMap["category_id"] = nil
	return nil
}

// newFlowResourceExporter stores the flow exporter definition that utilises the
// archy export service. Depending on a bool in the export resource, this may be swapped for the
// default (legacy) ResourceExporter definition defined in architect_flow schema file
var newFlowResourceExporter *ResourceExporter

func SetNewFlowResourceExporter(r *ResourceExporter) {
	newFlowResourceExporter = r
}

func GetNewFlowResourceExporter() *ResourceExporter {
	return newFlowResourceExporter
}

// KnowledgeDocumentLabelNamesResolver resolves the label_names to a list of references to the knowledge label resources name
// instead of the label name as a string. This is so that the correct creation order is always applied as otherwise knowledge_documents
// could be created without the label_names set, which makes the consistency checker fail.
func KnowledgeDocumentLabelNamesResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {
	labelNames, ok := configMap["label_names"].([]interface{})
	if !ok || len(labelNames) == 0 {
		return nil
	}

	// Try to get the label exporter from the passed exporters map first,
	// then fall back to the global registry if not found
	exporter, ok := exporters["genesyscloud_knowledge_label"]
	if !ok || exporter == nil {
		allExporters := GetResourceExporters()
		exporter, ok = allExporters["genesyscloud_knowledge_label"]
		if !ok || exporter == nil {
			return nil
		}
		// Add the exporter to the exporters map so the framework can export its resources
		exporters["genesyscloud_knowledge_label"] = exporter
	}

	// If the label exporter hasn't been loaded yet (dependency resolution scenario),
	// load it now so we can resolve label names to references
	if exporter.GetSanitizedResourceMapSize() == 0 {
		ctx := context.Background()
		if diagErr := exporter.LoadSanitizedResourceMap(ctx, "genesyscloud_knowledge_label", nil); diagErr != nil {
			return fmt.Errorf("failed to load knowledge label resources: %v", diagErr)
		}
	}

	resolvedNames := make([]string, 0, len(labelNames))
	for _, labelName := range labelNames {
		name, ok := labelName.(string)
		if !ok {
			continue
		}

		for _, labelResource := range exporter.SanitizedResourceMap {
			if strings.HasSuffix(labelResource.OriginalLabel, "_"+name) {
				resolvedNames = append(resolvedNames, fmt.Sprintf("${genesyscloud_knowledge_label.%s.knowledge_label[0].name}", labelResource.BlockLabel))
				break
			}
		}
	}

	if len(resolvedNames) > 0 {
		configMap["label_names"] = resolvedNames
	}

	return nil
}

// KnowledgeDocumentCategoryNameResolver resolves the category_name to a reference to the knowledge category resource's name
// instead of the category name as a string. This is so that the correct creation order is always applied as otherwise knowledge_documents
// could be created without the category set, which makes the consistency checker fail.
func KnowledgeDocumentCategoryNameResolver(configMap map[string]interface{}, exporters map[string]*ResourceExporter, resourceLabel string) error {
	categoryName, ok := configMap["category_name"].(string)
	if !ok || categoryName == "" {
		return nil
	}

	// Try to get the category exporter from the passed exporters map first,
	// then fall back to the global registry if not found
	exporter, ok := exporters["genesyscloud_knowledge_category"]
	if !ok || exporter == nil {
		allExporters := GetResourceExporters()
		exporter, ok = allExporters["genesyscloud_knowledge_category"]
		if !ok || exporter == nil {
			return nil
		}
		// Add the exporter to the exporters map so the framework can export its resources
		exporters["genesyscloud_knowledge_category"] = exporter
	}

	// If the category exporter hasn't been loaded yet (dependency resolution scenario),
	// load it now so we can resolve category names to references
	if exporter.GetSanitizedResourceMapSize() == 0 {
		ctx := context.Background()
		if diagErr := exporter.LoadSanitizedResourceMap(ctx, "genesyscloud_knowledge_category", nil); diagErr != nil {
			return fmt.Errorf("failed to load knowledge category resources: %v", diagErr)
		}
	}

	for _, categoryResource := range exporter.SanitizedResourceMap {
		if strings.HasSuffix(categoryResource.OriginalLabel, "_"+categoryName) {
			configMap["category_name"] = fmt.Sprintf("${genesyscloud_knowledge_category.%s.knowledge_category[0].name}", categoryResource.BlockLabel)
			break
		}
	}

	return nil
}

var knowledgeBaseNameCache = struct {
	sync.RWMutex
	names map[string]string
}{names: make(map[string]string)}

// KnowledgeBaseNameResolver resolves the knowledge_base_name attribute from a knowledge base GUID
// to the human-readable knowledge base name. This is used when exporting knowledge_document,
// knowledge_category, and knowledge_label resources as data sources, where the data source schema
// requires knowledge_base_name (a name) instead of knowledge_base_id (a GUID).
func KnowledgeBaseNameResolver(configMap map[string]interface{}, value any, sdkConfig *platformclientv2.Configuration) error {
	knowledgeBaseId, ok := value.(string)
	if !ok || knowledgeBaseId == "" {
		return nil
	}

	if strings.HasPrefix(knowledgeBaseId, "${") {
		return nil
	}

	knowledgeBaseName, err := getKnowledgeBaseName(knowledgeBaseId, sdkConfig)
	if err != nil {
		return fmt.Errorf("failed to resolve knowledge base ID %s to name: %s", knowledgeBaseId, err)
	}

	configMap["knowledge_base_name"] = knowledgeBaseName
	return nil
}

func getKnowledgeBaseName(knowledgeBaseId string, sdkConfig *platformclientv2.Configuration) (string, error) {
	knowledgeBaseNameCache.RLock()
	if name, ok := knowledgeBaseNameCache.names[knowledgeBaseId]; ok {
		knowledgeBaseNameCache.RUnlock()
		return name, nil
	}
	knowledgeBaseNameCache.RUnlock()

	knowledgeApi := platformclientv2.NewKnowledgeApiWithConfig(sdkConfig)
	knowledgeBase, _, err := knowledgeApi.GetKnowledgeKnowledgebase(knowledgeBaseId)
	if err != nil {
		return "", err
	}

	if knowledgeBase.Name == nil || *knowledgeBase.Name == "" {
		return "", fmt.Errorf("knowledge base %s has no name", knowledgeBaseId)
	}

	knowledgeBaseNameCache.Lock()
	knowledgeBaseNameCache.names[knowledgeBaseId] = *knowledgeBase.Name
	knowledgeBaseNameCache.Unlock()

	return *knowledgeBase.Name, nil
}
