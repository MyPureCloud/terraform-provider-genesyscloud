package screen_monitoring_settings

import (
	"context"
	"fmt"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
The genesyscloud_screen_monitoring_settings_proxy.go file contains the proxy structures and methods that interact
with the Genesys Cloud SDK. We use composition here for each function on the proxy so individual functions can be stubbed
out during testing.
*/

// internalProxy holds a proxy instance that can be used throughout the package
var internalProxy *screenMonitoringSettingsProxy

// Type definitions for each func on our proxy so we can easily mock them out later
type getScreenMonitoringSettingsFunc func(ctx context.Context, p *screenMonitoringSettingsProxy) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error)
type updateScreenMonitoringSettingsFunc func(ctx context.Context, p *screenMonitoringSettingsProxy, request *platformclientv2.Screenmonitorsettings) (*platformclientv2.APIResponse, error)

// screenMonitoringSettingsProxy contains all of the methods that call genesys cloud APIs.
type screenMonitoringSettingsProxy struct {
	clientConfig                       *platformclientv2.Configuration
	screenMonitoringApi                *platformclientv2.ScreenMonitoringApi
	getScreenMonitoringSettingsAttr    getScreenMonitoringSettingsFunc
	updateScreenMonitoringSettingsAttr updateScreenMonitoringSettingsFunc
}

// newScreenMonitoringSettingsProxy initializes the screen monitoring settings proxy with all of the data needed to communicate with Genesys Cloud
func newScreenMonitoringSettingsProxy(clientConfig *platformclientv2.Configuration) *screenMonitoringSettingsProxy {
	api := platformclientv2.NewScreenMonitoringApiWithConfig(clientConfig)
	return &screenMonitoringSettingsProxy{
		clientConfig:                       clientConfig,
		screenMonitoringApi:                api,
		getScreenMonitoringSettingsAttr:    getScreenMonitoringSettingsFn,
		updateScreenMonitoringSettingsAttr: updateScreenMonitoringSettingsFn,
	}
}

// getScreenMonitoringSettingsProxy acts as a singleton for the internalProxy. It also ensures
// that we can still proxy our tests by directly setting internalProxy package variable
func getScreenMonitoringSettingsProxy(clientConfig *platformclientv2.Configuration) *screenMonitoringSettingsProxy {
	if internalProxy == nil {
		internalProxy = newScreenMonitoringSettingsProxy(clientConfig)
	}
	return internalProxy
}

// getScreenMonitoringSettings retrieves the Genesys Cloud organization screen monitoring settings
func (p *screenMonitoringSettingsProxy) getScreenMonitoringSettings(ctx context.Context) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error) {
	return p.getScreenMonitoringSettingsAttr(ctx, p)
}

// updateScreenMonitoringSettings updates the Genesys Cloud organization screen monitoring settings
func (p *screenMonitoringSettingsProxy) updateScreenMonitoringSettings(ctx context.Context, request *platformclientv2.Screenmonitorsettings) (*platformclientv2.APIResponse, error) {
	return p.updateScreenMonitoringSettingsAttr(ctx, p, request)
}

// getScreenMonitoringSettingsFn is an implementation of the function to get the Genesys Cloud organization screen monitoring settings
func getScreenMonitoringSettingsFn(ctx context.Context, p *screenMonitoringSettingsProxy) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	settings, resp, err := p.screenMonitoringApi.GetScreenmonitorsSettings()
	if err != nil {
		return nil, resp, fmt.Errorf("failed to retrieve screen monitoring settings: %s", err)
	}
	return settings, resp, nil
}

// updateScreenMonitoringSettingsFn is an implementation of the function to update the Genesys Cloud organization screen monitoring settings.
// The PUT endpoint returns 204 with no body, so only the API response is returned.
func updateScreenMonitoringSettingsFn(ctx context.Context, p *screenMonitoringSettingsProxy, request *platformclientv2.Screenmonitorsettings) (*platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	resp, err := p.screenMonitoringApi.PutScreenmonitorsSettings(*request)
	if err != nil {
		return resp, fmt.Errorf("failed to update screen monitoring settings: %s", err)
	}
	return resp, nil
}
