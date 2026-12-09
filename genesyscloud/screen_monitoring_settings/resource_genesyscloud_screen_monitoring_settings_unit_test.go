package screen_monitoring_settings

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/stretchr/testify/assert"
)

// Unit Test

func generateScreenMonitoringSettingsData() platformclientv2.Screenmonitorsettings {
	return platformclientv2.Screenmonitorsettings{
		EnableAgentNotifications:                platformclientv2.Bool(true),
		MaxSimultaneousScreenMonitoringSessions: platformclientv2.Int(10),
	}
}

func buildScreenMonitoringSettingsDataMap(s platformclientv2.Screenmonitorsettings) map[string]interface{} {
	return map[string]interface{}{
		"enable_agent_notifications":                  *s.EnableAgentNotifications,
		"max_simultaneous_screen_monitoring_sessions": *s.MaxSimultaneousScreenMonitoringSessions,
	}
}

// newTestProxy returns a proxy whose getter returns the given settings. The update func is left to each test.
func newTestProxy(testSettings platformclientv2.Screenmonitorsettings) *screenMonitoringSettingsProxy {
	proxy := &screenMonitoringSettingsProxy{}
	proxy.getScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error) {
		settings := testSettings
		return &settings, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}
	return proxy
}

func TestUnitResourceScreenMonitoringSettingsCreate(t *testing.T) {
	testSettings := generateScreenMonitoringSettingsData()

	var capturedPutBody *platformclientv2.Screenmonitorsettings
	proxy := newTestProxy(testSettings)
	proxy.updateScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy, request *platformclientv2.Screenmonitorsettings) (*platformclientv2.APIResponse, error) {
		capturedPutBody = request
		return &platformclientv2.APIResponse{StatusCode: http.StatusNoContent}, nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	resourceSchema := ResourceScreenMonitoringSettings().Schema
	// A resource being created has no ID yet
	d := schema.TestResourceDataRaw(t, resourceSchema, buildScreenMonitoringSettingsDataMap(testSettings))

	diag := createScreenMonitoringSettings(ctx, d, gcloud)
	assert.Equal(t, false, diag.HasError())
	// Create must assign the fixed singleton ID
	assert.Equal(t, screenMonitoringSettingsId, d.Id())
	// Create delegates to update, so the PUT body must have been sent with both attributes
	if assert.NotNil(t, capturedPutBody) {
		if assert.NotNil(t, capturedPutBody.EnableAgentNotifications) {
			assert.Equal(t, *testSettings.EnableAgentNotifications, *capturedPutBody.EnableAgentNotifications)
		}
		if assert.NotNil(t, capturedPutBody.MaxSimultaneousScreenMonitoringSessions) {
			assert.Equal(t, *testSettings.MaxSimultaneousScreenMonitoringSessions, *capturedPutBody.MaxSimultaneousScreenMonitoringSessions)
		}
	}
	assert.Equal(t, *testSettings.EnableAgentNotifications, d.Get("enable_agent_notifications").(bool))
	assert.Equal(t, *testSettings.MaxSimultaneousScreenMonitoringSessions, d.Get("max_simultaneous_screen_monitoring_sessions").(int))
}

func TestUnitResourceScreenMonitoringSettingsRead(t *testing.T) {
	testSettings := generateScreenMonitoringSettingsData()

	internalProxy = newTestProxy(testSettings)
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	resourceSchema := ResourceScreenMonitoringSettings().Schema
	// The configured values must match the API values, otherwise the consistency checker (correctly) keeps retrying
	d := schema.TestResourceDataRaw(t, resourceSchema, buildScreenMonitoringSettingsDataMap(testSettings))
	d.SetId(screenMonitoringSettingsId)

	diag := readScreenMonitoringSettings(ctx, d, gcloud)
	assert.Equal(t, false, diag.HasError())
	assert.Equal(t, screenMonitoringSettingsId, d.Id())
	assert.Equal(t, *testSettings.EnableAgentNotifications, d.Get("enable_agent_notifications").(bool))
	assert.Equal(t, *testSettings.MaxSimultaneousScreenMonitoringSessions, d.Get("max_simultaneous_screen_monitoring_sessions").(int))
}

