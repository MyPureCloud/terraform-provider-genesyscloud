package tfexporter

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	architectFlow "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_flow"
	dependentconsumers "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/dependent_consumers"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/mrmo"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	rRegistrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/errors"
	featureToggles "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/feature_toggles"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/files"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/lists"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/stringmap"

	"github.com/google/uuid"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mohae/deepcopy"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
   This file contains all logic associated with the process of exporting a file.
*/

// Used to store the TF config block as a string so that it can be ignored when testing the exported HCL config file.
var (
	terraformHCLBlock string
	mockError         diag.Diagnostics

	providerDataSources map[string]*schema.Resource
	providerResources   map[string]*schema.Resource
	resourceExporters   map[string]*resourceExporter.ResourceExporter
)

type unresolvableAttributeInfo struct {
	ResourceType  string
	ResourceLabel string
	Name          string
	Schema        *schema.Schema
}

const (
	formatHCL     = "hcl"
	formatJSON    = "json"
	formatJSONHCL = "json_hcl"
	formatHCLJSON = "hcl_json"
)

type ResourceErrorInfo struct {
	ErrorMessage  string `json:"error_message"`
	ResourceID    string `json:"resource_id"`
	ResourceLabel string `json:"resource_label"`
	ResourceType  string `json:"resource_type"`
	IsTimeout     bool   `json:"is_timeout"`
}

type GenesysCloudResourceExporter struct {
	// Ordering of objects in a struct is important with regards to 32-bit systems.
	// To align padding, put complex objects at the top, grouping like objects together

	// 8-byte alignment
	// .. Pointers and reference types

	// attributesDecoded maps UID -> "jsonencode({decoded representation of json string})".
	// Attrs which can be exported in jsonencode objects are populated with a UID. When the HCL files are
	// written, the UID is found and replaced with the unquoted jsonencode object.
	// It belongs to this export only: several exports can run at the same time in one provider process
	// (e.g. multiple genesyscloud_tf_export resources in one apply), so a shared map would be read and
	// written concurrently. Guarded by attributesDecodedMutex.
	attributesDecoded   map[string]string
	buildSecondDeps     map[string][]string
	configExporter      Exporter
	ctx                 context.Context
	cyclicDependsList   []string
	d                   *schema.ResourceData
	dataSourceTypesMaps map[string]ResourceJSONMaps
	dependsList         map[string][]string
	exporters           *map[string]*resourceExporter.ResourceExporter
	filterList          *[]string
	filterType          ExporterFilterType
	flowResourcesList   []string

	// resourceExportedForMrMo stores the schema.ResourceData object of the resource that was exported to Mr Mo
	resourceExportedForMrMo  *schema.ResourceData
	resourcesExportedForMrMo *map[string][]*schema.ResourceData
	// mrmoExportedAsData holds, per resource type, the ids of the instances exported to Mr Mo as
	// data sources. Guarded by resourcesExportedForMrMoMutex.
	mrmoExportedAsData map[string]map[string]struct{}

	meta                  interface{}
	provider              *schema.Provider
	replaceWithDatasource []string
	resources             []resourceExporter.ResourceInfo
	resourceErrors        map[string][]ResourceErrorInfo
	resourceFilter        ExporterResourceFilter
	resourceTypeFilter    ExporterResourceTypeFilter
	resourceTypesMaps     map[string]ResourceJSONMaps
	unresolvedAttrs       []unresolvableAttributeInfo

	// .. Strings
	exportDirPath    string
	exportFormat     string
	providerRegistry string
	version          string

	// 4-byte alignment
	// .. Mutex
	buildSecondDepsMutex          sync.RWMutex
	cyclicDependsListMutex        sync.Mutex
	dataSourceTypesMapsMutex      sync.RWMutex
	dependsListMutex              sync.RWMutex
	exMutex                       sync.RWMutex
	exportersMutex                sync.RWMutex
	filterListMutex               sync.RWMutex
	flowResourcesListMutex        sync.RWMutex
	replaceWithDatasourceMutex    sync.Mutex
	resourceErrorsMutex           sync.RWMutex
	resourcesExportedForMrMoMutex sync.Mutex
	resourcesMutex                sync.Mutex
	resourceStateMutex            sync.Mutex
	resourceTypesMapsMutex        sync.RWMutex
	unresolvedAttrsMutex          sync.Mutex
	attributesDecodedMutex        sync.Mutex

	// .. Int
	maxConcurrentOps int // New field to control concurrency

	// 1-byte alignment
	// .. Booleans
	addDependsOn             bool
	exportDeprecated         bool
	exportComputed           bool
	exportOmitUnresolvedRefs bool
	ignoreCyclicDeps         bool
	includeStateFile         bool
	logPermissionErrors      bool
	splitFilesByResource     bool
}

func configureExporterType(ctx context.Context, d *schema.ResourceData, gre *GenesysCloudResourceExporter, filterType ExporterFilterType) {
	switch filterType {
	case LegacyInclude:
		var filter []string
		if resourceTypes, ok := d.GetOk("resource_types"); ok {
			filter = lists.InterfaceListToStrings(resourceTypes.([]interface{}))
			gre.filterList = &filter
		}

		//Setting up the resource type filter
		gre.resourceTypeFilter = IncludeFilterByResourceType //Setting up the resource type filter
		gre.resourceFilter = FilterResourceByLabel           //Setting up the resource filters
	case IncludeResources:
		var filter []string
		if resourceTypes, ok := d.GetOk("include_filter_resources"); ok {
			filter = lists.InterfaceListToStrings(resourceTypes.([]interface{}))
			gre.filterList = &filter
		}

		//Setting up the resource type filter
		gre.resourceTypeFilter = IncludeFilterByResourceType //Setting up the resource type filter
		gre.resourceFilter = IncludeFilterResourceByRegex    //Setting up the resource filters
	case IncludeResourcesById:
		var filter []string
		if resourceTypes, ok := d.GetOk("include_filter_resources_by_id"); ok {
			filter = lists.InterfaceListToStrings(resourceTypes.([]interface{}))
			gre.filterList = &filter
		}

		//Setting up the resource type filter
		gre.resourceTypeFilter = IncludeFilterByResourceType //Setting up the resource type filter
		gre.resourceFilter = FilterResourceById              //Setting up the resource filters
	case ExcludeResources:
		var filter []string
		if resourceTypes, ok := d.GetOk("exclude_filter_resources"); ok {
			filter = lists.InterfaceListToStrings(resourceTypes.([]interface{}))
			gre.filterList = &filter
		}

		//Setting up the resource type filter
		gre.resourceTypeFilter = ExcludeFilterByResourceType //Setting up the resource type filter
		gre.resourceFilter = ExcludeFilterResourceByRegex    //Setting up the resource filters
	}
}

func NewGenesysCloudResourceExporter(ctx context.Context, d *schema.ResourceData, meta interface{}, filterType ExporterFilterType, exporterDependencyResolutionDecision ExporterDependencyResolutionDecision) (*GenesysCloudResourceExporter, diag.Diagnostics) {
	if providerResources == nil {
		providerResources, providerDataSources = rRegistrar.GetResources()
	}
	gre := &GenesysCloudResourceExporter{
		exportFormat:             identifyExportFormat(d),
		splitFilesByResource:     d.Get("split_files_by_resource").(bool),
		logPermissionErrors:      d.Get("log_permission_errors").(bool),
		exportComputed:           d.Get("export_computed").(bool),
		exportDeprecated:         d.Get("export_deprecated").(bool),
		exportOmitUnresolvedRefs: d.Get("export_omit_unresolved_refs").(bool),
		addDependsOn:             computeDependsOn(d.Get("enable_dependency_resolution").(bool), exporterDependencyResolutionDecision),
		filterType:               filterType,
		includeStateFile:         d.Get("include_state_file").(bool),
		ignoreCyclicDeps:         d.Get("ignore_cyclic_deps").(bool),
		version:                  meta.(*provider.ProviderMeta).Version,
		providerRegistry:         meta.(*provider.ProviderMeta).Registry,
		provider:                 provider.New(meta.(*provider.ProviderMeta).Version, providerResources, providerDataSources)(),
		d:                        d,
		ctx:                      ctx,
		meta:                     meta,
		maxConcurrentOps:         d.Get("max_concurrent_threads").(int), // Default to 10 concurrent operations
		resourceErrors:           make(map[string][]ResourceErrorInfo),
	}

	// Only fall back to provider's MaxClients if max_concurrent_threads was not explicitly set
	if gre.maxConcurrentOps <= 0 {
		if providerMeta, ok := meta.(*provider.ProviderMeta); ok && providerMeta.MaxClients > 0 {
			gre.maxConcurrentOps = providerMeta.MaxClients
		}
	}

	err := gre.setUpExportDirPath()
	if err != nil {
		return nil, err
	}

	gre.setupDataSource()

	//Setting up the filter
	configureExporterType(ctx, d, gre, filterType)
	return gre, nil
}

// NewThreadSafeGenesysCloudResourceExporter creates a new exporter with thread-safe features
func NewThreadSafeGenesysCloudResourceExporter(d *schema.ResourceData, ctx context.Context, meta interface{}, provider *schema.Provider, exporters *map[string]*resourceExporter.ResourceExporter) *GenesysCloudResourceExporter {
	exporter := &GenesysCloudResourceExporter{
		configExporter:           nil,                         // Will be set later based on export format
		filterType:               LegacyInclude,               // Default value
		resourceTypeFilter:       IncludeFilterByResourceType, // Default value
		resourceFilter:           FilterResourceByLabel,       // Default value
		filterList:               &[]string{},
		exportFormat:             d.Get("export_format").(string),
		splitFilesByResource:     d.Get("split_files_by_resource").(bool),
		logPermissionErrors:      d.Get("log_permission_errors").(bool),
		addDependsOn:             d.Get("add_depends_on").(bool),
		replaceWithDatasource:    []string{},
		includeStateFile:         d.Get("include_state_file").(bool),
		version:                  d.Get("version").(string),
		providerRegistry:         d.Get("provider_registry").(string),
		provider:                 provider,
		exportDirPath:            d.Get("export_dir_path").(string),
		exporters:                exporters,
		resources:                []resourceExporter.ResourceInfo{},
		resourceTypesMaps:        make(map[string]ResourceJSONMaps),
		dataSourceTypesMaps:      make(map[string]ResourceJSONMaps),
		unresolvedAttrs:          []unresolvableAttributeInfo{},
		d:                        d,
		ctx:                      ctx,
		meta:                     meta,
		dependsList:              make(map[string][]string),
		buildSecondDeps:          make(map[string][]string),
		exMutex:                  sync.RWMutex{},
		cyclicDependsList:        []string{},
		ignoreCyclicDeps:         d.Get("ignore_cyclic_dependencies").(bool),
		flowResourcesList:        []string{},
		exportComputed:           d.Get("export_computed").(bool),
		exportOmitUnresolvedRefs: d.Get("export_omit_unresolved_refs").(bool),
		maxConcurrentOps:         10, // Default to 10 concurrent operations
		resourceErrors:           make(map[string][]ResourceErrorInfo),
	}

	// Set max concurrent operations based on configuration if available
	if maxClients, ok := d.GetOk("max_concurrent_operations"); ok {
		exporter.maxConcurrentOps = maxClients.(int)
	}

	return exporter
}

func identifyExportFormat(d *schema.ResourceData) string {
	if d.Get("export_as_hcl").(bool) {
		return formatHCL
	}
	return strings.ToLower(d.Get("export_format").(string))
}

func computeDependsOn(enableDependencyResolution bool, exporterDependencyResolutionDecision ExporterDependencyResolutionDecision) bool {
	return enableDependencyResolution && bool(exporterDependencyResolutionDecision)
}

func (g *GenesysCloudResourceExporter) Export() (diagErr diag.Diagnostics) {
	// Step #1 Retrieve the exporters we are have registered and have been requested by the user
	tflog.Info(g.ctx, "Retrieving exporters")
	g.resourceErrors = make(map[string][]ResourceErrorInfo)

	diagErr = append(diagErr, g.retrieveExporters()...)
	if diagErr.HasError() {
		tflog.Error(g.ctx, fmt.Sprintf("Failed to retrieve exporters: %v", diagErr))
		return diagErr
	}
	// Step #2 Retrieve all the individual resources we are going to export
	diagErr = append(diagErr, g.retrieveSanitizedResourceMaps()...)
	if diagErr.HasError() {
		return diagErr
	}

	if !g.d.Get("use_legacy_architect_flow_exporter").(bool) {
		currentFlowExporter := (*g.exporters)[architectFlow.ResourceType]

		if currentFlowExporter != nil && len(currentFlowExporter.SanitizedResourceMap) > 0 {
			newFlowExporter := resourceExporter.GetNewFlowResourceExporter()

			newFlowExporter.SetSanitizedResourceMap(currentFlowExporter.GetSanitizedResourceMap())
			(*g.exporters)[architectFlow.ResourceType] = newFlowExporter
			tflog.Info(g.ctx, fmt.Sprintf("Replaced flow exporter with new exporter preserving %d flow resources in SanitizedResourceMap", len(currentFlowExporter.SanitizedResourceMap)))
		}
	}

	// Step #3 Retrieve the individual genesys cloud object instances
	diagErr = append(diagErr, g.retrieveGenesysCloudObjectInstances()...)
	if diagErr.HasError() {
		return diagErr
	}

	// Step #4 export dependent resources for the flows
	diagErr = append(diagErr, g.buildAndExportDependsOnResourcesForFlows()...)
	if diagErr.HasError() {
		return diagErr
	}

	// Step #5 Convert the Genesys Cloud resources to neutral format (e.g. map of maps)
	diagErr = append(diagErr, g.buildResourceConfigMap()...)
	if diagErr.HasError() {
		return diagErr
	}

	// Step #6 export dependents for other resources
	diagErr = append(diagErr, g.buildAndExportDependentResources()...)
	if diagErr.HasError() {
		return diagErr
	}

	// Step #6.5 Apply excluded attributes to the final config maps.
	// This is done here as a final pass because during dependency resolution
	// (enable_dependency_resolution=true), resource types may be discovered
	// after the initial populateConfigExcluded call, meaning their exclusions
	// were never applied to the exporter instances used during sanitization.
	diagErr = append(diagErr, g.removeUserDefinedExcludedAttributesFromConfigMaps()...)

	// Step #6.6 Make users that share a DID with an IVR depend on that IVR, so the IVR is created first.
	// This runs after exclude_attributes is applied, so excluded dnis or addresses are not matched.
	diagErr = append(diagErr, g.addSharedDidDependencies()...)

	// Step #7 Write the terraform state file along with either the HCL or JSON
	diagErr = append(diagErr, g.generateOutputFiles()...)
	if diagErr.HasError() {
		return diagErr
	}

	// step #8 Verify the terraform state file with Exporter Resources
	diagErr = append(diagErr, g.verifyTerraformState()...)

	// step #9 Report any resources that errored
	if len(g.resourceErrors) > 0 {
		var timeoutErrorsTotalLen, otherErrorsTotalLen int
		var errorSummary strings.Builder
		errorSummary.WriteString("WARNING: Some resources encountered errors during export:\n")

		for resType, errors := range g.resourceErrors {
			var timeoutCount, otherCount int
			errorSummary.WriteString(fmt.Sprintf("  %s: %d resources\n", resType, len(errors)))

			// Count timeouts vs other errors
			for _, errorInfo := range errors {
				if errorInfo.IsTimeout {
					timeoutCount++
					timeoutErrorsTotalLen++
				} else {
					otherCount++
					otherErrorsTotalLen++
				}
			}

			errorSummary.WriteString(fmt.Sprintf("  - Timeout errors: %d\n", timeoutCount))
			errorSummary.WriteString(fmt.Sprintf("  - Other errors: %d\n", otherCount))

			// List individual errors
			for _, errorInfo := range errors {
				errorType := "Error"
				if errorInfo.IsTimeout {
					errorType = "Timeout"
				}
				errorSummary.WriteString(fmt.Sprintf("    - %s: %s (%s) - %v\n",
					errorType, errorInfo.ResourceLabel, errorInfo.ResourceID, errorInfo.ErrorMessage))
			}
		}

		tflog.Warn(g.ctx, errorSummary.String())

		// Write JSON error data
		jsonFilepath := filepath.Join(g.exportDirPath, "export_errors.json")
		jsonData, err := json.MarshalIndent(g.resourceErrors, "", "  ")
		if err == nil {
			diagErr = append(diagErr, files.WriteToFile(jsonData, jsonFilepath)...)
			tflog.Info(g.ctx, fmt.Sprintf("Export errors written to %s", jsonFilepath))
		}

		// Add a warning diagnostic
		if timeoutErrorsTotalLen > 0 {
			diagErr = append(diagErr, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("%d resources were not exported due to timeouts. Consider increasing the token_pool_size and/or token_acquire_timeout provider configs.", timeoutErrorsTotalLen),
				Detail:   fmt.Sprintf("See %s for details", jsonFilepath),
			})
		}

		if otherErrorsTotalLen > 0 {
			diagErr = append(diagErr, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("%d resources encountered non-timeout errors during export.", otherErrorsTotalLen),
				Detail:   fmt.Sprintf("See %s for details", jsonFilepath),
			})
		}
	} else {
		tflog.Info(g.ctx, "Export completed successfully with no errors")
	}
	return diagErr
}

func (g *GenesysCloudResourceExporter) setUpExportDirPath() (diagErr diag.Diagnostics) {
	tflog.Info(g.ctx, "Setting up export directory path")

	g.exportDirPath, diagErr = getDirPath(g.d)
	if diagErr != nil {
		return diagErr
	}

	return nil
}

