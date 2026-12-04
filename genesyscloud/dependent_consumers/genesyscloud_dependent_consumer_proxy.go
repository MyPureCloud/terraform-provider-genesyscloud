package dependent_consumers

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"

	"log"
	"strings"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/stringmap"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

type DependentConsumerProxy struct {
	ClientConfig                   *platformclientv2.Configuration
	ArchitectApi                   *platformclientv2.ArchitectApi
	ScriptsApi                     *platformclientv2.ScriptsApi
	RetrieveDependentConsumersAttr retrieveDependentConsumersFunc
	GetPooledClientAttr            retrievePooledClientFunc
}

const (
	gflow                    = "genesyscloud_flow"
	gscript                  = "genesyscloud_script"
	composerScriptObjectType = "COMPOSERSCRIPT"
)

func (p *DependentConsumerProxy) GetDependentConsumers(ctx context.Context, resourceKeys resourceExporter.ResourceInfo, totalFlowResources []string) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, error) {
	return p.RetrieveDependentConsumersAttr(ctx, p, resourceKeys, totalFlowResources)
}

func (p *DependentConsumerProxy) GetAllWithPooledClient(ctx context.Context, method provider.GetCustomConfigFunc) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, diag.Diagnostics) {
	return p.GetPooledClientAttr(ctx, method)
}

type retrieveDependentConsumersFunc func(ctx context.Context, p *DependentConsumerProxy, resourceKeys resourceExporter.ResourceInfo, totalFlowResources []string) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, error)
type retrievePooledClientFunc func(ctx context.Context, method provider.GetCustomConfigFunc) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, diag.Diagnostics)

var (
	InternalProxy *DependentConsumerProxy
	proxyOnce     sync.Once
)

// GetDependentConsumerProxy acts as a singleton to for the InternalProxy.
func GetDependentConsumerProxy(ClientConfig *platformclientv2.Configuration) *DependentConsumerProxy {
	return newDependentConsumerProxy(ClientConfig)
}

// newDependentConsumerProxy initializes the ruleset proxy with all of the data needed to communicate with Genesys Cloud
func newDependentConsumerProxy(ClientConfig *platformclientv2.Configuration) *DependentConsumerProxy {
	proxyOnce.Do(func() {
		InternalProxy = &DependentConsumerProxy{
			GetPooledClientAttr: retrievePooledClientFn,
		}
	})

	if ClientConfig != nil {
		InternalProxy.ClientConfig = ClientConfig
		InternalProxy.ArchitectApi = platformclientv2.NewArchitectApiWithConfig(ClientConfig)
		InternalProxy.ScriptsApi = platformclientv2.NewScriptsApiWithConfig(ClientConfig)
		InternalProxy.RetrieveDependentConsumersAttr = retrieveDependentConsumersFn
	}
	return InternalProxy
}

// getDependencyTrackingTypeIds returns the ids of every object type Architect
// dependency tracking supports (GET /api/v2/architect/dependencytracking/types).
func (p *DependentConsumerProxy) getDependencyTrackingTypeIds() ([]string, error) {
	const pageSize = 100
	var ids []string
	for pageNum := 1; ; pageNum++ {
		listing, resp, err := p.ArchitectApi.GetArchitectDependencytrackingTypes(pageNum, pageSize)
		if err != nil {
			return nil, fmt.Errorf("failed to get dependency tracking types (page %d): %w %v", pageNum, err, resp)
		}
		if listing == nil || listing.Entities == nil {
			break
		}
		for _, t := range *listing.Entities {
			if t.Id != nil {
				ids = append(ids, *t.Id)
			}
		}
		pageCount := 1
		if listing.PageCount != nil {
			pageCount = *listing.PageCount
		}
		if pageNum >= pageCount {
			break
		}
	}
	return ids, nil
}

func retrievePooledClientFn(ctx context.Context, method provider.GetCustomConfigFunc) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, diag.Diagnostics) {
	resourceFunc := provider.GetAllWithPooledClientCustom(method)
	// Pass the context through - don't replace it
	resources, dependsMap, totalFlowResources, err := resourceFunc(ctx)
	if err != nil {
		return nil, nil, totalFlowResources, err
	}
	return resources, dependsMap, totalFlowResources, err
}