// TestUnitSetScreenMonitoringSettingsToResourceData verifies the API response overwrites the values held in state.
func TestUnitSetScreenMonitoringSettingsToResourceData(t *testing.T) {
	testSettings := generateScreenMonitoringSettingsData()

	resourceSchema := ResourceScreenMonitoringSettings().Schema
	d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
		"enable_agent_notifications":                  false,
		"max_simultaneous_screen_monitoring_sessions": 1,
	})

	setScreenMonitoringSettingsToResourceData(d, &testSettings)
	assert.Equal(t, true, d.Get("enable_agent_notifications").(bool))
	assert.Equal(t, 10, d.Get("max_simultaneous_screen_monitoring_sessions").(int))
}

// TestUnitGetScreenMonitoringSettingsFromResourceData verifies the request body always carries both attributes,
// including when they are false / 0 (the API rejects a body missing either).
func TestUnitGetScreenMonitoringSettingsFromResourceData(t *testing.T) {
	resourceSchema := ResourceScreenMonitoringSettings().Schema

	t.Run("non-zero values", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"enable_agent_notifications":                  true,
			"max_simultaneous_screen_monitoring_sessions": 25,
		})
		request := getScreenMonitoringSettingsFromResourceData(d)
		if assert.NotNil(t, request.EnableAgentNotifications) {
			assert.Equal(t, true, *request.EnableAgentNotifications)
		}
		if assert.NotNil(t, request.MaxSimultaneousScreenMonitoringSessions) {
			assert.Equal(t, 25, *request.MaxSimultaneousScreenMonitoringSessions)
		}
	})

	t.Run("false and zero are still sent", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"enable_agent_notifications":                  false,
			"max_simultaneous_screen_monitoring_sessions": 0,
		})
		request := getScreenMonitoringSettingsFromResourceData(d)
		if assert.NotNil(t, request.EnableAgentNotifications) {
			assert.Equal(t, false, *request.EnableAgentNotifications)
		}
		if assert.NotNil(t, request.MaxSimultaneousScreenMonitoringSessions) {
			assert.Equal(t, 0, *request.MaxSimultaneousScreenMonitoringSessions)
		}
	})
}

func TestUnitResourceScreenMonitoringSettingsUpdate(t *testing.T) {
	testSettings := generateScreenMonitoringSettingsData()

	proxy := newTestProxy(testSettings)
	proxy.updateScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy, request *platformclientv2.Screenmonitorsettings) (*platformclientv2.APIResponse, error) {
		// Verify the writable fields are marshalled correctly from resource data
		if assert.NotNil(t, request.EnableAgentNotifications) {
			assert.Equal(t, *testSettings.EnableAgentNotifications, *request.EnableAgentNotifications)
		}
		if assert.NotNil(t, request.MaxSimultaneousScreenMonitoringSessions) {
			assert.Equal(t, *testSettings.MaxSimultaneousScreenMonitoringSessions, *request.MaxSimultaneousScreenMonitoringSessions)
		}
		return &platformclientv2.APIResponse{StatusCode: http.StatusNoContent}, nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	resourceSchema := ResourceScreenMonitoringSettings().Schema
	d := schema.TestResourceDataRaw(t, resourceSchema, buildScreenMonitoringSettingsDataMap(testSettings))
	d.SetId(screenMonitoringSettingsId)

	diag := updateScreenMonitoringSettings(ctx, d, gcloud)
	assert.Equal(t, false, diag.HasError())
	assert.Equal(t, screenMonitoringSettingsId, d.Id())
}

func TestUnitResourceScreenMonitoringSettingsDelete(t *testing.T) {
	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	resourceSchema := ResourceScreenMonitoringSettings().Schema
	d := schema.TestResourceDataRaw(t, resourceSchema, buildScreenMonitoringSettingsDataMap(generateScreenMonitoringSettingsData()))
	d.SetId(screenMonitoringSettingsId)

	// Delete is a no-op for this singleton and should never error. The proxy is intentionally
	// not set: delete must not call the API.
	diag := deleteScreenMonitoringSettings(ctx, d, gcloud)
	assert.Equal(t, false, diag.HasError())
}