func (g *GenesysCloudResourceExporter) setupDataSource() {
	if replaceWithDatasource, ok := g.d.GetOk("replace_with_datasource"); ok {
		dataSourceList := lists.InterfaceListToStrings(replaceWithDatasource.([]interface{}))
		g.replaceWithDatasource = dataSourceList
	}
	SetDataSourceExports()
	g.replaceWithDatasource = append(g.replaceWithDatasource, DataSourceExports...)
}

// retrieveExporters will return a list of all the registered exporters. If the resource_type on the exporter contains any elements, only the defined
// elements in the resource_type attribute will be returned.
func (g *GenesysCloudResourceExporter) retrieveExporters() (diagErr diag.Diagnostics) {
	tflog.Debug(g.ctx, "Retrieving exporters list")
	exports := resourceExporter.GetResourceExporters()

	// Thread-safe read of filterList
	g.filterListMutex.RLock()
	filterList := g.filterList
	g.filterListMutex.RUnlock()

	tflog.Trace(g.ctx, fmt.Sprintf("Retrieving exporters filtered list %v", filterList))

	if g.resourceTypeFilter != nil && filterList != nil {
		exports = g.resourceTypeFilter(exports, *filterList)
	}

	// Remove deprecated resource types if export_deprecated is false
	if !g.exportDeprecated {
		for resourceType := range exports {
			if res, ok := providerResources[resourceType]; ok && res.DeprecationMessage != "" {
				tflog.Info(g.ctx, fmt.Sprintf("Excluding deprecated resource type '%s' from export", resourceType))
				delete(exports, resourceType)
			}
		}
	}

	// Thread-safe update of exporters
	g.exportersMutex.Lock()
	g.exporters = &exports
	g.exportersMutex.Unlock()

	// Assign excluded attributes to the config Map
	if excludedAttrs, ok := g.d.GetOk("exclude_attributes"); ok {
		if diagErr := g.populateConfigExcluded(*g.exporters, lists.InterfaceListToStrings(excludedAttrs.([]interface{}))); diagErr != nil {
			return diagErr
		}
	}

	return nil
}

// Removes the ::resource_label from the resource_types list
func formatFilter(filter []string) []string {
	newFilter := make([]string, 0)
	for _, str := range filter {
		newFilter = append(newFilter, strings.Split(str, "::")[0])
	}
	return newFilter
}

// retrieveSanitizedResourceMaps will retrieve a list of all resources to be exported.  It will also apply a filter (e.g the :: ) and only return the specific Genesys Cloud
// resources that are specified via :: delimiter
func (g *GenesysCloudResourceExporter) retrieveSanitizedResourceMaps() (diagErr diag.Diagnostics) {
	tflog.Info(g.ctx, "Retrieving map of Genesys Cloud resources to export")
	var filter []string
	if exportableResourceTypes, ok := g.d.GetOk("resource_types"); ok {
		filter = lists.InterfaceListToStrings(exportableResourceTypes.([]interface{}))
	}

	if exportableResourceTypes, ok := g.d.GetOk("include_filter_resources"); ok {
		filter = lists.InterfaceListToStrings(exportableResourceTypes.([]interface{}))
	}

	if exportableResourceTypes, ok := g.d.GetOk("include_filter_resources_by_id"); ok {
		filter = lists.InterfaceListToStrings(exportableResourceTypes.([]interface{}))
	}

	if exportableResourceTypes, ok := g.d.GetOk("exclude_filter_resources"); ok {
		filter = lists.InterfaceListToStrings(exportableResourceTypes.([]interface{}))
	}

	newFilter := make([]string, 0)
	for _, f := range filter {
		if strings.Contains(f, "::") {
			newFilter = append(newFilter, f)
		}
	}

	//Retrieve a map of all objects we are going to build.  Apply the filter that will remove specific classes of an object
	log.Println("Building sanitized resource maps")
	diagErr = g.buildSanitizedResourceMaps(*g.exporters, newFilter, g.logPermissionErrors)
	if diagErr.HasError() {
		return diagErr
	}

	//Check to see if we found any exporters.  If we did find the exporter
	if len(*g.exporters) == 0 {
		diagErr = append(diagErr, diag.Errorf("No valid resource types to export.")...)
		return diagErr
	}

	return diagErr
}

// retrieveGenesysCloudObjectInstances will take a list of exporters and then return the actual terraform Genesys Cloud data
func (g *GenesysCloudResourceExporter) retrieveGenesysCloudObjectInstances() diag.Diagnostics {
	tflog.Info(g.ctx, "Starting to retrieve Genesys Cloud objects from Genesys Cloud")

	// Thread-safe read of exporters
	g.exportersMutex.RLock()
	exportersCopy := make(map[string]*resourceExporter.ResourceExporter)
	for k, v := range *g.exporters {
		exportersCopy[k] = v
	}
	exportersLen := len(*g.exporters)
	g.exportersMutex.RUnlock()

	tflog.Info(g.ctx, fmt.Sprintf("Number of exporters to process: %d", exportersLen))

	// Log all exporter types being processed
	for resType, exporter := range exportersCopy {
		tflog.Debug(g.ctx, fmt.Sprintf("Exporter for %s has %d resources in SanitizedResourceMap", resType, len(exporter.SanitizedResourceMap)))
	}

	// Retrieves data on each individual Genesys Cloud object from each registered exporter

	// Buffer error channel to prevent goroutine leaks or deadlocks
	errorChan := make(chan diag.Diagnostics, exportersLen)
	wgDone := make(chan bool)
	var wg sync.WaitGroup

	ctx, cancel := context.WithCancel(g.ctx)
	defer cancel()
	tflog.Trace(g.ctx, "Created context with cancellation")

	// Track successful and failed resource types
	var successfulTypes []string
	var failedTypes []string
	var statsMutex sync.Mutex

	maxConcurrentOps := g.maxConcurrentOps
	if maxConcurrentOps <= 0 {
		maxConcurrentOps = 10
	}
	sem := make(chan struct{}, maxConcurrentOps)

	// We use concurrency here to spin off each exporter type and getting the data
	for resType, exporter := range exportersCopy {
		tflog.Debug(g.ctx, fmt.Sprintf("Starting processing for resource type: %s", resType))
		wg.Add(1)
		go func(resType string, exporter *resourceExporter.ResourceExporter) {
			defer wg.Done()
			tflog.Trace(g.ctx, fmt.Sprintf("Starting goroutine for resource type: %s", resType))

			// Acquire semaphore
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				tflog.Warn(g.ctx, fmt.Sprintf("Context cancelled while acquiring semaphore for resource type: %s", resType))
				return
			}

			tflog.Debug(g.ctx, fmt.Sprintf("Getting exported resources for [%s]", resType))
			typeResources, err := g.getResourcesForType(resType, g.provider, exporter, g.meta)

			if err != nil {
				tflog.Error(g.ctx, fmt.Sprintf("Error getting resources for type %s: %v", resType, err))

				// Track failed resource type
				statsMutex.Lock()
				failedTypes = append(failedTypes, resType)
				statsMutex.Unlock()

				select {
				case <-ctx.Done():
					tflog.Warn(g.ctx, fmt.Sprintf("Context cancelled while handling error for %s", resType))
				case errorChan <- err:
					tflog.Trace(g.ctx, fmt.Sprintf("Successfully sent error to channel for resource type: %s", resType))
				default:
					tflog.Error(g.ctx, fmt.Sprintf("Could not send error to channel for resource type: %s (channel full)", resType))
				}
				cancel()
				return
			}

			tflog.Info(g.ctx, fmt.Sprintf("Successfully retrieved %d resources for type %s", len(typeResources), resType))

			// Use thread-safe method to add resources
			if len(typeResources) > 0 {
				g.addResources(typeResources)
				tflog.Debug(g.ctx, fmt.Sprintf("Successfully added %d resources for type %s to global resources list", len(typeResources), resType))

				// Track successful resource type
				statsMutex.Lock()
				successfulTypes = append(successfulTypes, resType)
				statsMutex.Unlock()
			} else {
				tflog.Warn(g.ctx, fmt.Sprintf("No resources found for type %s", resType))
			}

			tflog.Debug(g.ctx, fmt.Sprintf("Completed processing for resource type: %s", resType))
		}(resType, exporter)
	}

	tflog.Trace(g.ctx, "Started all goroutines, waiting for completion")

	go func() {
		wg.Wait()
		tflog.Info(g.ctx, "All resource type exports completed")
		close(wgDone)
	}()

	// Wait until either WaitGroup is done or an error is received
	select {
	case <-wgDone:
		tflog.Info(g.ctx, "Successfully retrieved all Genesys Cloud object instances")
		tflog.Info(g.ctx, fmt.Sprintf("Summary - Successful types: %v", successfulTypes))
		tflog.Info(g.ctx, fmt.Sprintf("Summary - Failed types: %v", failedTypes))
		tflog.Info(g.ctx, fmt.Sprintf("Summary - Total successful: %d, Total failed: %d", len(successfulTypes), len(failedTypes)))
		return nil
	case err := <-errorChan:
		tflog.Error(g.ctx, fmt.Sprintf("Error received from channel: %v", err))

		// Give other goroutines a chance to clean up
		go func() {
			<-wgDone // Wait for all goroutines to finish
			tflog.Trace(g.ctx, "All goroutines finished after error")
		}()

		tflog.Error(g.ctx, fmt.Sprintf("Returning error retrieving cloud object instances: %v", err))
		return err
	}
}

// buildResourceConfigMap Builds a map of all the Terraform resources data returned for each resource
func (g *GenesysCloudResourceExporter) buildResourceConfigMap() (diagnostics diag.Diagnostics) {
	tflog.Info(g.ctx, "Build Genesys Cloud Resources Map")

	// Initialize maps using thread-safe methods
	g.setResourceTypesMaps(make(map[string]ResourceJSONMaps))
	g.setDataSourceTypesMaps(make(map[string]ResourceJSONMaps))

	// Get resources using thread-safe method
	resources := g.getResources()

	// Initialize channels for results and errors
	type resourceResult struct {
		resource     resourceExporter.ResourceInfo
		configMap    util.JsonMap
		isDataSource bool
		diagnostics  diag.Diagnostics
	}

	resultChan := make(chan resourceResult, len(resources))
	errorChan := make(chan diag.Diagnostics, len(resources))

	// Initialize semaphore to limit concurrent operations
	// Use a default value if maxConcurrentOps is not set (0)
	maxConcurrentOps := g.maxConcurrentOps
	if maxConcurrentOps <= 0 {
		maxConcurrentOps = 10 // Default to 10 concurrent operations
	}
	semaphore := make(chan struct{}, maxConcurrentOps)

	// Initialize wait group
	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(g.ctx)
	defer cancel()

	for _, resource := range resources {

		wg.Add(1)
		go func(resource resourceExporter.ResourceInfo) {
			defer wg.Done()

			// Acquire semaphore
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				return
			}

			var result resourceResult
			result.resource = resource

			// 1. Get instance state as JSON Map
			jsonResult, diagErr := g.instanceStateToMap(resource.State, resource.CtyType)
			if diagErr != nil {
				select {
				case errorChan <- diagErr:
				case <-ctx.Done():
				}
				return
			}

			// 2. Determine if instance is a data source
			result.isDataSource = g.isDataSource(resource.Type, resource.BlockLabel, resource.OriginalLabel)

			// 3. Convert the instance state to a map
			configMap := maps.Clone(jsonResult)

			// 4. Remove schema-based excluded attributes (computed, read-only, deprecated) recursively
			// We do this before sanitization to remove any attributes that need removed. The sanitization function
			// will correctly handle these attributes and not add extra entries to dependency resolution
			if g.provider != nil {
				if resSchema := g.provider.ResourcesMap[resource.Type]; resSchema != nil {
					schemaExcluded := g.collectSchemaBasedExcludedAttributes(resource.Type, resSchema.Schema, "")
					if len(schemaExcluded) > 0 {
						removeExcludedAttrsFromMap(configMap, schemaExcluded, "")
					}
				}
			}

			// 5. Sanitize the config map
			unresolvableAttrs, _ := g.sanitizeConfigMap(resource, configMap, "", *g.exporters, g.includeStateFile, g.exportFormat, true)
			if len(unresolvableAttrs) > 0 {
				g.addUnresolvedAttrs(unresolvableAttrs)
			}

			// 5.5. When computed attributes are being excluded (export_computed=false), a nested
			// block can be left with all of its fields nil: its computed fields were excluded and
			// its remaining user fields held zero values that sanitization nil'd out. Such a block
			// would render as an empty `foo {}` shell, which is confusing (a user may think a value
			// is required) and carries no information. Remove blocks whose fields are ALL nil.
			//
			// This deliberately treats only all-nil blocks as empty. Attributes preserved by
			// AllowEmptyArrays are set to a non-nil empty slice ([]interface{}{}) during sanitization,
			// so a block retaining such an attribute is NOT all-nil and is correctly kept. Gated to
			// export_computed=false so the default (export_computed=true) output is unchanged.
			// See GitHub issue #2417.
			if !g.exportComputed {
				removeAllNilNestedBlocks(configMap)
			}

			// 6. Handle custom write attributes (i.e. exporting files like prompts, flows, scripts, etc)
			if !result.isDataSource {
				diagErr = g.customWriteAttributes(configMap, resource)
				if diagErr != nil && diagErr.HasError() {
					result.diagnostics = diagErr
				}
			}

			// 6. Set resulting configMap and return on the results channel
			result.configMap = configMap
			select {
			case resultChan <- result:
			case <-ctx.Done():
				return
			}
		}(resource)
	}

	go func() {
		wg.Wait()
		close(resultChan)
		close(errorChan)
	}()

	// Collect results and handle errors
	var allDiagnostics diag.Diagnostics

	// Process errors first
	for diagErr := range errorChan {
		allDiagnostics = append(allDiagnostics, diagErr...)
		if allDiagnostics.HasError() {
			cancel()
			return allDiagnostics
		}
	}

	// Now process successful results
	for result := range resultChan {
		if result.diagnostics != nil && result.diagnostics.HasError() {
			allDiagnostics = append(allDiagnostics, result.diagnostics...)
			return allDiagnostics
		}

		// Handling duplicate block labels
		// Ensure the maps are instantiated
		if result.isDataSource {
			dataSourceMaps := g.getDataSourceTypesMaps()
			if dataSourceMaps[result.resource.Type] == nil {
				dataSourceMaps[result.resource.Type] = make(ResourceJSONMaps)
			}
			g.setDataSourceTypesMaps(dataSourceMaps)
		} else {
			resourceMaps := g.getResourceTypesMaps()
			if resourceMaps[result.resource.Type] == nil {
				resourceMaps[result.resource.Type] = make(ResourceJSONMaps)
			}
			g.setResourceTypesMaps(resourceMaps)
		}
		// Theoretically this should only ever occur when using the Original Sanitizer as it doesn't have guaranteed
		// uniqueness for generating the block labels. See resource_name_sanitizer_test.go
		resourceMaps := g.getResourceTypesMaps()
		dataSourceMaps := g.getDataSourceTypesMaps()
		if len(resourceMaps[result.resource.Type][result.resource.BlockLabel]) > 0 || len(dataSourceMaps[result.resource.Type][result.resource.BlockLabel]) > 0 {
			algorithm := fnv.New32()
			algorithm.Write([]byte(uuid.NewString()))
			// The _BRCM prefix is meant to be an identifier so we can tell that the hash was generated here and not in the sanitizer.
			result.resource.BlockLabel = result.resource.BlockLabel + "_BRCM" + strconv.FormatUint(uint64(algorithm.Sum32()), 10)
			g.updateSanitizeMap(*g.exporters, result.resource)
		}

		// Add the resource to the appropriate map (thread-safe)
		if result.isDataSource {
			g.addToDataSourceMaps(result.resource.Type, result.resource.BlockLabel, result.configMap)
		} else {
			g.addToResourceMaps(result.resource.Type, result.resource.BlockLabel, result.configMap)
		}
	}

	tflog.Info(g.ctx, fmt.Sprintf("Successfully built resource config map with %d resources", len(resources)))
	return allDiagnostics
}

// Helper methods for thread-safe map updates
func (g *GenesysCloudResourceExporter) addToResourceMaps(resourceType, blockLabel string, configMap util.JsonMap) {
	g.resourceTypesMapsMutex.Lock()
	defer g.resourceTypesMapsMutex.Unlock()

	if g.resourceTypesMaps[resourceType] == nil {
		g.resourceTypesMaps[resourceType] = make(ResourceJSONMaps)
	}
	g.resourceTypesMaps[resourceType][blockLabel] = configMap
}

func (g *GenesysCloudResourceExporter) addToDataSourceMaps(resourceType, blockLabel string, configMap util.JsonMap) {
	g.dataSourceTypesMapsMutex.Lock()
	defer g.dataSourceTypesMapsMutex.Unlock()

	if g.dataSourceTypesMaps[resourceType] == nil {
		g.dataSourceTypesMaps[resourceType] = make(ResourceJSONMaps)
	}
	g.dataSourceTypesMaps[resourceType][blockLabel] = configMap
}

