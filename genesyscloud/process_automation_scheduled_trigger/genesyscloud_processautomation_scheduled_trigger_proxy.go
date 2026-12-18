package process_automation_scheduled_trigger

import (
	"context"
	"fmt"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	customapi "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/custom_api_client"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
)

/*
The file genesyscloud_processautomation_scheduled_trigger_proxy.go is the only place in this package that
talks to the Genesys Cloud SDK. Each operation is a swappable function pointer so unit tests can stub the API.
*/

var internalProxy *scheduledTriggerProxy

const scheduledTriggersPath = "/api/v2/processautomation/scheduledtriggers"

type createScheduledTriggerFunc func(ctx context.Context, p *scheduledTriggerProxy, body *platformclientv2.Createscheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error)
type getScheduledTriggerByIdFunc func(ctx context.Context, p *scheduledTriggerProxy, id string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error)
type getAllScheduledTriggersFunc func(ctx context.Context, p *scheduledTriggerProxy) (*[]platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error)
type getScheduledTriggerIdByNameFunc func(ctx context.Context, p *scheduledTriggerProxy, name string) (id string, retryable bool, resp *platformclientv2.APIResponse, err error)
type updateScheduledTriggerFunc func(ctx context.Context, p *scheduledTriggerProxy, id string, body *platformclientv2.Updatescheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error)
type deleteScheduledTriggerFunc func(ctx context.Context, p *scheduledTriggerProxy, id string) (*platformclientv2.APIResponse, error)

type scheduledTriggerProxy struct {
	clientConfig                    *platformclientv2.Configuration
	processAutomationApi            *platformclientv2.ProcessAutomationApi
	createScheduledTriggerAttr      createScheduledTriggerFunc
	getScheduledTriggerByIdAttr     getScheduledTriggerByIdFunc
	getAllScheduledTriggersAttr     getAllScheduledTriggersFunc
	getScheduledTriggerIdByNameAttr getScheduledTriggerIdByNameFunc
	updateScheduledTriggerAttr      updateScheduledTriggerFunc
	deleteScheduledTriggerAttr      deleteScheduledTriggerFunc
}

func newScheduledTriggerProxy(clientConfig *platformclientv2.Configuration) *scheduledTriggerProxy {
	api := platformclientv2.NewProcessAutomationApiWithConfig(clientConfig)
	return &scheduledTriggerProxy{
		clientConfig:                    clientConfig,
		processAutomationApi:            api,
		createScheduledTriggerAttr:      createScheduledTriggerFn,
		getScheduledTriggerByIdAttr:     getScheduledTriggerByIdFn,
		getAllScheduledTriggersAttr:     getAllScheduledTriggersFn,
		getScheduledTriggerIdByNameAttr: getScheduledTriggerIdByNameFn,
		updateScheduledTriggerAttr:      updateScheduledTriggerFn,
		deleteScheduledTriggerAttr:      deleteScheduledTriggerFn,
	}
}

// getScheduledTriggerProxy returns the package proxy singleton. Tests set internalProxy directly.
func getScheduledTriggerProxy(clientConfig *platformclientv2.Configuration) *scheduledTriggerProxy {
	return provider.SingletonOrFresh(&internalProxy, clientConfig, newScheduledTriggerProxy)
}

func (p *scheduledTriggerProxy) createScheduledTrigger(ctx context.Context, body *platformclientv2.Createscheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	return p.createScheduledTriggerAttr(ctx, p, body)
}

func (p *scheduledTriggerProxy) getScheduledTriggerById(ctx context.Context, id string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	return p.getScheduledTriggerByIdAttr(ctx, p, id)
}

func (p *scheduledTriggerProxy) getAllScheduledTriggers(ctx context.Context) (*[]platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	return p.getAllScheduledTriggersAttr(ctx, p)
}

func (p *scheduledTriggerProxy) getScheduledTriggerIdByName(ctx context.Context, name string) (string, bool, *platformclientv2.APIResponse, error) {
	return p.getScheduledTriggerIdByNameAttr(ctx, p, name)
}

func (p *scheduledTriggerProxy) updateScheduledTrigger(ctx context.Context, id string, body *platformclientv2.Updatescheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	return p.updateScheduledTriggerAttr(ctx, p, id, body)
}

func (p *scheduledTriggerProxy) deleteScheduledTrigger(ctx context.Context, id string) (*platformclientv2.APIResponse, error) {
	return p.deleteScheduledTriggerAttr(ctx, p, id)
}

func createScheduledTriggerFn(ctx context.Context, p *scheduledTriggerProxy, body *platformclientv2.Createscheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	_ = provider.EnsureResourceContext(ctx, ResourceType)
	return p.processAutomationApi.PostProcessautomationScheduledtriggers(*body)
}

func getScheduledTriggerByIdFn(ctx context.Context, p *scheduledTriggerProxy, id string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	_ = provider.EnsureResourceContext(ctx, ResourceType)
	return p.processAutomationApi.GetProcessautomationScheduledtrigger(id)
}

// getAllScheduledTriggersFn pages through the list endpoint by following nextUri.
// The SDK method GetProcessautomationScheduledtriggers always sends an "enabled" query parameter, which may
// filter the results, so the custom API client is used here to list every trigger regardless of state.
func getAllScheduledTriggersFn(ctx context.Context, p *scheduledTriggerProxy) (*[]platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	ctx = provider.EnsureResourceContext(ctx, ResourceType)
	c := customapi.NewClient(p.clientConfig, ResourceType)

	all := []platformclientv2.Scheduledtrigger{}
	path := scheduledTriggersPath
	var lastResp *platformclientv2.APIResponse
	for {
		page, resp, err := customapi.Do[platformclientv2.Scheduledtriggerentitylisting](ctx, c, customapi.MethodGet, path, nil, nil)
		lastResp = resp
		if err != nil {
			return nil, resp, fmt.Errorf("failed to get page of scheduled triggers: %w", err)
		}
		if page.Entities == nil || len(*page.Entities) == 0 {
			break
		}
		all = append(all, *page.Entities...)
		if page.NextUri == nil || *page.NextUri == "" {
			break
		}
		path = *page.NextUri
	}
	return &all, lastResp, nil
}

func getScheduledTriggerIdByNameFn(ctx context.Context, p *scheduledTriggerProxy, name string) (string, bool, *platformclientv2.APIResponse, error) {
	triggers, resp, err := p.getAllScheduledTriggers(ctx)
	if err != nil {
		return "", false, resp, err
	}
	for _, t := range *triggers {
		if t.Name != nil && *t.Name == name && t.Id != nil {
			return *t.Id, false, resp, nil
		}
	}
	return "", true, resp, fmt.Errorf("no scheduled trigger found with name %s", name)
}

func updateScheduledTriggerFn(ctx context.Context, p *scheduledTriggerProxy, id string, body *platformclientv2.Updatescheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
	_ = provider.EnsureResourceContext(ctx, ResourceType)
	return p.processAutomationApi.PutProcessautomationScheduledtrigger(id, *body)
}

func deleteScheduledTriggerFn(ctx context.Context, p *scheduledTriggerProxy, id string) (*platformclientv2.APIResponse, error) {
	_ = provider.EnsureResourceContext(ctx, ResourceType)
	return p.processAutomationApi.DeleteProcessautomationScheduledtrigger(id)
}