func retrieveDependentConsumersFn(ctx context.Context, p *DependentConsumerProxy, resourceKeys resourceExporter.ResourceInfo, totalFlowResources []string) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, error) {
	resourceKey := resourceKeys.State.ID
	resourceLabel := resourceKeys.BlockLabel
	dependsMap := make(map[string][]string)
	architectDependencies := make(map[string][]string)
	dependentResources, dependsMap, cyclicDependsList, err, totalFlowResources := fetchDepConsumers(ctx, p, resourceKeys.Type, resourceKey, resourceLabel, make(resourceExporter.ResourceIDMetaMap), dependsMap, architectDependencies, make([]string, 0), totalFlowResources)

	if err != nil {
		return nil, nil, totalFlowResources, err
	}
	finalDependsMap := buildDependsMap(dependentResources, dependsMap, resourceKey)
	return dependentResources, &resourceExporter.DependencyResource{
		DependsMap:        finalDependsMap,
		CyclicDependsList: cyclicDependsList,
	}, totalFlowResources, nil
}

func fetchDepConsumers(ctx context.Context,
	p *DependentConsumerProxy,
	resType string,
	resourceKey string,
	resourceLabel string,
	resources resourceExporter.ResourceIDMetaMap,
	dependsMap map[string][]string,
	architectDependencies map[string][]string,
	cyclicDependsList []string,
	totalFlowResources []string) (resourceExporter.ResourceIDMetaMap, map[string][]string, []string, error, []string) {
	if isArchitectConsumerResource(resType) {
		alreadyProcessed := util.StringExists(resourceKey, totalFlowResources)
		log.Printf("[DEBUG_DEPS] fetchDepConsumers called: resType=%s resourceKey=%s resourceLabel=%s alreadyProcessed=%v processedCount=%d",
			resType, resourceKey, resourceLabel, alreadyProcessed, len(totalFlowResources))
		if alreadyProcessed {
			log.Printf("[DEBUG_DEPS] SKIPPING %s %s (%s) - already processed", resType, resourceKey, resourceLabel)
			return resources, dependsMap, cyclicDependsList, nil, totalFlowResources
		}
	}

	objectType, versionID, ok := resolveConsumedResourceQuery(p, resType, resourceKey, resourceLabel)
	if !ok {
		log.Printf("Retrieved dependencies for ID %v, resourceKey %s, length %d", resources, resourceKey, len(resources))
		return resources, dependsMap, cyclicDependsList, nil, totalFlowResources
	}

	totalFlowResources = append(totalFlowResources, resourceKey)
	var err error
	resources, dependsMap, cyclicDependsList, totalFlowResources, err = fetchPaginatedConsumedResources(
		p, resourceKey, versionID, objectType, resources, dependsMap, ctx, architectDependencies, cyclicDependsList, resourceLabel, totalFlowResources,
	)
	if err != nil {
		return nil, nil, nil, err, totalFlowResources
	}

	log.Printf("Retrieved dependencies for ID %v, resourceKey %s, length %d", resources, resourceKey, len(resources))
	return resources, dependsMap, cyclicDependsList, nil, totalFlowResources
}

func isArchitectConsumerResource(resType string) bool {
	return resType == gflow || resType == gscript
}

func isRecursiveDependencyResource(resType string) bool {
	return resType == gflow || resType == gscript
}

func resolveConsumedResourceQuery(p *DependentConsumerProxy, resType, resourceKey, resourceLabel string) (objectType, versionID string, ok bool) {
	switch resType {
	case gflow:
		data, _, err := p.ArchitectApi.GetFlow(resourceKey, false)
		if err != nil {
			log.Printf("Error calling GetFlow: %v\n", err)
			return "", "", false
		}
		if data == nil || data.PublishedVersion == nil || data.PublishedVersion.Id == nil || data.VarType == nil {
			return "", "", false
		}

		flowTypeObjectMaps := SetFlowTypeObjectMaps()
		objectType, flowTypeExists := flowTypeObjectMaps[*data.VarType]
		log.Printf("[DEBUG_FLOW] Flow %s (%s): VarType=%s, flowTypeExists=%v, objectType=%s",
			resourceKey, resourceLabel, *data.VarType, flowTypeExists, objectType)
		if !flowTypeExists {
			return "", "", false
		}
		return objectType, *data.PublishedVersion.Id, true

	case gscript:
		data, _, err := p.ScriptsApi.GetScript(resourceKey)
		if err != nil {
			log.Printf("Error calling GetScript: %v\n", err)
			return "", "", false
		}
		if data == nil || data.VersionId == nil {
			return "", "", false
		}

		log.Printf("[DEBUG_SCRIPT] Script %s (%s): versionId=%s, objectType=%s",
			resourceKey, resourceLabel, *data.VersionId, composerScriptObjectType)
		return composerScriptObjectType, *data.VersionId, true

	default:
		return "", "", false
	}
}