func (g *GenesysCloudResourceExporter) customWriteAttributes(jsonResult util.JsonMap,
	resource resourceExporter.ResourceInfo) (diagnostics diag.Diagnostics) {
	// Thread-safe read of exporters
	g.exportersMutex.RLock()
	exportersCopy := make(map[string]*resourceExporter.ResourceExporter)
	for k, v := range *g.exporters {
		exportersCopy[k] = v
	}
	g.exportersMutex.RUnlock()

	exporters := exportersCopy

	if resourceFilesWriterFunc := exporters[resource.Type].CustomFileWriter.RetrieveAndWriteFilesFunc; resourceFilesWriterFunc != nil {
		exportDir, getFilePathDiags := getFilePath(g.d, "")
		diagnostics = append(diagnostics, getFilePathDiags...)
		if diagnostics.HasError() {
			return
		}

		maxRetries := 3
		var lastErr error
		for attempt := 0; attempt < maxRetries; attempt++ {
			if err := resourceFilesWriterFunc(resource.State.ID, exportDir, exporters[resource.Type].CustomFileWriter.SubDirectory, jsonResult, g.meta, resource); err != nil {
				lastErr = err
				if attempt < maxRetries-1 {
					backoff := time.Duration(1<<attempt) * time.Second
					tflog.Warn(g.ctx, fmt.Sprintf("RetrieveAndWriteFilesFunc failed for resource type %s and id %s (attempt %d/%d). Retrying in %v. Error: %v", resource.Type, resource.State.ID, attempt+1, maxRetries, backoff, err))
					time.Sleep(backoff)
				}
			} else {
				lastErr = nil
				break
			}
		}
		if lastErr != nil {
			tflog.Error(g.ctx, fmt.Sprintf("An error has occurred while trying invoking the RetrieveAndWriteFilesFunc for resource type %s and id %s after %d attempts: %v", resource.Type, resource.State.ID, maxRetries, lastErr))
			diagnostics = append(diagnostics, diag.Diagnostic{
				Severity: diag.Error,
				Summary:  fmt.Sprintf("Failed to invoke %s custom resolver method.", resource.Type),
				Detail:   lastErr.Error(),
			})
		}
	}

	return diagnostics
}

func (g *GenesysCloudResourceExporter) updateInstanceStateAttributes(jsonResult util.JsonMap, resource resourceExporter.ResourceInfo) {
	for attr, val := range jsonResult {
		if valStr, ok := val.(string); ok {
			// Directly add string attribute for rest of the flows
			resource.State.Attributes[attr] = valStr
		}
	}
}

func (g *GenesysCloudResourceExporter) updateSanitizeMap(exporters map[string]*resourceExporter.ResourceExporter, //Map of all of the exporters
	resource resourceExporter.ResourceInfo) {
	if exporters[resource.Type] != nil {
		// Get the sanitized label from the ID returned as a reference expression
		if idMetaMap := exporters[resource.Type].SanitizedResourceMap; idMetaMap != nil {
			if meta := idMetaMap[resource.State.ID]; meta != nil && meta.BlockLabel != "" {
				meta.BlockLabel = resource.BlockLabel
				meta.OriginalLabel = resource.OriginalLabel
			}
		}
	}
}

func (g *GenesysCloudResourceExporter) instanceStateToMap(state *terraform.InstanceState, ctyType cty.Type) (util.JsonMap, diag.Diagnostics) {
	stateVal, err := schema.StateValueFromInstanceState(state, ctyType)
	if err != nil {
		return nil, diag.FromErr(err)
	}

	jsonMap, err := schema.StateValueToJSONMap(stateVal, ctyType)

	if err != nil {
		return nil, diag.FromErr(err)
	}
	return jsonMap, nil
}

// generateOutputFiles is used to generate the tfStateFile and either the tf export or the json based export
func (g *GenesysCloudResourceExporter) generateOutputFiles() (diags diag.Diagnostics) {

	if g.resourceTypesMaps == nil || g.dataSourceTypesMaps == nil {
		return diag.Errorf("required fields resourceTypesMaps or dataSourceTypesMaps are nil")
	}

	// Ensure export directory exists and is writable
	if err := os.MkdirAll(g.exportDirPath, 0755); err != nil {
		return diag.FromErr(err)
	}

	if g.includeStateFile {
		var providerResources map[string]*schema.Resource
		if g.provider != nil {
			providerResources = g.provider.ResourcesMap
		}
		t, err := NewTFStateWriter(g.ctx, g.resources, g.d, g.providerRegistry, providerResources)
		if err != nil {
			return diag.FromErr(err)
		}

		diags = append(diags, t.writeTfState()...)
		if diags.HasError() {
			return diags
		}
	}

	if g.matchesExportFormat(formatHCL, formatJSONHCL) {
		// All workers that write attributesDecoded have finished by now (buildResourceConfigMap waits for them).
		g.attributesDecodedMutex.Lock()
		decoded := g.attributesDecoded
		g.attributesDecodedMutex.Unlock()
		hclExporter := NewHClExporter(g.resourceTypesMaps, g.dataSourceTypesMaps, g.unresolvedAttrs, g.providerRegistry, g.version, g.exportDirPath, g.splitFilesByResource, decoded)
		diags = append(diags, hclExporter.exportHCLConfig()...)
	}

	if g.matchesExportFormat(formatJSON, formatJSONHCL) {
		jsonExporter := NewJsonExporter(g.resourceTypesMaps, g.dataSourceTypesMaps, g.unresolvedAttrs, g.providerRegistry, g.version, g.exportDirPath, g.splitFilesByResource)
		diags = append(diags, jsonExporter.exportJSONConfig()...)
	}

	if diags != nil && diags.HasError() {
		return diags
	}

	// Thread-safe read of cyclicDependsList
	g.cyclicDependsListMutex.Lock()
	cyclicDependsListCopy := make([]string, 0)
	if g.cyclicDependsList != nil {
		cyclicDependsListCopy = make([]string, len(g.cyclicDependsList))
		copy(cyclicDependsListCopy, g.cyclicDependsList)
	}
	g.cyclicDependsListMutex.Unlock()

	if len(cyclicDependsListCopy) > 0 {
		diags = append(diags, files.WriteToFile([]byte(strings.Join(cyclicDependsListCopy, "\n")), filepath.Join(g.exportDirPath, "cyclicDepends.txt"))...)
		if diags.HasError() {
			return diags
		}
	}

	diags = append(diags, g.generateZipForExporter()...)
	return diags
}

func (g *GenesysCloudResourceExporter) generateZipForExporter() diag.Diagnostics {
	zipFileName := filepath.Join(g.exportDirPath, "..", "archive_genesyscloud_tf_export"+uuid.NewString()+".zip")
	if compress := g.d.Get("compress").(bool); compress { //if true, compress directory name of where the export is going to occur
		// read all the files
		var files []fileMeta
		ferr := filepath.Walk(g.exportDirPath, func(path string, info os.FileInfo, ferr error) error {
			files = append(files, fileMeta{Path: path, IsDir: info.IsDir()})
			return nil
		})
		if ferr != nil {
			return diag.Errorf("Failed to fetch file path %s", ferr)
		}
		// create a zip
		archive, ferr := os.Create(zipFileName)
		if ferr != nil {
			return diag.Errorf("Failed to create zip %s", ferr)
		}
		defer archive.Close()
		zipWriter := zip.NewWriter(archive)

		for _, f := range files {
			if !f.IsDir {
				fPath := f.Path

				w, ferr := zipWriter.Create(path.Base(fPath))
				if ferr != nil {
					return diag.Errorf("Failed to create base path for zip %s", ferr)
				}

				file, ferr := os.Open(f.Path)
				if ferr != nil {
					return diag.Errorf("Failed to open the original file %s", ferr)
				}
				defer file.Close()

				if _, ferr = io.Copy(w, file); ferr != nil {
					return diag.Errorf("Failed to copy the file to zip %s", ferr)
				}
			}
		}
		zipWriter.Close()
	}

	return nil
}

func (g *GenesysCloudResourceExporter) buildAndExportDependsOnResourcesForFlows() diag.Diagnostics {
	tflog.Info(g.ctx, "[buildAndExportDependsOnResourcesForFlows] Starting dependency resolution for flows")

	if g.addDependsOn {
		// Verify the dependency tracking index is operational before querying consumed resources.
		// Without this check, the API may return stale or incomplete dependency data.
		if diagErr := g.ensureDependencyTrackingOperational(); diagErr != nil {
			return diagErr
		}

		tflog.Debug(g.ctx, "[buildAndExportDependsOnResourcesForFlows] Dependency resolution enabled, processing dependencies")
		filterList, resources, err := g.processAndBuildDependencies()
		if err != nil {
			tflog.Error(g.ctx, fmt.Sprintf("[buildAndExportDependsOnResourcesForFlows] ERROR in processAndBuildDependencies: %v", err))
			return err
		}
		tflog.Info(g.ctx, fmt.Sprintf("[buildAndExportDependsOnResourcesForFlows] Processed dependencies: filterList size=%d, resources count=%d",
			len(filterList), len(resources)))

		if len(filterList) > 0 {
			tflog.Info(g.ctx, fmt.Sprintf("[buildAndExportDependsOnResourcesForFlows] Exporting %d dependent resources", len(filterList)))
			diagErr := g.exportDependentResources(filterList, resources)
			if diagErr != nil {
				tflog.Error(g.ctx, fmt.Sprintf("[buildAndExportDependsOnResourcesForFlows] ERROR in exportDependentResources: %v", diagErr))
				return diagErr
			}
			tflog.Info(g.ctx, "[buildAndExportDependsOnResourcesForFlows] Successfully exported dependent resources")
		} else {
			tflog.Debug(g.ctx, "[buildAndExportDependsOnResourcesForFlows] No dependent resources to export (filterList is empty)")
		}
		tflog.Info(g.ctx, "[buildAndExportDependsOnResourcesForFlows] Completed dependency resolution for flows")
		return nil
	}
	tflog.Debug(g.ctx, "[buildAndExportDependsOnResourcesForFlows] Dependency resolution disabled (addDependsOn=false)")
	return nil
}

// ensureDependencyTrackingOperational checks if the Architect dependency tracking index
// is in an OPERATIONAL state before querying consumed resources. If the index is not ready,
// it triggers a rebuild and polls until it becomes operational.
func (g *GenesysCloudResourceExporter) ensureDependencyTrackingOperational() diag.Diagnostics {
	sdkConfig := g.meta.(*provider.ProviderMeta).ClientConfig
	architectApi := platformclientv2.NewArchitectApiWithConfig(sdkConfig)

	status, _, err := architectApi.GetArchitectDependencytrackingBuild()
	if err != nil {
		tflog.Warn(g.ctx, fmt.Sprintf("Failed to check dependency tracking status: %v, proceeding anyway", err))
		return nil
	}

	if status != nil && status.Status != nil && *status.Status == "OPERATIONAL" {
		tflog.Info(g.ctx, "Dependency tracking index is OPERATIONAL")
		return nil
	}

	currentStatus := "unknown"
	if status != nil && status.Status != nil {
		currentStatus = *status.Status
	}
	tflog.Info(g.ctx, fmt.Sprintf("Dependency tracking index status is %s, triggering rebuild", currentStatus))

	_, err = architectApi.PostArchitectDependencytrackingBuild()
	if err != nil {
		tflog.Warn(g.ctx, fmt.Sprintf("Failed to trigger dependency tracking rebuild: %v, proceeding anyway", err))
		return nil
	}

	// Poll until OPERATIONAL with a timeout
	maxAttempts := 30
	for i := 0; i < maxAttempts; i++ {
		time.Sleep(10 * time.Second)

		status, _, err = architectApi.GetArchitectDependencytrackingBuild()
		if err != nil {
			tflog.Warn(g.ctx, fmt.Sprintf("Failed to get dependency tracking build status: %v, proceeding anyway", err))
			return nil
		}

		if status != nil && status.Status != nil {
			switch *status.Status {
			case "OPERATIONAL":
				tflog.Info(g.ctx, "Dependency tracking rebuild complete")
				return nil
			case "BUILDINITIALIZING", "BUILDINPROGRESS":
				tflog.Debug(g.ctx, fmt.Sprintf("Dependency tracking status: %s, waiting...", *status.Status))
				continue
			case "BUILDINCOMPLETE", "NOTBUILT":
				tflog.Warn(g.ctx, fmt.Sprintf("Dependency tracking rebuild failed with status: %s, proceeding anyway", *status.Status))
				return nil
			default:
				tflog.Warn(g.ctx, fmt.Sprintf("Unexpected dependency tracking status: %s, proceeding anyway", *status.Status))
				return nil
			}
		}
	}

	tflog.Warn(g.ctx, "Dependency tracking rebuild timed out, proceeding anyway")
	return nil
}