func TestUnitDataSourceScreenMonitoringSettingsRead(t *testing.T) {
	testSettings := generateScreenMonitoringSettingsData()

	internalProxy = newTestProxy(testSettings)
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	dataSourceSchema := DataSourceScreenMonitoringSettings().Schema
	d := schema.TestResourceDataRaw(t, dataSourceSchema, map[string]interface{}{})

	diag := dataSourceScreenMonitoringSettingsRead(ctx, d, gcloud)
	assert.Equal(t, false, diag.HasError())
	// The data source must set the fixed singleton ID and expose the settings
	assert.Equal(t, screenMonitoringSettingsId, d.Id())
	assert.Equal(t, *testSettings.EnableAgentNotifications, d.Get("enable_agent_notifications").(bool))
	assert.Equal(t, *testSettings.MaxSimultaneousScreenMonitoringSessions, d.Get("max_simultaneous_screen_monitoring_sessions").(int))
}

// TestUnitResourceScreenMonitoringSettingsReadError verifies that a non-404 API error from the
// proxy surfaces as an error diagnostic from the resource read. The custom retry timeout
// is forced to 0 so the read fails fast instead of retrying for the default 5 minutes.
func TestUnitResourceScreenMonitoringSettingsReadError(t *testing.T) {
	originalEnv := os.Getenv("GENESYSCLOUD_CUSTOM_RETRY_TIMEOUT")
	os.Setenv("GENESYSCLOUD_CUSTOM_RETRY_TIMEOUT", "0")
	defer os.Setenv("GENESYSCLOUD_CUSTOM_RETRY_TIMEOUT", originalEnv)

	proxy := &screenMonitoringSettingsProxy{}
	proxy.getScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error) {
		return nil, &platformclientv2.APIResponse{StatusCode: http.StatusInternalServerError}, fmt.Errorf("boom")
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	resourceSchema := ResourceScreenMonitoringSettings().Schema
	d := schema.TestResourceDataRaw(t, resourceSchema, buildScreenMonitoringSettingsDataMap(generateScreenMonitoringSettingsData()))
	d.SetId(screenMonitoringSettingsId)

	diag := readScreenMonitoringSettings(ctx, d, gcloud)
	assert.Equal(t, true, diag.HasError())
}

// TestUnitResourceScreenMonitoringSettingsUpdateLimitExceeded verifies that a 400 returned by the PUT
// (max sessions above the organization limit) surfaces as an error diagnostic and short-circuits
// before the read-back.
func TestUnitResourceScreenMonitoringSettingsUpdateLimitExceeded(t *testing.T) {
	proxy := &screenMonitoringSettingsProxy{}
	proxy.updateScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy, request *platformclientv2.Screenmonitorsettings) (*platformclientv2.APIResponse, error) {
		return &platformclientv2.APIResponse{StatusCode: http.StatusBadRequest}, fmt.Errorf("maxSimultaneousScreenMonitoringSessions exceeds limit of 5")
	}
	// getScreenMonitoringSettingsAttr intentionally left unset: update must fail before any read-back.
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	resourceSchema := ResourceScreenMonitoringSettings().Schema
	d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
		"enable_agent_notifications":                  true,
		"max_simultaneous_screen_monitoring_sessions": 1000,
	})
	d.SetId(screenMonitoringSettingsId)

	diag := updateScreenMonitoringSettings(ctx, d, gcloud)
	assert.Equal(t, true, diag.HasError())
}

// TestUnitDataSourceScreenMonitoringSettingsReadError verifies that an API error from the proxy
// surfaces as an error diagnostic from the data source read.
func TestUnitDataSourceScreenMonitoringSettingsReadError(t *testing.T) {
	proxy := &screenMonitoringSettingsProxy{}
	proxy.getScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error) {
		return nil, &platformclientv2.APIResponse{StatusCode: http.StatusInternalServerError}, fmt.Errorf("boom")
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	ctx := context.Background()
	gcloud := &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}

	dataSourceSchema := DataSourceScreenMonitoringSettings().Schema
	d := schema.TestResourceDataRaw(t, dataSourceSchema, map[string]interface{}{})

	diag := dataSourceScreenMonitoringSettingsRead(ctx, d, gcloud)
	assert.Equal(t, true, diag.HasError())
}