func fetchPaginatedConsumedResources(
	p *DependentConsumerProxy,
	resourceKey string,
	versionID string,
	objectType string,
	resources resourceExporter.ResourceIDMetaMap,
	dependsMap map[string][]string,
	ctx context.Context,
	architectDependencies map[string][]string,
	cyclicDependsList []string,
	resourceLabel string,
	totalFlowResources []string,
) (resourceExporter.ResourceIDMetaMap, map[string][]string, []string, []string, error) {
	pageCount := 1
	const pageSize = 100

	dependencies, _, err := p.ArchitectApi.GetArchitectDependencytrackingConsumedresources(resourceKey, versionID, objectType, nil, pageCount, pageSize)
	if err != nil {
		return nil, nil, nil, totalFlowResources, err
	}
	log.Printf("Retrieved dependencies for ID %s", resourceKey)

	if dependencies.Entities == nil || len(*dependencies.Entities) == 0 {
		log.Printf("Retrieved dependencies for ID noresult %v, resourceKey %s, length %d", resources, resourceKey, len(resources))
		return resources, dependsMap, cyclicDependsList, totalFlowResources, nil
	}

	if dependencies.PageCount != nil {
		pageCount = *dependencies.PageCount
	}

	if pageCount < 2 {
		return iterateDependencies(dependencies, resources, dependsMap, ctx, p, resourceKey, architectDependencies, cyclicDependsList, resourceLabel, totalFlowResources)
	}

	for pageNum := 1; pageNum <= pageCount; pageNum++ {
		dependencies, _, err = p.ArchitectApi.GetArchitectDependencytrackingConsumedresources(resourceKey, versionID, objectType, nil, pageNum, pageSize)
		if err != nil {
			return nil, nil, nil, totalFlowResources, err
		}
		if dependencies.Entities == nil || len(*dependencies.Entities) == 0 {
			break
		}
		resources, dependsMap, cyclicDependsList, totalFlowResources, err = iterateDependencies(dependencies, resources, dependsMap, ctx, p, resourceKey, architectDependencies, cyclicDependsList, resourceLabel, totalFlowResources)
		if err != nil {
			return nil, nil, nil, totalFlowResources, err
		}
	}

	return resources, dependsMap, cyclicDependsList, totalFlowResources, nil
}

func buildDependsMap(resources resourceExporter.ResourceIDMetaMap, dependsMap map[string][]string, id string) map[string][]string {
	dependsList := make([]string, 0, len(resources))

	// Collect and sort for deterministic output
	var depIds []string
	for depId := range resources {
		if id != depId {
			depIds = append(depIds, depId)
		}
	}
	sort.Strings(depIds)

	for _, depId := range depIds {
		meta := resources[depId]
		resource := strings.Split(meta.BlockLabel, "::::")
		dependsList = append(dependsList, fmt.Sprintf("%s.%s", resource[0], depId))
	}

	dependsMap[id] = dependsList
	return dependsMap
}