func (g *GenesysCloudResourceExporter) processAndBuildDependencies() (filters []string, resources resourceExporter.ResourceIDMetaMap, diagErr diag.Diagnostics) {
	tflog.Info(g.ctx, "[processAndBuildDependencies] Starting dependency processing for all resources")
	filterList := make([]string, 0)
	totalResources := make(resourceExporter.ResourceIDMetaMap)
	proxy := dependentconsumers.GetDependentConsumerProxy(nil)

	// Get initial state of dependsList
	g.dependsListMutex.RLock()
	initialDependsListSize := len(g.dependsList)
	initialDependsListKeys := make([]string, 0, initialDependsListSize)
	for k := range g.dependsList {
		initialDependsListKeys = append(initialDependsListKeys, k)
	}
	g.dependsListMutex.RUnlock()
	tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Initial dependsList state: %d entries, keys: %v", initialDependsListSize, initialDependsListKeys))

	retrieveDependentConsumers := func(resourceKeys resourceExporter.ResourceInfo) func(ctx context.Context, clientConfig *platformclientv2.Configuration) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, diag.Diagnostics) {
		return func(ctx context.Context, clientConfig *platformclientv2.Configuration) (resourceExporter.ResourceIDMetaMap, *resourceExporter.DependencyResource, []string, diag.Diagnostics) {
			proxy = dependentconsumers.GetDependentConsumerProxy(clientConfig)
			resources := make(resourceExporter.ResourceIDMetaMap)

			// Thread-safe read of flowResourcesList
			g.flowResourcesListMutex.RLock()
			flowResourcesListCopy := make([]string, len(g.flowResourcesList))
			copy(flowResourcesListCopy, g.flowResourcesList)
			g.flowResourcesListMutex.RUnlock()

			resources, dependsMap, totalFlowResources, err := proxy.GetDependentConsumers(ctx, resourceKeys, flowResourcesListCopy)

			if err != nil {
				return nil, nil, totalFlowResources, diag.Errorf("Failed to retrieve Dependent Flows %s: %s", resourceKeys.State.ID, err)
			}
			return resources, dependsMap, totalFlowResources, nil
		}
	}

	processedCount := 0
	skippedCount := 0

	// Thread-safe read of resources
	resourcesList := g.getResources()

	// Sort resources by ID to ensure deterministic processing order across runs.
	// Without this, the order depends on goroutine scheduling during resource retrieval,
	// which causes non-deterministic depends_on output.
	sort.Slice(resourcesList, func(i, j int) bool {
		return resourcesList[i].State.ID < resourcesList[j].State.ID
	})

	for _, resourceKeys := range resourcesList {
		tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Processing resource: type=%s, id=%s, label=%s", resourceKeys.Type, resourceKeys.State.ID, resourceKeys.BlockLabel))

		// Thread-safe read of flowResourcesList
		g.flowResourcesListMutex.RLock()
		flowResourcesListCopy := make([]string, len(g.flowResourcesList))
		copy(flowResourcesListCopy, g.flowResourcesList)
		g.flowResourcesListMutex.RUnlock()

		exists := util.StringExists(resourceKeys.State.ID, flowResourcesListCopy)
		if exists {
			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Skipping resource %s (already processed in flowResourcesList)", resourceKeys.State.ID))
			skippedCount++
			continue
		}

		// Data source flows and scripts are just referenced and not managed, so skip their dependencies.
		if (resourceKeys.Type == "genesyscloud_flow" || resourceKeys.Type == "genesyscloud_script") &&
			g.isDataSource(resourceKeys.Type, resourceKeys.BlockLabel, resourceKeys.OriginalLabel) {
			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Skipping dependency resolution for data source %s %s", resourceKeys.Type, resourceKeys.State.ID))
			skippedCount++
			continue
		}

		tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Retrieving dependencies for resource %s", resourceKeys.State.ID))
		resources, dependsStruct, flowResources, err := proxy.GetAllWithPooledClient(g.ctx, retrieveDependentConsumers(resourceKeys))

		// Thread-safe write of flowResourcesList
		g.flowResourcesListMutex.Lock()
		g.flowResourcesList = flowResources
		g.flowResourcesListMutex.Unlock()

		if err != nil {
			tflog.Error(g.ctx, fmt.Sprintf("[processAndBuildDependencies] ERROR retrieving dependencies for resource %s: %v", resourceKeys.State.ID, err))
			return nil, nil, err
		}

		if len(resources) > 0 && dependsStruct != nil {

			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Retrieved dependencies for resource %s: found %d dependent resources, dependsMap entries: %d",
				resourceKeys.State.ID, len(resources), len(dependsStruct.DependsMap)))
			// Thread-safe read of resources for retrieveExportResources
			resourcesListForExport := g.getResources()
			resourcesTobeExported := retrieveExportResources(resourcesListForExport, resources)
			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Resource %s: %d total dependencies, %d to be exported",
				resourceKeys.State.ID, len(resources), len(resourcesTobeExported)))

			for _, meta := range resourcesTobeExported {
				resource := strings.Split(meta.BlockLabel, "::::")
				filterList = append(filterList, fmt.Sprintf("%s::%s", resource[0], resource[1]))
			}

			// Log before merge - show current dependsList state for this resource
			g.dependsListMutex.RLock()
			beforeMergeSize := len(g.dependsList)
			beforeMergeKeys := make([]string, 0, beforeMergeSize)
			currentDependsListForResource, resourceExistsBefore := g.dependsList[resourceKeys.State.ID]
			beforeMergeFullState := make(map[string][]string)
			for k, v := range g.dependsList {
				beforeMergeKeys = append(beforeMergeKeys, k)
				beforeMergeFullState[k] = make([]string, len(v))
				copy(beforeMergeFullState[k], v)
			}
			g.dependsListMutex.RUnlock()

			if resourceExistsBefore {
				tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] BEFORE MERGE for resource %s: Current dependsList entry: %v",
					resourceKeys.State.ID, currentDependsListForResource))
			} else {
				tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] BEFORE MERGE for resource %s: No existing dependsList entry",
					resourceKeys.State.ID))
			}
			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] BEFORE MERGE for resource %s: Total dependsList has %d entries, keys: %v",
				resourceKeys.State.ID, beforeMergeSize, beforeMergeKeys))
			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Merging dependsMap for resource %s: %v", resourceKeys.State.ID, dependsStruct.DependsMap))

			// Log what we're about to merge for this specific resource
			if newDependsList, ok := dependsStruct.DependsMap[resourceKeys.State.ID]; ok {
				tflog.Info(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Resource %s: New dependsList to merge: %v (count=%d)",
					resourceKeys.State.ID, newDependsList, len(newDependsList)))
			}

			g.dependsListMutex.Lock()
			g.dependsList = stringmap.MergeMaps(g.dependsList, dependsStruct.DependsMap)

			// Log after merge - show updated dependsList state for this resource
			afterMergeSize := len(g.dependsList)
			afterMergeKeys := make([]string, 0, afterMergeSize)
			afterMergeDependsListForResource, resourceExistsAfter := g.dependsList[resourceKeys.State.ID]
			afterMergeFullState := make(map[string][]string)
			for k, v := range g.dependsList {
				afterMergeKeys = append(afterMergeKeys, k)
				afterMergeFullState[k] = make([]string, len(v))
				copy(afterMergeFullState[k], v)
			}
			g.dependsListMutex.Unlock()

			if resourceExistsAfter {
				tflog.Info(g.ctx, fmt.Sprintf("[processAndBuildDependencies] AFTER MERGE for resource %s: Updated dependsList entry: %v (count=%d)",
					resourceKeys.State.ID, afterMergeDependsListForResource, len(afterMergeDependsListForResource)))
			}
			tflog.Info(g.ctx, fmt.Sprintf("[processAndBuildDependencies] AFTER MERGE for resource %s: Total dependsList now has %d entries (was %d), keys: %v",
				resourceKeys.State.ID, afterMergeSize, beforeMergeSize, afterMergeKeys))

			// Log the complete dependsList state for this resource
			if len(afterMergeDependsListForResource) > 0 {
				tflog.Info(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Resource %s dependsList DETAIL: %v",
					resourceKeys.State.ID, afterMergeDependsListForResource))
			}

			if len(dependsStruct.CyclicDependsList) > 0 {
				tflog.Warn(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Cyclic dependencies for resource %s: %v",
					resourceKeys.State.ID, dependsStruct.CyclicDependsList))
			}
			// Thread-safe append to cyclicDependsList
			g.cyclicDependsListMutex.Lock()
			g.cyclicDependsList = append(g.cyclicDependsList, dependsStruct.CyclicDependsList...)
			g.cyclicDependsListMutex.Unlock()
			totalResources = stringmap.MergeSingularMaps(totalResources, resources)
			processedCount++
		} else {
			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies] Resource %s has no dependencies to process", resourceKeys.State.ID))
		}
	}

	// Final state - log complete dependsList for all resources
	g.dependsListMutex.RLock()
	finalDependsListSize := len(g.dependsList)
	finalDependsListKeys := make([]string, 0, finalDependsListSize)
	finalDependsListFullState := make(map[string][]string)
	for k, v := range g.dependsList {
		finalDependsListKeys = append(finalDependsListKeys, k)
		finalDependsListFullState[k] = make([]string, len(v))
		copy(finalDependsListFullState[k], v)
	}
	g.dependsListMutex.RUnlock()

	tflog.Info(g.ctx, fmt.Sprintf("[processAndBuildDependencies] COMPLETE: processed %d resources, skipped %d, final dependsList has %d entries (started with %d), keys: %v",
		processedCount, skippedCount, finalDependsListSize, initialDependsListSize, finalDependsListKeys))

	// Log the complete dependsList state for all resources
	tflog.Info(g.ctx, "[processAndBuildDependencies] FINAL dependsList STATE for all resources:")
	for k, v := range finalDependsListFullState {
		if len(v) > 0 {
			tflog.Info(g.ctx, fmt.Sprintf("[processAndBuildDependencies]   Resource %s dependsList: %v (count=%d)", k, v, len(v)))
		} else {
			tflog.Debug(g.ctx, fmt.Sprintf("[processAndBuildDependencies]   Resource %s dependsList: [] (empty)", k))
		}
	}

	// Thread-safe read of cyclicDependsList
	g.cyclicDependsListMutex.Lock()
	cyclicDependsListCopy := make([]string, len(g.cyclicDependsList))
	copy(cyclicDependsListCopy, g.cyclicDependsList)
	g.cyclicDependsListMutex.Unlock()

	if !g.ignoreCyclicDeps && len(cyclicDependsListCopy) > 0 {
		return nil, nil, diag.Errorf("Cyclic Dependencies Identified:  %v ", strings.Join(cyclicDependsListCopy, "\n"))
	}

	// When ignoreCyclicDeps is true, proactively detect and remove bidirectional
	// dependencies from dependsList to prevent Terraform "Error: Cycle"
	if g.ignoreCyclicDeps {
		g.dependsListMutex.Lock()
		removed := g.removeCyclicDependencies()
		g.dependsListMutex.Unlock()
		if removed > 0 {
			log.Printf("[processAndBuildDependencies] Removed %d cyclic dependency entries from dependsList", removed)
		}
	}

	return filterList, totalResources, nil
}

// removeCyclicDependencies detects bidirectional dependencies in g.dependsList and removes
// one side to break cycles. If resource A depends on B AND B depends on A, we remove B's
// dependency on A (keeping A's dependency on B). This must be called while holding dependsListMutex.
func (g *GenesysCloudResourceExporter) removeCyclicDependencies() int {
	// dependsList format: map[resourceId][]string{"resourceType.dependencyId", ...}
	removedCount := 0

	// First pass: identify all cyclic pairs
	type cyclicPair struct {
		resourceA string
		resourceB string
	}
	cyclicPairs := make([]cyclicPair, 0)

	for resourceID, deps := range g.dependsList {
		for _, dep := range deps {
			parts := strings.SplitN(dep, ".", 2)
			if len(parts) != 2 {
				continue
			}
			depID := parts[1]

			// Check if the dependency also depends on us
			if reverseDeps, exists := g.dependsList[depID]; exists {
				for _, reverseDep := range reverseDeps {
					reverseParts := strings.SplitN(reverseDep, ".", 2)
					if len(reverseParts) == 2 && reverseParts[1] == resourceID {
						cyclicPairs = append(cyclicPairs, cyclicPair{resourceA: resourceID, resourceB: depID})
						break
					}
				}
			}
		}
	}

	// Second pass: remove all cyclic dependencies (both directions)
	for _, pair := range cyclicPairs {
		// Remove B from A's deps
		if deps, exists := g.dependsList[pair.resourceA]; exists {
			cleaned := make([]string, 0, len(deps))
			for _, dep := range deps {
				parts := strings.SplitN(dep, ".", 2)
				if len(parts) == 2 && parts[1] == pair.resourceB {
					log.Printf("[removeCyclicDependencies] Removing: %s -> %s", pair.resourceA, dep)
					removedCount++
					continue
				}
				cleaned = append(cleaned, dep)
			}
			g.dependsList[pair.resourceA] = cleaned
		}
	}

	return removedCount
}

func (g *GenesysCloudResourceExporter) rebuildExports(filterList []string) (diagErr diag.Diagnostics) {
	tflog.Info(g.ctx, "Rebuilding exporters list")
	diagErr = g.retrieveExporters()
	if diagErr != nil {
		return diagErr
	}

	diagErr = g.buildSanitizedResourceMaps(*g.exporters, filterList, g.logPermissionErrors)
	if diagErr != nil {
		return diagErr
	}

	diagErr = g.retrieveGenesysCloudObjectInstances()
	if diagErr != nil {
		return diagErr
	}
	return nil
}

func (g *GenesysCloudResourceExporter) exportDependentResources(filterList []string, resources resourceExporter.ResourceIDMetaMap) (diagErr diag.Diagnostics) {
	tflog.Info(g.ctx, fmt.Sprintf("[exportDependentResources] Starting export of %d dependent resources, filterList size=%d", len(resources), len(filterList)))

	g.reAssignFilters()

	// Thread-safe update of filterList
	g.filterListMutex.Lock()
	g.filterList = &filterList
	g.filterListMutex.Unlock()

	existingExporters := g.copyExporters()
	existingResources := g.copyResources()
	tflog.Debug(g.ctx, fmt.Sprintf("[exportDependentResources] Preserved %d existing exporters and %d existing resources",
		len(existingExporters), len(existingResources)))
	tflog.Info(g.ctx, "[exportDependentResources] Rebuilding exports from exportDependentResources")

	err := g.rebuildExports(filterList)
	if err != nil {
		tflog.Error(g.ctx, fmt.Sprintf("[exportDependentResources] ERROR in rebuildExports: %v", err))
		return err
	}
	tflog.Debug(g.ctx, "[exportDependentResources] Rebuilt exports successfully")

	// retain the exporters and resources
	g.retainExporterList(resources)
	uniqueResources := g.attainUniqueResourceList(resources)
	tflog.Debug(g.ctx, fmt.Sprintf("[exportDependentResources] Retained exporters and resources: uniqueResources count=%d", len(uniqueResources)))

	// deep copy is needed here else exporters being overridden
	depExporters := g.copyExporters()
	tflog.Debug(g.ctx, fmt.Sprintf("[exportDependentResources] Copied %d dependent exporters", len(depExporters)))

	// this is done before the merge of exporters and this will make sure only dependency resources are resolved
	tflog.Info(g.ctx, "[exportDependentResources] Building resource config map for dependent resources")
	diagErr = append(diagErr, g.buildResourceConfigMap()...)
	if diagErr.HasError() {
		tflog.Error(g.ctx, fmt.Sprintf("[exportDependentResources] ERROR in buildResourceConfigMap: %v", diagErr))
		return diagErr
	}
	tflog.Debug(g.ctx, "[exportDependentResources] Built resource config map successfully")

	tflog.Info(g.ctx, "[exportDependentResources] Exporting and resolving dependency attributes")
	diagErr = append(diagErr, g.exportAndResolveDependencyAttributes()...)
	if diagErr.HasError() {
		tflog.Error(g.ctx, fmt.Sprintf("[exportDependentResources] ERROR in exportAndResolveDependencyAttributes: %v", diagErr))
		return diagErr
	}
	tflog.Debug(g.ctx, "[exportDependentResources] Exported and resolved dependency attributes successfully")

	tflog.Debug(g.ctx, fmt.Sprintf("[exportDependentResources] Appending %d unique resources and %d existing resources", len(uniqueResources), len(existingResources)))
	g.appendResources(uniqueResources)
	g.appendResources(existingResources)

	if g.exporters != nil {
		tflog.Debug(g.ctx, "[exportDependentResources] Merging exporters")
		g.exportersMutex.Lock()
		g.exporters = mergeExporters(existingExporters, *mergeExporters(depExporters, *g.exporters))
		g.exportersMutex.Unlock()
		tflog.Debug(g.ctx, fmt.Sprintf("[exportDependentResources] Merged exporters: final count=%d", len(*g.exporters)))
	}

	tflog.Info(g.ctx, "[exportDependentResources] COMPLETE: Successfully exported dependent resources")
	return diagErr
}

func (g *GenesysCloudResourceExporter) buildAndExportDependentResources() (diagErr diag.Diagnostics) {
	if g.addDependsOn {
		g.reAssignFilters()
		existingExporters := g.copyExporters()
		existingResources := g.copyResources()

		// this will make sure all the dependency resources are resolved
		g.exportAndResolveDependencyAttributes()

		// merge the resources and exporters after the dependencies are resolved
		g.appendResources(existingResources)
		g.exportersMutex.Lock()
		g.exporters = mergeExporters(existingExporters, *g.exporters)
		g.exportersMutex.Unlock()

		// rebuild the config map
		diagErr = g.buildResourceConfigMap()
	}
	return
}

func (g *GenesysCloudResourceExporter) copyExporters() map[string]*resourceExporter.ResourceExporter {
	// Thread-safe read of exporters before deep copy
	g.exportersMutex.RLock()
	existingExportersInterface := deepcopy.Copy(*g.exporters)
	g.exportersMutex.RUnlock()

	existingExporters, _ := existingExportersInterface.(map[string]*resourceExporter.ResourceExporter)
	return existingExporters
}

func (g *GenesysCloudResourceExporter) copyResources() []resourceExporter.ResourceInfo {
	existingResources := g.copyResource()
	g.resources = nil
	return existingResources
}

func (g *GenesysCloudResourceExporter) copyResource() []resourceExporter.ResourceInfo {
	existingResources := make([]resourceExporter.ResourceInfo, 0)
	for _, resource := range g.resources {
		existingResource := extractResource(resource)
		existingResources = append(existingResources, existingResource)
	}
	return existingResources
}

func (g *GenesysCloudResourceExporter) copyResourceAddtoG(resourcesToAdd []resourceExporter.ResourceInfo) {
	existingResources := make([]resourceExporter.ResourceInfo, 0)
	for _, resource := range resourcesToAdd {
		existingResource := extractResource(resource)
		existingResources = append(existingResources, existingResource)
	}
	g.resources = existingResources
}

func extractResource(resource resourceExporter.ResourceInfo) resourceExporter.ResourceInfo {
	existingResourceInterface := deepcopy.Copy(resource)
	existingResource, _ := existingResourceInterface.(resourceExporter.ResourceInfo)
	existingResourceCtyTypeInterface := deepcopy.Copy(resource.CtyType)
	existingResource.CtyType, _ = existingResourceCtyTypeInterface.(cty.Type)
	if existingResource.CtyType == cty.NilType {
		existingResource.CtyType = resource.CtyType
	}
	return existingResource
}

func (g *GenesysCloudResourceExporter) retainExporterList(resources resourceExporter.ResourceIDMetaMap) diag.Diagnostics {
	// Thread-safe read of exporters
	g.exportersMutex.RLock()
	exportersCopy := make(map[string]*resourceExporter.ResourceExporter)
	for k, v := range *g.exporters {
		exportersCopy[k] = v
	}
	g.exportersMutex.RUnlock()

	removeChan := make([]string, 0)
	for _, exporter := range exportersCopy {
		for id, _ := range exporter.SanitizedResourceMap {
			_, exists := resources[id]
			if !exists {
				removeChan = append(removeChan, id)
			}
		}
		for _, removeId := range removeChan {
			tflog.Debug(g.ctx, fmt.Sprintf("Deleted removeId %v", removeId))
			delete(exporter.SanitizedResourceMap, removeId)
		}
	}
	return nil
}

func (g *GenesysCloudResourceExporter) reAssignFilters() {
	g.resourceTypeFilter = IncludeFilterByResourceType
	g.resourceFilter = FilterResourceById
}

func (g *GenesysCloudResourceExporter) attainUniqueResourceList(resources resourceExporter.ResourceIDMetaMap) []resourceExporter.ResourceInfo {
	uniqueResources := make([]resourceExporter.ResourceInfo, 0)
	for _, resource := range g.resources {
		_, exists := resources[resource.State.ID]
		if exists {
			uniqueResources = append(uniqueResources, resource)
		}
	}
	return uniqueResources
}

func (g *GenesysCloudResourceExporter) exportAndResolveDependencyAttributes() (diagErr diag.Diagnostics) {
	if g.addDependsOn {
		g.resources = nil
		exp := make(map[string]*resourceExporter.ResourceExporter, 0)
		filterListById := make([]string, 0)

		// build filter list with guid.
		for refType, guidList := range g.buildSecondDeps {
			if refType != "" {
				for _, guid := range guidList {
					if guid != "" {
						filterListById = append(filterListById, fmt.Sprintf("%s::%s", refType, guid))
					}
				}
			}
		}

		if len(filterListById) > 0 {
			g.resourceFilter = FilterResourceById
			diagErr = append(diagErr, g.chainDependencies(make([]resourceExporter.ResourceInfo, 0), exp)...)
			if diagErr.HasError() {
				return
			}
		}
	}
	return
}

// Recursive function to perform operations based on filterListById length
func (g *GenesysCloudResourceExporter) chainDependencies(
	existingResources []resourceExporter.ResourceInfo,
	existingExporters map[string]*resourceExporter.ResourceExporter) (diagErr diag.Diagnostics) {
	filterListById := make([]string, 0)

	for refType, guidList := range g.buildSecondDeps {
		if refType != "" {
			for _, guid := range guidList {
				if guid != "" {
					if !g.resourceIdExists(guid, existingResources) {
						filterListById = append(filterListById, fmt.Sprintf("%s::%s", refType, guid))
					} else {
						tflog.Warn(g.ctx, fmt.Sprintf("Resource already present in the resources. %v", guid))
					}

				}
			}
		}
	}

	// Thread-safe update of filterList
	g.filterListMutex.Lock()
	g.filterList = &filterListById
	g.filterListMutex.Unlock()

	g.buildSecondDeps = nil

	g.filterListMutex.RLock()
	filterListLen := len(*g.filterList)
	filterListCopy := *g.filterList
	g.filterListMutex.RUnlock()

	if filterListLen > 0 {
		g.resources = nil
		g.exportersMutex.Lock()
		g.exporters = nil
		g.exportersMutex.Unlock()
		tflog.Debug(g.ctx, "Rebuilding exporters list from chainDependencies")
		diagErr = append(diagErr, g.rebuildExports(filterListCopy)...)
		if diagErr.HasError() {
			return
		}
		// checks and exports if there are any dependent flow resources
		diagErr = append(diagErr, g.buildAndExportDependsOnResourcesForFlows()...)
		if diagErr.HasError() {
			return
		}

		diagErr = append(diagErr, g.buildResourceConfigMap()...)
		if diagErr.HasError() {
			return
		}
		//append the resources and exporters
		g.appendResources(existingResources)
		g.exportersMutex.Lock()
		g.exporters = mergeExporters(existingExporters, *g.exporters)
		g.exportersMutex.Unlock()

		// deep copy is needed here else exporters being overridden
		g.exportersMutex.RLock()
		existingExportersInterface := deepcopy.Copy(*g.exporters)
		g.exportersMutex.RUnlock()
		existingExporters, _ = existingExportersInterface.(map[string]*resourceExporter.ResourceExporter)
		existingResources = g.resources

		// Recursive call until all the dependencies are addressed.
		return append(diagErr, g.chainDependencies(existingResources, existingExporters)...)
	}
	return
}