// TestUnitGetAllScreenMonitoringSettings verifies the exporter lookup: one fixed-ID entry when the
// settings can be read, nothing (and no error) on a 404, and an error for any other failure.
func TestUnitGetAllScreenMonitoringSettings(t *testing.T) {
	ctx := context.Background()
	clientConfig := &platformclientv2.Configuration{}

	t.Run("settings exist", func(t *testing.T) {
		internalProxy = newTestProxy(generateScreenMonitoringSettingsData())
		defer func() { internalProxy = nil }()

		resources, diag := getAllScreenMonitoringSettings(ctx, clientConfig)
		assert.Equal(t, false, diag.HasError())
		assert.Len(t, resources, 1)
		if meta, ok := resources[screenMonitoringSettingsId]; assert.True(t, ok) {
			assert.Equal(t, ResourceType, meta.BlockLabel)
		}
	})

	t.Run("settings not found (404)", func(t *testing.T) {
		proxy := &screenMonitoringSettingsProxy{}
		proxy.getScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error) {
			return nil, &platformclientv2.APIResponse{StatusCode: http.StatusNotFound}, fmt.Errorf("not found")
		}
		internalProxy = proxy
		defer func() { internalProxy = nil }()

		resources, diag := getAllScreenMonitoringSettings(ctx, clientConfig)
		assert.Equal(t, false, diag.HasError())
		assert.Empty(t, resources)
	})

	t.Run("other API error", func(t *testing.T) {
		proxy := &screenMonitoringSettingsProxy{}
		proxy.getScreenMonitoringSettingsAttr = func(ctx context.Context, p *screenMonitoringSettingsProxy) (*platformclientv2.Screenmonitorsettings, *platformclientv2.APIResponse, error) {
			return nil, &platformclientv2.APIResponse{StatusCode: http.StatusForbidden}, fmt.Errorf("forbidden")
		}
		internalProxy = proxy
		defer func() { internalProxy = nil }()

		_, diag := getAllScreenMonitoringSettings(ctx, clientConfig)
		assert.Equal(t, true, diag.HasError())
	})
}

// TestUnitScreenMonitoringSettingsMaxSessionsValidation verifies the plan-time validation of
// max_simultaneous_screen_monitoring_sessions.
func TestUnitScreenMonitoringSettingsMaxSessionsValidation(t *testing.T) {
	validate := ResourceScreenMonitoringSettings().Schema["max_simultaneous_screen_monitoring_sessions"].ValidateFunc

	_, errs := validate(-1, "max_simultaneous_screen_monitoring_sessions")
	assert.NotEmpty(t, errs, "negative values must be rejected")

	_, errs = validate(0, "max_simultaneous_screen_monitoring_sessions")
	assert.Empty(t, errs, "0 must be accepted")

	_, errs = validate(10, "max_simultaneous_screen_monitoring_sessions")
	assert.Empty(t, errs, "10 must be accepted")
}

// TestUnitScreenMonitoringSettingsSchema verifies the schemas are valid and both attributes are required
// on the resource and computed on the data source.
func TestUnitScreenMonitoringSettingsSchema(t *testing.T) {
	r := ResourceScreenMonitoringSettings()
	assert.NoError(t, r.InternalValidate(nil, true))
	assert.Len(t, r.Schema, 2)
	assert.True(t, r.Schema["enable_agent_notifications"].Required)
	assert.True(t, r.Schema["max_simultaneous_screen_monitoring_sessions"].Required)

	ds := DataSourceScreenMonitoringSettings()
	assert.NoError(t, ds.InternalValidate(nil, false))
	assert.True(t, ds.Schema["enable_agent_notifications"].Computed)
	assert.True(t, ds.Schema["max_simultaneous_screen_monitoring_sessions"].Computed)
}