// This private function includes iteration of the dependent Consumers and build DependsList for each Resource
// This also checks for dependent flows and again export those dependencies
func iterateDependencies(dependencies *platformclientv2.Consumedresourcesentitylisting,
	resources resourceExporter.ResourceIDMetaMap,
	dependsMap map[string][]string,
	ctx context.Context,
	p *DependentConsumerProxy,
	key string,
	architectDependencies map[string][]string,
	cyclicDependsList []string,
	resourceLabel string,
	totalFlowResources []string) (resourceExporter.ResourceIDMetaMap, map[string][]string, []string, []string, error) {
	var err error
	dependentConsumerMap := SetDependentObjectMaps()

	log.Printf("[DEBUG_DEPS] iterateDependencies for resource key=%s, label=%s, entityCount=%d", key, resourceLabel, len(*dependencies.Entities))
	for _, consumer := range *dependencies.Entities {
		if consumer.Id == nil || consumer.VarType == nil || consumer.Name == nil {
			continue
		}

		resourceType, exists := getResourceType(consumer, dependentConsumerMap)
		log.Printf("[DEBUG_DEPS] Processing consumer: Id=%s, Name=%s, VarType=%s, mappedResourceType=%s, exists=%v (parent: %s)",
			*consumer.Id, *consumer.Name, *consumer.VarType, resourceType, exists, resourceLabel)
		if exists {
			resources, architectDependencies = processResource(consumer, resourceType, resources, architectDependencies, key)
			log.Printf("[DEBUG_DEPS] Added resource %s.%s as dependency of %s (total resources now: %d)", resourceType, *consumer.Id, resourceLabel, len(resources))
			if isRecursiveDependencyResource(resourceType) && *consumer.Id != key {
				if !isDependencyPresent(architectDependencies, *consumer.Id, key) {
					resources, dependsMap, totalFlowResources, err = fetchAndProcessDependentConsumers(ctx, p, consumer, architectDependencies, resources, dependsMap, cyclicDependsList, totalFlowResources, resourceType)
					if err != nil {
						return nil, nil, nil, totalFlowResources, err
					}
				} else {
					cyclicDependsList = append(cyclicDependsList, resourceType+"."+*consumer.Name+" , "+resourceType+"."+resourceLabel)
					log.Printf("cyclic Dependencies Identified %v for %v", cyclicDependsList, *consumer.Name)
					continue
				}
			}
		}
	}
	return resources, dependsMap, cyclicDependsList, totalFlowResources, nil
}

func getResourceType(consumer platformclientv2.Dependency, dependentConsumerMap map[string]string) (string, bool) {
	resourceType, exists := dependentConsumerMap[*consumer.VarType]
	return resourceType, exists
}

func getResourceFilter(consumer platformclientv2.Dependency, resourceType string) string {
	return resourceType + "::::" + *consumer.Id
}

func processResource(consumer platformclientv2.Dependency, resourceType string, resources resourceExporter.ResourceIDMetaMap, architectDependencies map[string][]string, key string) (resourceExporter.ResourceIDMetaMap, map[string][]string) {
	resourceFilter := getResourceFilter(consumer, resourceType)
	if _, resourceExists := resources[*consumer.Id]; !resourceExists {
		resources[*consumer.Id] = &resourceExporter.ResourceMeta{BlockLabel: resourceFilter}
		if architectDependencies[key] != nil {
			architectDependencies[key] = append(architectDependencies[key], *consumer.Id)
		} else {
			architectDependencies[key] = []string{*consumer.Id}
		}
	}
	return resources, architectDependencies
}

func isDependencyPresent(architectDependencies map[string][]string, consumerId, key string) bool {
	return searchForKeyValue(architectDependencies, consumerId, key)
}

func fetchAndProcessDependentConsumers(ctx context.Context,
	p *DependentConsumerProxy,
	consumer platformclientv2.Dependency,
	architectDependencies map[string][]string,
	resources resourceExporter.ResourceIDMetaMap,
	dependsMap map[string][]string,
	cyclicDependsList []string,
	totalFlowResources []string,
	resourceType string) (resourceExporter.ResourceIDMetaMap, map[string][]string, []string, error) {
	innerDependentResources, innerDependsMap, cyclicDependsList, err, totalFlowResources := fetchDepConsumers(ctx, p, resourceType, *consumer.Id, *consumer.Name, make(resourceExporter.ResourceIDMetaMap), make(map[string][]string), architectDependencies, cyclicDependsList, totalFlowResources)

	// Merge inner resources back to parent's resources map so dependencies are properly propagated
	for id, meta := range innerDependentResources {
		if _, exists := resources[id]; !exists {
			resources[id] = meta
			log.Printf("[DEBUG_RECURSIVE] Merged inner resource %s back to parent resources", id)
		}
	}

	dependsMap = stringmap.MergeMaps(dependsMap, buildDependsMap(innerDependentResources, innerDependsMap, *consumer.Id))
	return resources, dependsMap, totalFlowResources, err
}

func searchForKeyValue(m map[string][]string, key, value string) bool {
	if stringsList, ok := m[key]; ok {
		return stringInSlice(value, stringsList)
	}
	return false
}
func stringInSlice(str string, list []string) bool {
	for _, v := range list {
		if v == str {
			return true
		}
	}
	return false
}