func (g *GenesysCloudResourceExporter) appendResources(resourcesToAdd []resourceExporter.ResourceInfo) {
	tflog.Debug(g.ctx, fmt.Sprintf("Appending %d resources to existing resources", len(resourcesToAdd)))

	// Get existing resources using thread-safe method
	existingResources := g.getResources()

	// Create a map for efficient duplicate checking
	existingResourceMap := make(map[string]bool)
	for _, resource := range existingResources {
		key := resource.Type + ":" + resource.State.ID
		existingResourceMap[key] = true
	}

	var newResources []resourceExporter.ResourceInfo
	for _, resourceToAdd := range resourcesToAdd {
		key := resourceToAdd.Type + ":" + resourceToAdd.State.ID
		if !existingResourceMap[key] {
			newResources = append(newResources, resourceToAdd)
			existingResourceMap[key] = true // Mark as added
		} else {
			tflog.Warn(g.ctx, fmt.Sprintf("Skipping duplicate resource: %s", key))
		}
	}

	if len(newResources) > 0 {
		// Use thread-safe method to add new resources
		g.addResources(newResources)
		tflog.Debug(g.ctx, fmt.Sprintf("Successfully added %d new resources", len(newResources)))
	} else {
		tflog.Debug(g.ctx, "No new resources to add")
	}
}

func (g *GenesysCloudResourceExporter) buildSanitizedResourceMaps(exporters map[string]*resourceExporter.ResourceExporter, filter []string, logErrors bool) diag.Diagnostics {
	tflog.Info(g.ctx, fmt.Sprintf("Starting to build sanitized resource maps for %d exporters", len(exporters)))

	// Buffer error channel to prevent goroutine leaks or deadlocks
	errorChan := make(chan diag.Diagnostics, len(exporters))
	wgDone := make(chan bool)

	// Cancel remaining goroutines if an error occurs
	ctx, cancel := context.WithCancel(g.ctx)
	defer cancel()

	// Create semaphore to limit concurrent operations to the configured maximum
	// Use a default value if maxConcurrentOps is not set (0)
	maxConcurrentOps := g.maxConcurrentOps
	if maxConcurrentOps <= 0 {
		maxConcurrentOps = 10 // Default to 10 concurrent operations
	}
	sem := make(chan struct{}, maxConcurrentOps)
	tflog.Trace(g.ctx, fmt.Sprintf("Using semaphore to limit concurrent operations to %d", maxConcurrentOps))

	var wg sync.WaitGroup
	for resourceType, exporter := range exporters {
		wg.Add(1)
		go func(resourceType string, exporter *resourceExporter.ResourceExporter) {
			defer wg.Done()
			// Acquire semaphore
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }() // Release semaphore when done
			case <-ctx.Done():
				return
			}

			tflog.Info(g.ctx, fmt.Sprintf("Getting all resources for type %s", resourceType))
			exporter.FilterResource = g.resourceFilter
			exporter.FilterByID = isFilterByID(g.resourceFilter)

			// Retry the GetAll functions at least three times (in case of transient errors)
			maxRetries := 3
			var err diag.Diagnostics
			for attempt := 0; attempt < maxRetries; attempt++ {
				select {
				case <-ctx.Done():
					return
				default:
				}
				err = exporter.LoadSanitizedResourceMap(ctx, resourceType, filter)

				// Used in tests
				if mockError != nil {
					err = mockError
				}
				// Don't retry permissions errors
				if errors.ContainsPermissionsErrorOnly(err) && logErrors {
					// Bubble up GetAll* function errors to be reported at the end of the run
					var resourceError = ResourceErrorInfo{
						ErrorMessage:  err[0].Summary,
						ResourceType:  resourceType,
						ResourceID:    "*",
						ResourceLabel: "GetAllFunction",
					}
					g.resourceErrorsMutex.Lock()
					g.resourceErrors[resourceType] = append(g.resourceErrors[resourceType], resourceError)
					g.resourceErrorsMutex.Unlock()
					tflog.Error(g.ctx, fmt.Sprintf("%v", err[0].Summary))
					tflog.Warn(g.ctx, fmt.Sprintf("Logging permission error for %s. Resuming export...", resourceType))
					return
				}
				if err == nil {
					break
				}

				if attempt < maxRetries-1 {
					backoff := time.Duration(1<<attempt) * time.Second
					tflog.Warn(g.ctx, fmt.Sprintf("Failed to load resources for %s (attempt %d/%d). Retrying in %v. Error: %v",
						resourceType, attempt+1, maxRetries, backoff, err))
					select {
					case <-time.After(backoff):
					case <-ctx.Done():
						return
					}
				}
			}
			if err != nil {
				if !logErrors {
					err = addLogAttrInfoToErrorSummary(err)
				}
				select {
				case <-ctx.Done():
				case errorChan <- err:
					cancel() // Cancel other operations on error
				}
				return
			}
			tflog.Info(g.ctx, fmt.Sprintf("Found %d resources for type %s", len(exporter.SanitizedResourceMap), resourceType))
		}(resourceType, exporter)
	}

	go func() {
		wg.Wait()
		tflog.Info(g.ctx, `Finished building sanitized resource maps`)
		close(wgDone)
	}()

	// Wait until either WaitGroup is done or an error is received
	select {
	case <-wgDone:
		tflog.Info(g.ctx, "Successfully completed building sanitized resource maps")
		return nil
	case err := <-errorChan:
		// Give other goroutines a chance to clean up
		go func() {
			<-wgDone // Wait for all goroutines to finish
		}()
		tflog.Warn(g.ctx, fmt.Sprintf("Error occurred while building sanitized resource maps: %v", err))
		return err
	}
}

func mergeExporters(m1, m2 map[string]*resourceExporter.ResourceExporter) *map[string]*resourceExporter.ResourceExporter {
	result := make(map[string]*resourceExporter.ResourceExporter)

	for k, v := range m1 {
		result[k] = v
	}

	for k, v := range m2 {
		_, exists := result[k]
		if exists {
			for id, value := range v.SanitizedResourceMap {
				result[k].SanitizedResourceMap[id] = value
			}
		} else {
			result[k] = v
		}
	}
	return &result
}

func retrieveExportResources(existingResources []resourceExporter.ResourceInfo, resources resourceExporter.ResourceIDMetaMap) map[string]*resourceExporter.ResourceMeta {
	foundTypes := make(map[string]bool)
	resourcesTobeExported := make(map[string]*resourceExporter.ResourceMeta)

	for _, data := range existingResources {
		if _, ok := resources[data.State.ID]; ok {
			foundTypes[data.State.ID] = true
		}
	}

	for resourceType, meta := range resources {
		if !foundTypes[resourceType] {
			resourcesTobeExported[resourceType] = meta
		}
	}

	return resourcesTobeExported
}

var logAttrInfo = "\nTo continue exporting other resources in spite of this error, set the 'log_permission_errors' attribute to 'true'"

func addLogAttrInfoToErrorSummary(err diag.Diagnostics) diag.Diagnostics {
	for i, v := range err {
		if strings.Contains(v.Summary, "403") ||
			strings.Contains(v.Summary, "501") {
			err[i].Summary += logAttrInfo
		}
	}
	return err
}

func (g *GenesysCloudResourceExporter) getResourcesForType(resType string, schemaProvider *schema.Provider, exporter *resourceExporter.ResourceExporter, meta interface{}) ([]resourceExporter.ResourceInfo, diag.Diagnostics) {
	tflog.Debug(g.ctx, fmt.Sprintf("Starting export for resource type: %s", resType))

	// Use thread-safe method to get resource map size
	lenResources := exporter.GetSanitizedResourceMapSize()
	tflog.Info(g.ctx, fmt.Sprintf("Found %d resources for type %s", lenResources, resType))

	if lenResources == 0 {
		tflog.Debug(g.ctx, fmt.Sprintf("No resources found for type %s, returning empty slice", resType))
		return []resourceExporter.ResourceInfo{}, nil
	}

	// Buffer channels to prevent goroutine leaks
	errorsChan := make(chan ResourceErrorInfo, lenResources)
	resourceChan := make(chan resourceExporter.ResourceInfo, lenResources)
	tflog.Trace(g.ctx, fmt.Sprintf("Created buffered channels for %d resources", lenResources))

	res := schemaProvider.ResourcesMap[resType]
	if res == nil {
		tflog.Error(g.ctx, fmt.Sprintf("Resource type %v not defined in schema provider", resType))
		return nil, diag.Errorf("Resource type %v not defined", resType)
	}
	tflog.Trace(g.ctx, fmt.Sprintf("Successfully retrieved resource schema for type %s", resType))

	exportComputed := g.exportComputed
	tflog.Debug(g.ctx, fmt.Sprintf("Export computed setting: %t", exportComputed))

	// Create a context with cancellation for this operation
	ctx, cancel := context.WithCancel(g.ctx)
	defer cancel()
	tflog.Trace(g.ctx, fmt.Sprintf("Created context with cancellation for resource type %s", resType))

	var wg sync.WaitGroup
	wg.Add(lenResources)
	tflog.Trace(g.ctx, fmt.Sprintf("Initialized WaitGroup with %d resources", lenResources))

	// Track resources to remove to avoid race conditions
	var toRemove []string
	var toRemoveMutex sync.Mutex
	tflog.Trace(g.ctx, fmt.Sprintf("Initialized resource removal tracking for type %s", resType))

	// Get a copy of the resource map to avoid race conditions during iteration
	resourceMap := exporter.GetSanitizedResourceMap()
	tflog.Trace(g.ctx, fmt.Sprintf("Retrieved sanitized resource map with %d entries for type %s", len(resourceMap), resType))

	// Create a semaphore to limit concurrent operations
	// Use a default value if maxConcurrentOps is not set (0)
	maxConcurrentOps := g.maxConcurrentOps
	if maxConcurrentOps <= 0 {
		maxConcurrentOps = 10 // Default to 10 concurrent operations
	}
	sem := make(chan struct{}, maxConcurrentOps)
	tflog.Trace(g.ctx, fmt.Sprintf("Using semaphore to limit concurrent operations to %d", maxConcurrentOps))

	for id, resMeta := range resourceMap {
		tflog.Trace(g.ctx, fmt.Sprintf("Starting goroutine for resource ID: %s, BlockLabel: %s", id, resMeta.BlockLabel))

		go func(id string, resMeta *resourceExporter.ResourceMeta) {
			defer wg.Done()
			tflog.Debug(g.ctx, fmt.Sprintf("Starting processing for resource ID: %s, BlockLabel: %s", id, resMeta.BlockLabel))

			// Acquire semaphore slot or return if context is cancelled or timeout
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }() // Release semaphore when done
			case <-ctx.Done():
				tflog.Trace(g.ctx, fmt.Sprintf("Context cancelled for resource ID: %s", id))
				return
			}

			tflog.Trace(g.ctx, fmt.Sprintf("Started processing for resource: %s.%s (%s)", resType, resMeta.BlockLabel, id))

			fetchResourceState := func() error {
				tflog.Trace(g.ctx, fmt.Sprintf("Starting fetchResourceState for resource ID: %s", id))

				resourceCtx, resourceCancel := context.WithCancel(ctx)
				defer resourceCancel()
				tflog.Trace(g.ctx, fmt.Sprintf("Created resource context for ID: %s", id))

				ctyType := res.CoreConfigSchema().ImpliedType()
				tflog.Trace(g.ctx, fmt.Sprintf("Retrieved CTY type for resource ctyType: %v", ctyType))

				tflog.Trace(g.ctx, fmt.Sprintf("Calling getResourceState for resource ID: %s", id))
				instanceState, err := g.getResourceState(resourceCtx, res, id, resMeta, meta, resType)

				if err != nil {
					tflog.Error(g.ctx, fmt.Sprintf("Error while fetching read context type %s and instance %s : %v", resType, id, err))
					return fmt.Errorf("Failed to get state for %s instance %s: %v", resType, id, err)
				}

				if instanceState == nil {
					tflog.Warn(g.ctx, fmt.Sprintf("Resource %s no longer exists. Skipping.", resMeta.BlockLabel))
					toRemoveMutex.Lock()
					toRemove = append(toRemove, id)
					toRemoveMutex.Unlock()
					tflog.Debug(g.ctx, fmt.Sprintf("Added resource ID %s to removal list", id))
					return nil
				}
				tflog.Info(g.ctx, fmt.Sprintf("Successfully retrieved instance state for resource ID: %s", id))

				// Export the resource as a data resource
				if exporter.ExportAsDataFunc != nil {
					tflog.Trace(g.ctx, fmt.Sprintf("Checking if resource should be exported as data source for ID: %s", id))
					sdkConfig := g.meta.(*provider.ProviderMeta).ClientConfig
					exportAsData, err := exporter.ExportAsDataFunc(g.ctx, sdkConfig, instanceState.Attributes)
					if err != nil {
						tflog.Error(g.ctx, fmt.Sprintf("Error in ExportAsDataFunc for resource ID %s: %v", id, err))
						return fmt.Errorf("an error has occurred while trying to export as a data resource block for %s::%s : %v", resType, resMeta.BlockLabel, err)
					} else {
						if exportAsData {
							tflog.Debug(g.ctx, fmt.Sprintf("Resource ID %s will be exported as data source", id))
							g.addReplaceWithDatasource(resType + "::" + resMeta.BlockLabel)
						} else {
							tflog.Debug(g.ctx, fmt.Sprintf("Resource ID %s will NOT be exported as data source", id))
						}
					}
				}

				blockType := ""

				// resourceState is what gets written out. instanceState is also wrapped by the
				// schema.ResourceData that Mr Mo receives, so it must keep the instance's own
				// attributes: the data source copy is built separately.
				resourceState := instanceState
				if g.isDataSource(resType, resMeta.BlockLabel, resMeta.OriginalLabel) {
					g.exMutex.Lock()
					resData := schemaProvider.DataSourcesMap[resType]
					g.exMutex.Unlock()

					if resData == nil {
						return fmt.Errorf("DataSource type %v not defined", resType)
					}

					ctyType = resData.CoreConfigSchema().ImpliedType()
					resourceState = dataSourceInstanceState(exporter, resData, instanceState)
					blockType = "data"
					if mrmo.IsActive() {
						g.recordMrMoExportedAsData(resType, instanceState.ID)
					}
				}
				tflog.Debug(g.ctx, fmt.Sprintf("Finished processing schema attributes for resource ID: %s", id))

				tflog.Trace(g.ctx, fmt.Sprintf("Creating ResourceInfo for resource ID: %s", id))
				select {
				case resourceChan <- resourceExporter.ResourceInfo{
					State:         resourceState,
					BlockLabel:    resMeta.BlockLabel,
					Type:          resType,
					CtyType:       ctyType,
					BlockType:     blockType,
					OriginalLabel: resMeta.OriginalLabel,
				}:
					tflog.Trace(g.ctx, fmt.Sprintf("Successfully sent ResourceInfo to channel for resource ID: %s", id))
				case <-ctx.Done():
					tflog.Warn(g.ctx, fmt.Sprintf("Context canceled while sending ResourceInfo for resource ID: %s", id))
					return fmt.Errorf("context cancelled")
				}
				tflog.Trace(g.ctx, fmt.Sprintf("Successfully sent ResourceInfo to channel for resource ID: %s", id))

				return nil
			}

			// Improved retry logic with exponential backoff
			// Allows retries up to three times before reporting error
			maxRetries := 3
			var lastErr error
			tflog.Debug(g.ctx, fmt.Sprintf("Starting retry logic for resource ID: %s (max retries: %d)", id, maxRetries))

			for attempt := 0; attempt < maxRetries; attempt++ {
				tflog.Debug(g.ctx, fmt.Sprintf("Attempt %d/%d for resource ID: %s", attempt+1, maxRetries, id))

				select {
				case <-ctx.Done():
					tflog.Warn(g.ctx, fmt.Sprintf("Context cancelled during retry attempt %d for resource ID: %s", attempt+1, id))
					return
				default:
				}

				err := fetchResourceState()

				// Return immediately if no errors
				if err == nil {
					tflog.Info(g.ctx, fmt.Sprintf("Successfully processed resource ID: %s on attempt %d", id, attempt+1))
					return // Success
				}

				lastErr = err

				tflog.Error(g.ctx, fmt.Sprintf("Error on attempt %d for resource ID %s: %v", attempt+1, id, err))

				if util.IsTimeoutError(err) {
					tflog.Debug(g.ctx, fmt.Sprintf("Timeout error detected for resource ID %s on attempt %d", id, attempt+1))

					// On timeout errors, try to add new client connections to the existing pool
					if attempt == 0 {
						tflog.Debug(g.ctx, fmt.Sprintf("Attempting to add new client connections to pool for resource ID: %s", id))

						// Get the current version from provider meta
						version := "1.0.0" // Default version
						if providerMeta, ok := g.meta.(*provider.ProviderMeta); ok && providerMeta.Version != "" {
							version = providerMeta.Version
						}

						// Call the pool's adjustment method if pool is initialized
						if provider.SdkClientPool != nil {
							provider.SdkClientPool.AdjustPoolForTimeout(version)
						}

						// Add a small delay to allow the new clients to be available
						tflog.Debug(g.ctx, fmt.Sprintf("Waiting 5 seconds for new clients to be available for resource ID: %s", id))
						select {
						case <-time.After(5 * time.Second):
							tflog.Debug(g.ctx, fmt.Sprintf("Pool adjustment delay completed for resource ID: %s", id))
						case <-ctx.Done():
							tflog.Warn(g.ctx, fmt.Sprintf("[getResourcesForType] Context cancelled during pool adjustment delay for resource ID: %s", id))
							return
						}
					}
					// Exponential backoff for retryable errors
					if attempt < maxRetries-1 {
						backoffDuration := time.Duration(1<<attempt) * time.Second
						tflog.Info(g.ctx, fmt.Sprintf("Retrying resource %s (attempt %d/%d) after %v backoff", id, attempt+1, maxRetries, backoffDuration))

						select {
						case <-time.After(backoffDuration):
							tflog.Debug(g.ctx, fmt.Sprintf("Backoff completed for resource ID: %s", id))
						case <-ctx.Done():
							tflog.Warn(g.ctx, fmt.Sprintf("Context cancelled during backoff for resource ID: %s", id))
							return
						}
					}
				} else {
					tflog.Error(g.ctx, fmt.Sprintf("Non-retryable error for resource ID %s, sending to error channel", id))
					// Non-retryable error, send to error channel
					select {
					case errorsChan <- ResourceErrorInfo{
						ResourceType:  resType,
						ResourceID:    id,
						ResourceLabel: resMeta.BlockLabel,
						ErrorMessage:  fmt.Sprintf("Non-retryable error: %v", err),
						IsTimeout:     false,
					}:
						tflog.Trace(g.ctx, fmt.Sprintf("Successfully sent error to channel for resource ID: %s", id))
					case <-ctx.Done():
						tflog.Warn(g.ctx, fmt.Sprintf("Context cancelled while sending error for resource ID: %s", id))
						return
					}
					return
				}
			}

			// If we get here, all retries failed
			if lastErr != nil {
				tflog.Trace(g.ctx, fmt.Sprintf("All retries failed for resource ID %s, sending final error to channel", id))

				select {
				case errorsChan <- ResourceErrorInfo{
					ResourceType:  resType,
					ResourceID:    id,
					ResourceLabel: resMeta.BlockLabel,
					ErrorMessage:  fmt.Sprintf("Failed after %d retries: %v", maxRetries, lastErr),
					IsTimeout:     util.IsTimeoutError(lastErr),
				}:
					tflog.Trace(g.ctx, fmt.Sprintf("Successfully sent final error to channel for resource ID: %s", id))
				case <-ctx.Done():
					tflog.Warn(g.ctx, fmt.Sprintf("Context cancelled while sending final error for resource ID: %s", id))
					return
				}

			}

		}(id, resMeta)
	}

	tflog.Trace(g.ctx, fmt.Sprintf("Started all goroutines for resource type %s, waiting for completion", resType))

	// Wait for all goroutines to complete with timeout
	wg.Wait()
	tflog.Trace(g.ctx, fmt.Sprintf("All goroutines completed for resource type %s", resType))

	close(resourceChan)
	close(errorsChan)
	tflog.Trace(g.ctx, fmt.Sprintf("Closed resource and error channels for resource type %s", resType))

	// Collect all resources
	var resources []resourceExporter.ResourceInfo
	tflog.Trace(g.ctx, fmt.Sprintf("Collecting resources from channel for resource type %s", resType))
	for r := range resourceChan {
		tflog.Trace(g.ctx, fmt.Sprintf("Collected resource: Type=%s, BlockLabel=%s, ID=%s", r.Type, r.BlockLabel, r.State.ID))
		resources = append(resources, r)
	}
	tflog.Trace(g.ctx, fmt.Sprintf("Collected %d resources from channel for resource type %s", len(resources), resType))

	// Remove resources that weren't found using thread-safe method
	tflog.Debug(g.ctx, fmt.Sprintf("Processing %d resources for removal", len(toRemove)))
	for _, id := range toRemove {
		tflog.Debug(g.ctx, fmt.Sprintf("Removing resource %v from export map", id))
		exporter.RemoveFromSanitizedResourceMap(id)
	}

	// Track resources that errored
	tflog.Trace(g.ctx, fmt.Sprintf("Collecting errors from channel for resource type %s", resType))
	var erroredResources []ResourceErrorInfo
	for erroredResource := range errorsChan {
		tflog.Debug(g.ctx, fmt.Sprintf("Collected error: %v", erroredResource))
		erroredResources = append(erroredResources, erroredResource)
	}

	tflog.Warn(g.ctx, fmt.Sprintf("Collected %d errors for resource type %s", len(erroredResources), resType))
	// Store errored resources in the exporter for later reporting
	if len(erroredResources) > 0 {
		g.recordResourceErrors(resType, erroredResources)
		tflog.Warn(g.ctx, fmt.Sprintf("Export completed for %s with %d errors out of %d resources", resType, len(erroredResources), lenResources))
	} else {
		tflog.Info(g.ctx, fmt.Sprintf("Export completed successfully for %s: %d resources successfully exported", resType, len(resources)))
	}

	return resources, nil
}

