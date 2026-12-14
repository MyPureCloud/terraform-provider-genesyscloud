package webdeployments_configuration_utils

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/stretchr/testify/assert"
)

// testMessengerResourceSchema is a minimal subset of the messenger schema needed by buildMessengerSettings.
func testMessengerResourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"messenger": {
			Type:     schema.TypeList,
			MaxItems: 1,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"enabled": {
						Type:     schema.TypeBool,
						Optional: true,
						Computed: true,
					},
					"rich_survey_enabled": {
						Type:     schema.TypeBool,
						Optional: true,
						Computed: true,
					},
					"apps": {
						Type:     schema.TypeList,
						MaxItems: 1,
						Optional: true,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{},
						},
					},
				},
			},
		},
	}
}

func TestUnitBuildMessengerSettingsRichSurveyEnabled(t *testing.T) {
	for _, value := range []bool{true, false} {
		d := schema.TestResourceDataRaw(t, testMessengerResourceSchema(), map[string]interface{}{
			"messenger": []interface{}{
				map[string]interface{}{
					"enabled":             true,
					"rich_survey_enabled": value,
				},
			},
		})

		settings := buildMessengerSettings(d)

		assert.NotNil(t, settings)
		assert.NotNil(t, settings.RichSurveyEnabled)
		assert.Equal(t, value, *settings.RichSurveyEnabled)
	}
}

// An unset nested bool reads as false, so the request still carries richSurveyEnabled=false.
func TestUnitBuildMessengerSettingsRichSurveyEnabledOmitted(t *testing.T) {
	d := schema.TestResourceDataRaw(t, testMessengerResourceSchema(), map[string]interface{}{
		"messenger": []interface{}{
			map[string]interface{}{
				"enabled": true,
			},
		},
	})

	settings := buildMessengerSettings(d)

	assert.NotNil(t, settings)
	assert.NotNil(t, settings.RichSurveyEnabled)
	assert.False(t, *settings.RichSurveyEnabled)
}

func TestUnitFlattenMessengerSettingsRichSurveyEnabled(t *testing.T) {
	t.Run("Set", func(t *testing.T) {
		result := FlattenMessengerSettings(&platformclientv2.Messengersettings{
			Enabled:           platformclientv2.Bool(true),
			RichSurveyEnabled: platformclientv2.Bool(true),
		})

		assert.Len(t, result, 1)
		assert.Equal(t, true, result[0].(map[string]interface{})["rich_survey_enabled"])
	})

	t.Run("Nil", func(t *testing.T) {
		result := FlattenMessengerSettings(&platformclientv2.Messengersettings{
			Enabled: platformclientv2.Bool(true),
		})

		assert.Len(t, result, 1)
		_, exists := result[0].(map[string]interface{})["rich_survey_enabled"]
		assert.False(t, exists)
	})
}