// recordResourceErrors stores the instances of resType that could not be read.
// The map is initialized lazily because Export() seeds it but the MrMo entrypoints
// never call Export(), so without this the first errored resource on those paths
// panicked writing to a nil map.
func (g *GenesysCloudResourceExporter) recordResourceErrors(resType string, errs []ResourceErrorInfo) {
	g.resourceErrorsMutex.Lock()
	defer g.resourceErrorsMutex.Unlock()
	if g.resourceErrors == nil {
		g.resourceErrors = make(map[string][]ResourceErrorInfo)
	}
	g.resourceErrors[resType] = errs
}

// resourceErrorsForType returns the read failures recorded for resType. Export()'s
// step #9 reporting is unreachable from the MrMo entrypoints, so this is the only
// way those failures leave the exporter.
func (g *GenesysCloudResourceExporter) resourceErrorsForType(resType string) []ResourceErrorInfo {
	g.resourceErrorsMutex.RLock()
	defer g.resourceErrorsMutex.RUnlock()
	return g.resourceErrors[resType]
}

// collectSchemaBasedExcludedAttributes handles determining if any attributes should be excluded based on schema characteristics (i.e. computed, deprecated, etc)
func (g *GenesysCloudResourceExporter) collectSchemaBasedExcludedAttributes(resourceType string, schemaMap map[string]*schema.Schema, prefix string) []string {
	var excludedAttributes []string
	for name, s := range schemaMap {
		fullPath := name
		if prefix != "" {
			fullPath = prefix + "." + name
		}
		// Remove any computed read-only attributes from being exported regardless of exporter config
		// because they cannot be set by a user when reapplying the configuration in a different org
		if s.Computed == true && s.Optional == false {
			tflog.Debug(g.ctx, fmt.Sprintf("Marking the '%s' attribute to be excluded from the '%s' resource type export because it is a read-only computed attribute", fullPath, resourceType))
			excludedAttributes = append(excludedAttributes, fullPath)
			continue
		}

		// Remove any computed but optional attributes if export computed exporter config not set.
		//
		// Exception: a nested block (Elem is *schema.Resource) may be flagged Computed at the
		// container level while still holding user-settable children (e.g.
		// genesyscloud_integration.config, whose name/notes/credentials are user input). Excluding
		// the whole block here would drop those user-set fields and produce a non-portable export
		// (see GitHub issue #2417). For such blocks we skip the wholesale exclusion and instead fall
		// through to the recursion below, which excludes only the genuinely computed leaf children.
		_, isNestedBlock := s.Elem.(*schema.Resource)
		if s.Computed == true && !g.exportComputed && !isNestedBlock {
			tflog.Debug(g.ctx, fmt.Sprintf("Marking the '%s' attribute to be excluded from the '%s' resource type export because it is a computed, but optional attribute and exclude_computed was set", fullPath, resourceType))
			excludedAttributes = append(excludedAttributes, fullPath)
			continue
		}

		// Remove deprecated attributes if export_deprecated is set to false
		if s.Deprecated != "" && !g.exportDeprecated {
			tflog.Debug(g.ctx, fmt.Sprintf("Marking the '%s' attribute to be excluded from the '%s' resource type export because it is a deprecated attribute", fullPath, resourceType))
			excludedAttributes = append(excludedAttributes, fullPath)
			continue
		}
		if elem, ok := s.Elem.(*schema.Resource); ok {
			childExcluded := g.collectSchemaBasedExcludedAttributes(resourceType, elem.Schema, fullPath)

			// If recursion excluded every child of this block, the block would export as an
			// empty `foo {}` shell. That is confusing (a user may think they must fill it in) and
			// adds no value, so collapse the child exclusions into a single exclusion of the whole
			// block path. This only applies when EVERY child is excluded; blocks that retain at
			// least one user-settable child keep the block and just drop their computed leaves.
			//
			// Gated to !g.exportComputed: read-only computed leaves are always excluded regardless
			// of export_computed, so a block made up solely of such leaves (e.g. a metadata block
			// containing only a read-only "version" field) would otherwise collapse even when
			// export_computed=true or export_deprecated=false, changing output on paths this fix is
			// not meant to touch. Under export_computed=true that block still exports as an empty
			// shell, matching pre-fix behavior; this collapse is intentionally scoped to the
			// export_computed=false case described in GitHub issue #2417.
			if !g.exportComputed && allChildrenExcluded(elem.Schema, fullPath, childExcluded) {
				tflog.Debug(g.ctx, fmt.Sprintf("Marking the '%s' block to be excluded from the '%s' resource type export because all of its children are excluded", fullPath, resourceType))
				excludedAttributes = append(excludedAttributes, fullPath)
			} else {
				excludedAttributes = append(excludedAttributes, childExcluded...)
			}
		}
	}
	return excludedAttributes
}

// allChildrenExcluded reports whether every direct child of a nested block (identified by
// blockPath, with the block's element schema childSchema) is present in the excluded set.
// A child that is itself a nested block counts as excluded when the block path is excluded
// (the recursion collapses fully-excluded sub-blocks into their block path).
func allChildrenExcluded(childSchema map[string]*schema.Schema, blockPath string, excluded []string) bool {
	if len(childSchema) == 0 {
		return false
	}
	excludedSet := make(map[string]bool, len(excluded))
	for _, e := range excluded {
		excludedSet[e] = true
	}
	for name := range childSchema {
		if !excludedSet[blockPath+"."+name] {
			return false
		}
	}
	return true
}

func (g *GenesysCloudResourceExporter) getResourceState(ctx context.Context, resource *schema.Resource, resID string, resMeta *resourceExporter.ResourceMeta, meta interface{}, resType string) (*terraform.InstanceState, diag.Diagnostics) {
	tflog.Trace(g.ctx, fmt.Sprintf("Starting to get resource state for ID: %s, BlockLabel: %s", resID, resMeta.BlockLabel))

	// If defined, pass the full ID through the import method to generate a readable state
	instanceState := &terraform.InstanceState{ID: resMeta.IdPrefix + resID}
	tflog.Trace(g.ctx, fmt.Sprintf("Created initial instance state with ID: %s", instanceState.ID))

	tflog.Trace(g.ctx, fmt.Sprintf("Created resource mutex for ID: %s", resID))
	g.resourceStateMutex.Lock()
	tflog.Trace(g.ctx, fmt.Sprintf("Acquired mutex lock for resource ID: %s", resID))
	resourceData := resource.Data(instanceState)
	g.resourceStateMutex.Unlock()
	tflog.Trace(g.ctx, fmt.Sprintf("Released mutex lock for resource ID: %s", resID))
	tflog.Trace(g.ctx, fmt.Sprintf("Created resource data for ID: %s", resID))

	if resource.Importer != nil && resource.Importer.StateContext != nil {
		tflog.Trace(g.ctx, fmt.Sprintf("Resource has importer with StateContext, calling for ID: %s", resID))
		resourceDataArr, err := resource.Importer.StateContext(ctx, resourceData, meta)
		if err != nil {
			tflog.Error(g.ctx, fmt.Sprintf("Error with resource Importer for id %s: %v", resID, err))
			return nil, diag.FromErr(err)
		}
		if len(resourceDataArr) > 0 {
			tflog.Trace(g.ctx, fmt.Sprintf("Importer returned %d resource data entries for ID: %s", len(resourceDataArr), resID))
			instanceState = resourceDataArr[0].State()
			tflog.Trace(g.ctx, fmt.Sprintf("Updated instance state from importer for ID: %s", resID))
		} else {
			tflog.Trace(g.ctx, fmt.Sprintf("Importer returned no resource data entries for ID: %s", resID))
		}
	} else {
		tflog.Debug(g.ctx, fmt.Sprintf("Resource has no importer or StateContext for ID: %s", resID))
	}

	// resourceStateMutex is not needed to wrap this, as it operates on its own copy of state and is safe to call concurrently.
	// In fact, wrapping it with the resourceStateMutex causes performance bottlenecks (DEVTOOLING-1655)
	state, err := resource.RefreshWithoutUpgrade(ctx, instanceState, meta)

	if err != nil {
		tflog.Error(g.ctx, fmt.Sprintf("Error during RefreshWithoutUpgrade for resource %s: %v", resID, err))
		if strings.Contains(fmt.Sprintf("%v", err), "API Error: 404") ||
			strings.Contains(fmt.Sprintf("%v", err), "API Error: 410") {
			tflog.Info(g.ctx, fmt.Sprintf("Resource not found (404/410 error) for ID: %s, returning nil", resID))
			return nil, nil
		}
		tflog.Error(g.ctx, fmt.Sprintf("Non-404/410 error during RefreshWithoutUpgrade for resource %s: %v", resID, err))
		return nil, err
	}

	if state == nil || state.ID == "" {
		// Resource no longer exists
		tflog.Trace(g.ctx, fmt.Sprintf("Empty State for resource %s, state: %v", resID, state))
		return nil, nil
	}

	if mrmo.IsActive() {
		g.recordMrMoResourceExport(resType, resource.Data(state))
	}

	tflog.Debug(g.ctx, fmt.Sprintf("Successfully retrieved state for resource %s with ID: %s", resID, state.ID))
	return state, nil
}

func correctCustomFunctions(config string) string {
	config = correctInterpolatedFileShaFunctions(config)
	return correctDependsOn(config, true)
}

// find & replace ${filesha256(\"...\")} with ${filesha256("...")}
func correctInterpolatedFileShaFunctions(config string) string {
	correctedConfig := config
	re := regexp.MustCompile(`\$\{filesha256\(\\"[^\}]*\}`)
	matches := re.FindAllString(config, -1)
	for _, match := range matches {
		correctedMatch := strings.Replace(match, `\"`, `"`, -1)
		correctedConfig = strings.Replace(correctedConfig, match, correctedMatch, -1)
	}
	return correctedConfig
}

// terraform doesn't accept quotes references in HCL https://discuss.hashicorp.com/t/terraform-0-12-14-released/3898
// Added a corrected HCL during export and also for JSON export
func correctDependsOn(config string, isHcl bool) string {
	correctedConfig := config
	re := regexp.MustCompile(`"\$dep\$([^$]+)\$dep\$"`)
	matches := re.FindAllString(config, -1)

	for _, match := range matches {
		value := re.FindStringSubmatch(match)
		if len(value) == 2 {
			if !isHcl {
				correctedConfig = strings.Replace(correctedConfig, match, fmt.Sprintf(`"%s"`, value[1]), -1)
			} else {
				correctedConfig = strings.Replace(correctedConfig, match, value[1], -1)
			}
		}
	}

	return correctedConfig
}

func (g *GenesysCloudResourceExporter) sanitizeDataConfigMap(
	configMap map[string]interface{}) {

	for key, val := range configMap {
		if key == "id" {
			// Strip off IDs from the root data source
			delete(configMap, key)
		}
		if val == nil {
			delete(configMap, key)
		}
	}
}

// Removes empty and zero-valued attributes from the JSON config.
// Map attributes are removed by setting them to null, as the Terraform
// attribute syntax requires attributes be set to null
// that would otherwise be optional in nested block form:
// https://www.terraform.io/docs/language/attr-as-blocks.html#arbitrary-expressions-with-argument-syntax
func (g *GenesysCloudResourceExporter) sanitizeConfigMap(
	resource resourceExporter.ResourceInfo,
	configMap map[string]interface{},
	prevAttr string,
	exporters map[string]*resourceExporter.ResourceExporter, //Map of all exporters
	exportingState bool,
	exportFormat string,
	parentKey bool) ([]unresolvableAttributeInfo, bool) {
	resourceType := resource.Type
	resourceLabel := resource.BlockLabel
	resourceBlockType := resource.BlockType
	exporter := exporters[resourceType] //Get the specific export that we will be working with
	resourceId := resource.State.ID
	unresolvableAttrs := make([]unresolvableAttributeInfo, 0)

	for attributeConfigKey, val := range configMap {
		fullAttributePath := attributeConfigKey
		wildcardAttr := "*"
		if prevAttr != "" {
			fullAttributePath = prevAttr + "." + attributeConfigKey
			wildcardAttr = prevAttr + "." + "*"
		}

		// Identify configMap for the parent resource and add depends_on for the parent resource
		if parentKey {
			if fullAttributePath == "id" {
				resourceId := val.(string)
				tflog.Debug(g.ctx, fmt.Sprintf("[sanitizeConfigMap] Calling addDependsOnValues for resource: type=%s, id=%s, label=%s",
					resourceType, resourceId, resourceLabel))
				g.addDependsOnValues(resourceId, configMap)
			}
		}

		if fullAttributePath == "id" {
			// Strip off IDs from the root resource
			delete(configMap, fullAttributePath)
			continue
		}

		if exporter.IsAttributeExcluded(fullAttributePath) {
			// Excluded. Remove from the config.
			configMap[attributeConfigKey] = nil
			continue
		}

		if exporter.IsAttributeE164(fullAttributePath) {
			if _, ok := configMap[attributeConfigKey].(string); !ok {
				continue
			}
			configMap[attributeConfigKey] = sanitizeE164Number(configMap[attributeConfigKey].(string))
		}

		if exporter.IsAttributeRrule(fullAttributePath) {
			if _, ok := configMap[attributeConfigKey].(string); !ok {
				continue
			}
			configMap[attributeConfigKey] = sanitizeRrule(configMap[attributeConfigKey].(string))
		}

		if exporter.RemoveFieldIfSelfReferential(resourceId, fullAttributePath, attributeConfigKey, configMap) {
			// Remove if self-referential
			configMap[attributeConfigKey] = nil
			continue
		}

		switch val.(type) {
		case map[string]interface{}:
			// Maps are sanitized in-place
			currMap := val.(map[string]interface{})
			nestedUnresolved, res := g.sanitizeConfigMap(resource, val.(map[string]interface{}), fullAttributePath, exporters, exportingState, exportFormat, false)
			unresolvableAttrs = append(unresolvableAttrs, nestedUnresolved...)
			if !res || len(currMap) == 0 {
				// Remove empty maps or maps indicating they should be removed
				configMap[attributeConfigKey] = nil
			}
		case []interface{}:
			arr, nestedUnresolved := g.sanitizeConfigArray(resource, val.([]interface{}), fullAttributePath, exporters, exportingState, exportFormat)
			unresolvableAttrs = append(unresolvableAttrs, nestedUnresolved...)
			if len(arr) > 0 {
				configMap[attributeConfigKey] = arr
			} else {
				// Remove empty arrays
				configMap[attributeConfigKey] = nil
			}
		case *schema.Set:
			arr, nestedUnresolved := g.sanitizeConfigArray(resource, val.(*schema.Set).List(), fullAttributePath, exporters, exportingState, exportFormat)
			unresolvableAttrs = append(unresolvableAttrs, nestedUnresolved...)
			if len(arr) > 0 {
				configMap[attributeConfigKey] = arr
			} else {
				configMap[attributeConfigKey] = nil
			}
		case string:
			// Check if string contains nested Ref Attributes (can occur if the string is escaped json)
			if _, ok := exporter.ContainsNestedRefAttrs(fullAttributePath); ok {
				resolvedJsonString, err := g.resolveRefAttributesInJsonString(fullAttributePath, val.(string), exporter, exporters, exportingState)
				if err != nil {
					tflog.Error(g.ctx, err.Error())
				} else {
					keys := strings.Split(fullAttributePath, ".")
					configMap[keys[len(keys)-1]] = resolvedJsonString
					break
				}
			}

			// Check if we are on a reference attribute and update as needed
			refSettings := exporter.GetRefAttrSettings(fullAttributePath)
			if refSettings == nil {
				// Check for wildcard attribute indicating all attributes in the map
				refSettings = exporter.GetRefAttrSettings(wildcardAttr)
			}

			// Dynamic ref type resolution for custom attribute resolvers
			if refSettings == nil {
				if refAttrCustomResolver, ok := exporter.CustomAttributeResolver[fullAttributePath]; ok {
					if resolveRefTypeFunc := refAttrCustomResolver.ResolveRefTypeFunc; resolveRefTypeFunc != nil {
						if refType, err := resolveRefTypeFunc(configMap); err != nil {
							tflog.Error(g.ctx, fmt.Sprintf("An error has occurred while trying invoke a ref type resolver for attribute %s: %v", fullAttributePath, err))
						} else if refType != "" {
							refSettings = &resourceExporter.RefAttrSettings{RefType: refType}
						}
					}
				}
			}

			if refSettings != nil {
				configMap[attributeConfigKey] = g.resolveReference(refSettings, val.(string), exporters, exportingState)
			} else {
				configMap[attributeConfigKey] = escapeString(val.(string))
			}

			// custom function to resolve the field to a data source depending on the value
			g.resolveValueToDataSource(exporter, configMap, fullAttributePath, val)
		}

		attr, ok := attrInUnResolvableAttrs(fullAttributePath, exporter.UnResolvableAttributes)
		if !ok {
			attr, ok = attrInUnResolvableAttrs(attributeConfigKey, exporter.UnResolvableAttributes)
		}
		if ok {
			if resourceBlockType != "data" {
				unresolvableName := attributeConfigKey
				if prevAttr != "" {
					unresolvableName = strings.ReplaceAll(fullAttributePath, ".", "_")
				}
				varReference := fmt.Sprintf("%s_%s_%s", resourceType, resourceLabel, unresolvableName)
				unresolvableAttrs = append(unresolvableAttrs, unresolvableAttributeInfo{
					ResourceType:  resourceType,
					ResourceLabel: resourceLabel,
					Name:          unresolvableName,
					Schema:        attr,
				})
				if properties, ok := attr.Elem.(*schema.Resource); ok {
					propertiesMap := make(map[string]interface{})
					for k := range properties.Schema {
						propertiesMap[k] = fmt.Sprintf("${var.%s.%s}", varReference, k)
					}
					configMap[attributeConfigKey] = propertiesMap
				} else {
					configMap[attributeConfigKey] = fmt.Sprintf("${var.%s}", varReference)
				}
			}
		}

		// The plugin SDK does not yet have a concept of "null" for unset attributes, so they are saved in state as their "zero value".
		// This can cause invalid config files due to including attributes with limits that don't allow for zero values, so we remove
		// those attributes from the config by default. Attributes can opt-out of this behavior by being added to a ResourceExporter's
		// AllowZeroValues list.
		if !exporter.AllowForZeroValues(fullAttributePath) && !exporter.AllowForZeroValuesInMap(prevAttr) {
			removeZeroValues(attributeConfigKey, configMap[attributeConfigKey], configMap)
		}

		// Nil arrays will be turned into empty arrays if they're defined in AllowEmptyArrays.
		// We do this after the initial sanitization of empty arrays to nil
		// so this will cover both cases where the attribute on the state is: null or [].
		if exporter.AllowForEmptyArrays(fullAttributePath) {
			if configMap[attributeConfigKey] == nil {
				configMap[attributeConfigKey] = []interface{}{}
			}
		}

		//If the exporter as has customer resolver for an attribute, invoke it.
		if refAttrCustomResolver, ok := exporter.CustomAttributeResolver[fullAttributePath]; ok {
			tflog.Debug(g.ctx, fmt.Sprintf("Custom resolver invoked for attribute: %s", fullAttributePath))
			if resolverFunc := refAttrCustomResolver.ResolverFunc; resolverFunc != nil {
				if err := resolverFunc(configMap, exporters, resourceLabel); err != nil {
					tflog.Error(g.ctx, fmt.Sprintf("An error has occurred while trying invoke a custom resolver for attribute %s: %v", fullAttributePath, err))
				}
			}
			if resolverWithClientConfigFunc := refAttrCustomResolver.ResolverWithClientConfigFunc; resolverWithClientConfigFunc != nil {
				sdkConfig := g.meta.(*provider.ProviderMeta).ClientConfig
				if err := resolverWithClientConfigFunc(configMap, val, sdkConfig); err != nil {
					tflog.Error(g.ctx, fmt.Sprintf("An error has occurred while trying invoke a custom resolver with client config for attribute %s: %v", fullAttributePath, err))
				}
			}
			if refAttrCustomResolver.OmitUnresolvedRef && g.exportOmitUnresolvedRefs {
				resourceExporter.OmitUnresolvedGuidFromConfigMap(configMap, attributeConfigKey)
			}
		}

		if g.matchesExportFormat("/.*"+formatHCL+".*/") && exporter.IsJsonEncodable(fullAttributePath) {
			if vStr, ok := configMap[attributeConfigKey].(string); ok {
				decodedData, err := getDecodedData(vStr, fullAttributePath)
				if err != nil {
					tflog.Error(g.ctx, fmt.Sprintf("Error decoding JSON string: %v\n", err))
					configMap[attributeConfigKey] = vStr
				} else {
					uid := uuid.NewString()
					g.attributesDecodedMutex.Lock()
					if g.attributesDecoded == nil {
						g.attributesDecoded = make(map[string]string)
					}
					g.attributesDecoded[uid] = decodedData
					g.attributesDecodedMutex.Unlock()
					configMap[attributeConfigKey] = uid
				}
			}
		}
	}

	if exporter.RemoveFieldIfMissing(prevAttr, configMap) {
		// Missing some inner attributes causes the outer object to be removed
		return unresolvableAttrs, false
	}

	return unresolvableAttrs, true
}

// shouldResolveToDataSource returns true when a ResolveToDataSourceFunc result should be applied.
// By default, data source resolution only runs when the target type is listed in replace_with_datasource.
func (g *GenesysCloudResourceExporter) shouldResolveToDataSource(resolver *resourceExporter.RefAttrCustomResolver, dsType, dsLabel string) bool {
	if resolver.AlwaysResolveToDataSource {
		return true
	}
	return g.isDataSource(dsType, dsLabel, "")
}

// resolveValueToDataSource invokes a custom resolver method to add a data source to the export and
// update an attribute to reference the data source
func (g *GenesysCloudResourceExporter) resolveValueToDataSource(exporter *resourceExporter.ResourceExporter, configMap map[string]any, attribute string, originalValue any) {
	// return if ResolveToDataSourceFunc does not exist for this attribute
	refAttrCustomResolver, ok := exporter.CustomAttributeResolver[attribute]
	if !ok {
		return
	}
	resolveToDataSourceFunc := refAttrCustomResolver.ResolveToDataSourceFunc
	if resolveToDataSourceFunc == nil {
		return
	}

	sdkConfig := g.meta.(*provider.ProviderMeta).ClientConfig
	dataSourceType, dataSourceLabel, dataSourceConfig, resolve := resolveToDataSourceFunc(configMap, originalValue, sdkConfig)
	if !resolve || !g.shouldResolveToDataSource(refAttrCustomResolver, dataSourceType, dataSourceLabel) {
		return
	}

	g.addToDataSourceMaps(dataSourceType, dataSourceLabel, dataSourceConfig)
}

func attrInUnResolvableAttrs(a string, myMap map[string]*schema.Schema) (*schema.Schema, bool) {
	for k, v := range myMap {
		if k == a {
			return v, true
		}
	}
	return nil, false
}

func removeZeroValues(key string, val interface{}, configMap util.JsonMap) {
	if val == nil || reflect.TypeOf(val).String() == "bool" {
		return
	}
	if reflect.ValueOf(val).IsZero() {
		configMap[key] = nil
	}
}

// Identify the parent config map and if the resources have further dependent resources add a new attribute depends_on
func (g *GenesysCloudResourceExporter) addDependsOnValues(key string, configMap util.JsonMap) {
	tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] Called for resource key=%s", key))

	g.dependsListMutex.RLock()
	list, exists := g.dependsList[key]
	// Get available keys and full state for debugging (while holding the lock)
	availableKeys := make([]string, 0, len(g.dependsList))
	totalDependsListSize := len(g.dependsList)
	fullDependsListState := make(map[string][]string)
	for k, v := range g.dependsList {
		availableKeys = append(availableKeys, k)
		fullDependsListState[k] = make([]string, len(v))
		copy(fullDependsListState[k], v)
	}
	g.dependsListMutex.RUnlock()

	// Log the complete dependsList state
	tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] Current dependsList state: total entries=%d, keys: %v",
		totalDependsListSize, availableKeys))
	for k, v := range fullDependsListState {
		if len(v) > 0 {
			tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] dependsList[%s] = %v (count=%d)", k, v, len(v)))
		}
	}

	if !exists {
		tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] No dependsList entry found for key=%s. Total dependsList size=%d, available keys: %v",
			key, totalDependsListSize, availableKeys))
		return
	}
	tflog.Info(g.ctx, fmt.Sprintf("[addDependsOnValues] Found dependsList for resource key=%s: %v (count=%d)", key, list, len(list)))
	tflog.Info(g.ctx, fmt.Sprintf("[addDependsOnValues] Resource %s dependsList DETAIL: %v", key, list))

	// Build a quick lookup map from resource ID to resource (thread-safe access)
	resources := g.getResources()
	tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] Retrieved %d resources from getResources() for key=%s", len(resources), key))

	resourceMap := make(map[string]resourceExporter.ResourceInfo)
	for _, resource := range resources {
		resourceMap[resource.State.ID] = resource
	}

	resource, found := resourceMap[key]
	if found && g.isDataSource(resource.Type, resource.BlockLabel, resource.OriginalLabel) {
		tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] Skipping data source for key=%s", key))
		return
	}

	resourceDependsList := make([]string, 0)
	resolvedCount := 0
	unresolvedCount := 0

	for _, res := range list {
		parts := strings.SplitN(res, ".", 2)
		if len(parts) != 2 {
			tflog.Warn(g.ctx, fmt.Sprintf("[addDependsOnValues] Invalid dependency format for key=%s: %s", key, res))
			continue
		}
		prefix, id := parts[0], parts[1]

		resource, found := resourceMap[id]
		if !found {
			tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] Dependent resource not found in resourceMap: key=%s, dependency=%s, id=%s", key, res, id))
			unresolvedCount++
			continue
		}

		resourceName := fmt.Sprintf("%s.%s", prefix, resource.BlockLabel)
		if g.isDataSource(resource.Type, resource.BlockLabel, resource.OriginalLabel) {
			resourceName = "data." + resourceName
		}

		dependsOnString := fmt.Sprintf("$dep$%s$dep$", resourceName)
		resourceDependsList = append(resourceDependsList, dependsOnString)
		resolvedCount++
		tflog.Debug(g.ctx, fmt.Sprintf("[addDependsOnValues] Resolved dependency: key=%s -> %s (id=%s)", key, dependsOnString, id))
	}

	if len(resourceDependsList) > 0 {
		configMap["depends_on"] = resourceDependsList
		tflog.Info(g.ctx, fmt.Sprintf("[addDependsOnValues] SUCCESS: Added depends_on to resource key=%s with %d dependencies (resolved=%d, unresolved=%d): %v",
			key, len(resourceDependsList), resolvedCount, unresolvedCount, resourceDependsList))
	} else {
		tflog.Warn(g.ctx, fmt.Sprintf("[addDependsOnValues] WARNING: No valid dependencies resolved for key=%s. Total dependencies in list=%d, unresolved=%d",
			key, len(list), unresolvedCount))
	}
}

func escapeString(strValue string) string {
	// Check for any '${' or '%{' in the exported string and escape them
	// https://www.terraform.io/docs/language/expressions/strings.html#escape-sequences
	escapedVal := strings.ReplaceAll(strValue, "${", "$${")
	escapedVal = strings.ReplaceAll(escapedVal, "%{", "%%{")
	return escapedVal
}

func (g *GenesysCloudResourceExporter) sanitizeConfigArray(
	resource resourceExporter.ResourceInfo,
	anArray []interface{},
	currAttr string,
	exporters map[string]*resourceExporter.ResourceExporter,
	exportingState bool,
	exportFormat string) ([]interface{}, []unresolvableAttributeInfo) {
	resourceType := resource.Type
	exporter := exporters[resourceType]
	result := []interface{}{}
	unresolvableAttrs := make([]unresolvableAttributeInfo, 0)
	for _, val := range anArray {
		switch val.(type) {
		case map[string]interface{}:
			// Only include in the result if sanitizeConfigMap returns true and the map is not empty
			currMap := val.(map[string]interface{})
			nestedUnresolved, res := g.sanitizeConfigMap(resource, currMap, currAttr, exporters, exportingState, exportFormat, false)
			unresolvableAttrs = append(unresolvableAttrs, nestedUnresolved...)
			if res && len(currMap) > 0 {
				result = append(result, val)
			}
		case []interface{}:
			arr, nestedUnresolved := g.sanitizeConfigArray(resource, val.([]interface{}), currAttr, exporters, exportingState, exportFormat)
			unresolvableAttrs = append(unresolvableAttrs, nestedUnresolved...)
			if len(arr) > 0 {
				result = append(result, arr)
			}
		case *schema.Set:
			arr, nestedUnresolved := g.sanitizeConfigArray(resource, val.(*schema.Set).List(), currAttr, exporters, exportingState, exportFormat)
			unresolvableAttrs = append(unresolvableAttrs, nestedUnresolved...)
			if len(arr) > 0 {
				result = append(result, arr)
			}
		case string:
			// Check if we are on a reference attribute and update value in array
			strVal := val.(string)
			if refSettings := exporter.GetRefAttrSettings(currAttr); refSettings != nil {
				referenceVal := g.resolveReference(refSettings, strVal, exporters, exportingState)

				// If unresolved, allow a custom resolver to map this GUID to a data source reference
				if referenceVal == strVal {
					if refAttrCustomResolver, ok := exporter.CustomAttributeResolver[currAttr]; ok && refAttrCustomResolver.ResolveToDataSourceFunc != nil {
						sdkConfig := g.meta.(*provider.ProviderMeta).ClientConfig
						dsType, dsLabel, dsConfig, resolve := refAttrCustomResolver.ResolveToDataSourceFunc(nil, strVal, sdkConfig)
						if resolve && g.shouldResolveToDataSource(refAttrCustomResolver, dsType, dsLabel) {
							g.addToDataSourceMaps(dsType, dsLabel, dsConfig)
							referenceVal = fmt.Sprintf("${data.%s.%s.id}", dsType, dsLabel)
						}
					}
				}

				if referenceVal != "" {
					result = append(result, referenceVal)
				}
			} else {
				result = append(result, escapeString(strVal))
			}
		default:
			result = append(result, val)
		}
	}
	return result, unresolvableAttrs
}

func (g *GenesysCloudResourceExporter) populateConfigExcluded(exporters map[string]*resourceExporter.ResourceExporter, configExcluded []string) diag.Diagnostics {
	for _, excluded := range configExcluded {
		matchFound := false
		resourceIdx := strings.Index(excluded, ".")
		if resourceIdx == -1 {
			return diag.Errorf("Invalid excluded_attribute %s", excluded)
		}

		if len(excluded) == resourceIdx {
			return diag.Errorf("excluded_attributes value %s does not contain an attribute", excluded)
		}

		resourceTypePattern := excluded[:resourceIdx]
		// identify all the resource types which match the regex
		exporter := exporters[resourceTypePattern]
		if exporter == nil {
			for resourceType, exporter1 := range exporters {
				match, _ := regexp.MatchString(resourceTypePattern, resourceType)

				if match {
					excludedAttr := excluded[resourceIdx+1:]
					exporter1.AddExcludedAttribute(excludedAttr)
					tflog.Info(g.ctx, fmt.Sprintf("Excluding attribute %s on %s resources.", excludedAttr, resourceTypePattern))
					matchFound = true
					continue
				}
			}

			if !matchFound {
				if g.addDependsOn {
					excludedAttr := excluded[resourceIdx+1:]
					tflog.Warn(g.ctx, fmt.Sprintf("Ignoring exclude attribute %s on %s resources. Since exporter is not retrieved", excludedAttr, resourceTypePattern))
					continue
				} else {
					return diag.Errorf("Resource %s in excluded_attributes is not being exported.", resourceTypePattern)
				}
			}
		} else {
			excludedAttr := excluded[resourceIdx+1:]
			exporter.AddExcludedAttribute(excludedAttr)
			tflog.Info(g.ctx, fmt.Sprintf("Excluding attribute %s on %s resources.", excludedAttr, resourceTypePattern))
		}
	}
	return nil
}

// removeUserDefinedExcludedAttributesFromConfigMaps applies the user-configured
// exclude_attributes directly to the final resourceTypesMaps before output.
// This ensures exclusions work regardless of when a resource type was discovered
// during dependency resolution. Hardcoded ExcludedAttributes defined in resource
// schemas are handled separately by IsAttributeExcluded during sanitizeConfigMap.
func (g *GenesysCloudResourceExporter) removeUserDefinedExcludedAttributesFromConfigMaps() (diags diag.Diagnostics) {
	excludedAttrs, ok := g.d.GetOk("exclude_attributes")
	if !ok {
		return nil
	}

	// Parse exclude_attributes into a map of resourceType -> []attributes
	exclusionsByType := make(map[string][]string)  // exact type -> attrs
	exclusionPatterns := make(map[string][]string) // regex pattern -> attrs
	for _, excluded := range lists.InterfaceListToStrings(excludedAttrs.([]interface{})) {
		resourceIdx := strings.Index(excluded, ".")
		if resourceIdx == -1 || len(excluded) == resourceIdx {
			tflog.Warn(g.ctx, fmt.Sprintf("Skipping invalid exclude_attributes entry (missing attribute path): %s", excluded))
			continue
		}
		resourceTypePattern := excluded[:resourceIdx]
		attrPath := excluded[resourceIdx+1:]
		// If the pattern is a literal resource type name (no regex metacharacters), use exact match
		if regexp.QuoteMeta(resourceTypePattern) == resourceTypePattern {
			exclusionsByType[resourceTypePattern] = append(exclusionsByType[resourceTypePattern], attrPath)
		} else {
			exclusionPatterns[resourceTypePattern] = append(exclusionPatterns[resourceTypePattern], attrPath)
		}
	}

	// Apply to resourceTypesMaps
	g.resourceTypesMapsMutex.Lock()
	for resourceType, blockMaps := range g.resourceTypesMaps {
		attrsToExclude, diagErr := g.getExcludedAttrsForType(resourceType, exclusionsByType, exclusionPatterns)
		if diagErr != nil {
			return diagErr
		}
		if len(attrsToExclude) == 0 {
			continue
		}
		for _, configMap := range blockMaps {
			removeExcludedAttrsFromMap(configMap, attrsToExclude, "")
		}
	}
	g.resourceTypesMapsMutex.Unlock()
	return nil
}

// getExcludedAttrsForType returns the list of attribute paths to exclude for a given resource type.
func (g *GenesysCloudResourceExporter) getExcludedAttrsForType(resourceType string, exactMap map[string][]string, patternMap map[string][]string) ([]string, diag.Diagnostics) {
	attrs := exactMap[resourceType]
	for pattern, patternAttrs := range patternMap {
		if match, err := regexp.MatchString(pattern, resourceType); match {
			if err != nil {
				return nil, diag.Errorf("Error compiling regexp pattern %s for excluded attributes", pattern)
			}
			attrs = append(attrs, patternAttrs...)
		}
	}
	return attrs, nil
}

// removeExcludedAttrsFromMap nils out excluded attributes from a config map, supporting nested paths.
func removeExcludedAttrsFromMap(configMap util.JsonMap, excludedAttrs []string, prefix string) {
	for key, val := range configMap {
		fullPath := key
		if prefix != "" {
			fullPath = prefix + "." + key
		}

		for _, excluded := range excludedAttrs {
			if excluded == fullPath || strings.HasPrefix(fullPath, excluded+".") {
				configMap[key] = nil
				break
			}
		}

		// Recurse into nested maps
		if nestedMap, ok := val.(map[string]interface{}); ok {
			removeExcludedAttrsFromMap(nestedMap, excludedAttrs, fullPath)
		}
		// Recurse into arrays of maps
		if arr, ok := val.([]interface{}); ok {
			for _, item := range arr {
				if nestedMap, ok := item.(map[string]interface{}); ok {
					removeExcludedAttrsFromMap(nestedMap, excludedAttrs, fullPath)
				}
			}
		}
	}
}

// removeAllNilNestedBlocks removes nested block values (a map, or a list/set of maps) from a
// sanitized config map when the block carries no information at all — i.e. every field inside
// the block is nil. It recurses depth-first so that a block emptied only by the removal of a
// deeper empty child block is itself removed.
//
// It is intentionally conservative: only nil values count as "empty". Any non-nil value keeps
// the block, including a non-nil empty slice ([]interface{}{}) produced by AllowEmptyArrays and
// any scalar/zero value the exporter chose to keep. Non-map arrays (e.g. lists of strings) are
// never treated as blocks and are left untouched.
func removeAllNilNestedBlocks(configMap map[string]interface{}) {
	for key, val := range configMap {
		switch v := val.(type) {
		case map[string]interface{}:
			removeAllNilNestedBlocks(v)
			if isAllNilMap(v) {
				delete(configMap, key)
			}
		case []interface{}:
			// Only treat this as a block list if its elements are maps. Leave lists of
			// scalars (and AllowEmptyArrays empty slices) exactly as they are.
			kept := make([]interface{}, 0, len(v))
			sawMap := false
			for _, item := range v {
				if itemMap, ok := item.(map[string]interface{}); ok {
					sawMap = true
					removeAllNilNestedBlocks(itemMap)
					if !isAllNilMap(itemMap) {
						kept = append(kept, itemMap)
					}
				} else {
					kept = append(kept, item)
				}
			}
			if !sawMap {
				// Not a block list (scalars only, or empty slice) — leave untouched.
				continue
			}
			if len(kept) == 0 {
				delete(configMap, key)
			} else {
				configMap[key] = kept
			}
		}
	}
}

// isAllNilMap reports whether a map has no entries, or every entry has a nil value.
func isAllNilMap(m map[string]interface{}) bool {
	for _, v := range m {
		if v != nil {
			return false
		}
	}
	return true
}

func (g *GenesysCloudResourceExporter) resolveReference(refSettings *resourceExporter.RefAttrSettings, refID string, exporters map[string]*resourceExporter.ResourceExporter, exportingState bool) string {
	if lists.ItemInSlice(refID, refSettings.AltValues) {
		// This is not actually a reference to another object. Keep the value
		return refID
	}

	if exporters[refSettings.RefType] != nil {
		// Get the sanitized label from the ID returned as a reference expression
		if idMetaMap := exporters[refSettings.RefType].SanitizedResourceMap; idMetaMap != nil {
			meta := idMetaMap[refID]
			if meta != nil && meta.BlockLabel != "" {
				if g.isDataSource(refSettings.RefType, meta.BlockLabel, meta.OriginalLabel) && g.resourceIdExists(refID, nil) {
					return fmt.Sprintf("${%s.%s.%s.id}", "data", refSettings.RefType, meta.BlockLabel)
				}
				if g.resourceIdExists(refID, nil) {
					return fmt.Sprintf("${%s.%s.id}", refSettings.RefType, meta.BlockLabel)
				}
			}
		}
	}
	g.buildSecondDepsMutex.Lock()
	defer g.buildSecondDepsMutex.Unlock()

	if g.buildSecondDeps == nil || len(g.buildSecondDeps) == 0 {
		g.buildSecondDeps = make(map[string][]string)
	}
	guidList, exists := g.buildSecondDeps[refSettings.RefType]
	if exists {
		// Check if refID already exists in list
		present := false
		for _, element := range guidList {
			if element == refID {
				present = true // String found in the slice
			}
		}
		if !present {
			g.buildSecondDeps[refSettings.RefType] = append(guidList, refID)
		}
	} else {
		g.buildSecondDeps[refSettings.RefType] = []string{refID}
	}

	return refID
}

func (g *GenesysCloudResourceExporter) resourceIdExists(refID string, existingResources []resourceExporter.ResourceInfo) bool {
	if !g.addDependsOn {
		return true
	}
	if existingResources != nil {
		for _, resource := range existingResources {
			if refID == resource.State.ID {
				return true
			}
		}
	}
	// Thread-safe access to resources
	resources := g.getResources()
	for _, resource := range resources {
		if refID == resource.State.ID {
			return true
		}
	}
	tflog.Warn(g.ctx, fmt.Sprintf("Resource present in sanitizedConfigMap and not present in resources section %v", refID))
	return false
}

func (g *GenesysCloudResourceExporter) isDataSource(resType string, resLabel, originalLabel string) bool {
	// Thread-safe access to replaceWithDatasource
	g.replaceWithDatasourceMutex.Lock()
	defer g.replaceWithDatasourceMutex.Unlock()
	return g.containsElementUnsafe(g.replaceWithDatasource, resType, resLabel, originalLabel)
}

// containsElementUnsafe is not thread-safe and should only be called with proper locking
func (g *GenesysCloudResourceExporter) containsElementUnsafe(elements []string, resType, resLabel, originalLabel string) bool {
	for _, element := range elements {
		// Allow type-only match (equivalent to "type::")
		if element == resType {
			return true
		}
		if element == resType+"::"+resLabel || fetchByRegex(element, resType, resLabel, originalLabel) {
			return true
		}
	}
	return false
}

func fetchByRegex(fullString string, resType string, resLabel, originalLabel string) bool {
	if strings.Contains(fullString, "::") && strings.Split(fullString, "::")[0] == resType {
		i := strings.Index(fullString, "::")
		regexStr := fullString[i+2:]

		match := matchRegex(regexStr, resLabel)
		// If filter label matches original label
		if match {
			return match
		}

		if originalLabel != "" {
			// If filter label matches original label
			match := matchRegex(regexStr, originalLabel)
			return match
		}
	}
	return false
}

func matchRegex(regexStr string,
	label string) bool {
	sanitizer := resourceExporter.NewSanitizerProvider()
	match, _ := regexp.MatchString(regexStr, label)
	if match {
		return match
	}
	sanitizedMatch, _ := regexp.MatchString(regexStr, sanitizer.S.SanitizeResourceBlockLabel(label))
	return sanitizedMatch
}

func (g *GenesysCloudResourceExporter) verifyTerraformState() diag.Diagnostics {

	if exists := featureToggles.StateComparisonTrue(); exists {
		if g.matchesExportFormat("/.*" + formatHCL + ".*/") {
			tfstatePath, _ := getFilePath(g.d, defaultTfStateFile)
			hclExporter := NewTfStateExportReader(tfstatePath, g.exportDirPath)
			hclExporter.compareExportAndTFState()
		}
	}

	return nil
}

func (g *GenesysCloudResourceExporter) matchesExportFormat(formats ...string) bool {
	// Normalize format first
	exportFormat := g.exportFormat
	if exportFormat == formatHCLJSON {
		exportFormat = formatJSONHCL
	}

	// Check against normalized format
	for _, format := range formats {
		if strings.HasPrefix(format, "/") && strings.HasSuffix(format, "/") {
			pattern := strings.Trim(format, "/")
			regex, err := regexp.Compile(pattern)
			if err != nil {
				tflog.Warn(g.ctx, fmt.Sprintf("Invalid regex pattern: %s", pattern))
				continue
			}
			if regex.MatchString(exportFormat) {
				return true
			}
		} else if exportFormat == format {
			return true
		}
	}
	return false
}

// recordMrMoResourceExport appends refreshed resource state for MRMO export-by-type.
// getResourcesForType invokes getResourceState concurrently per instance, so writes
// to the shared MRMO export maps must be serialized.
func (g *GenesysCloudResourceExporter) recordMrMoResourceExport(resType string, resourceData *schema.ResourceData) {
	g.resourcesExportedForMrMoMutex.Lock()
	defer g.resourcesExportedForMrMoMutex.Unlock()

	g.resourceExportedForMrMo = resourceData
	if g.resourcesExportedForMrMo == nil {
		tmp := make(map[string][]*schema.ResourceData)
		g.resourcesExportedForMrMo = &tmp
	}
	if (*g.resourcesExportedForMrMo)[resType] == nil {
		(*g.resourcesExportedForMrMo)[resType] = make([]*schema.ResourceData, 0)
	}
	(*g.resourcesExportedForMrMo)[resType] = append((*g.resourcesExportedForMrMo)[resType], resourceData)
}

func (g *GenesysCloudResourceExporter) mrMoResourceDataList(resType string) []*schema.ResourceData {
	g.resourcesExportedForMrMoMutex.Lock()
	defer g.resourcesExportedForMrMoMutex.Unlock()

	if g.resourcesExportedForMrMo == nil {
		return make([]*schema.ResourceData, 0)
	}
	if list := (*g.resourcesExportedForMrMo)[resType]; list != nil {
		return list
	}
	return make([]*schema.ResourceData, 0)
}

// Helper methods for thread-safe access to shared state
func (g *GenesysCloudResourceExporter) addReplaceWithDatasource(item string) {
	g.replaceWithDatasourceMutex.Lock()
	defer g.replaceWithDatasourceMutex.Unlock()
	g.replaceWithDatasource = append(g.replaceWithDatasource, item)
}

func (g *GenesysCloudResourceExporter) addResources(newResources []resourceExporter.ResourceInfo) {
	g.resourcesMutex.Lock()
	defer g.resourcesMutex.Unlock()
	g.resources = append(g.resources, newResources...)
}

func (g *GenesysCloudResourceExporter) addUnresolvedAttrs(attrs []unresolvableAttributeInfo) {
	g.unresolvedAttrsMutex.Lock()
	defer g.unresolvedAttrsMutex.Unlock()
	g.unresolvedAttrs = append(g.unresolvedAttrs, attrs...)
}

func (g *GenesysCloudResourceExporter) setResourceTypesMaps(maps map[string]ResourceJSONMaps) {
	g.resourceTypesMapsMutex.Lock()
	defer g.resourceTypesMapsMutex.Unlock()
	g.resourceTypesMaps = maps
}

func (g *GenesysCloudResourceExporter) setDataSourceTypesMaps(maps map[string]ResourceJSONMaps) {
	g.dataSourceTypesMapsMutex.Lock()
	defer g.dataSourceTypesMapsMutex.Unlock()
	g.dataSourceTypesMaps = maps
}

func (g *GenesysCloudResourceExporter) getResourceTypesMaps() map[string]ResourceJSONMaps {
	g.resourceTypesMapsMutex.RLock()
	defer g.resourceTypesMapsMutex.RUnlock()
	return g.resourceTypesMaps
}

func (g *GenesysCloudResourceExporter) getDataSourceTypesMaps() map[string]ResourceJSONMaps {
	g.dataSourceTypesMapsMutex.RLock()
	defer g.dataSourceTypesMapsMutex.RUnlock()
	return g.dataSourceTypesMaps
}

func (g *GenesysCloudResourceExporter) getResources() []resourceExporter.ResourceInfo {
	g.resourcesMutex.Lock()
	defer g.resourcesMutex.Unlock()
	return g.resources
}

func (g *GenesysCloudResourceExporter) getUnresolvedAttrs() []unresolvableAttributeInfo {
	g.unresolvedAttrsMutex.Lock()
	defer g.unresolvedAttrsMutex.Unlock()
	return g.unresolvedAttrs
}
