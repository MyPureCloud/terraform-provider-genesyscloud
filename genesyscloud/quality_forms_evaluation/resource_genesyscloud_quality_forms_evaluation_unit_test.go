package quality_forms_evaluation

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v205/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitEvaluationFormNewTopLevelFieldsSchema(t *testing.T) {
	s := ResourceEvaluationForm().Schema

	// Writable field
	assert.True(t, s["division_id"].Optional, "division_id should be optional")
	assert.True(t, s["division_id"].Computed, "division_id should be computed")

	// Read-only fields must be Computed only
	for _, key := range []string{"weight_mode", "latest_version_form_name"} {
		assert.True(t, s[key].Computed, "%s should be computed", key)
		assert.False(t, s[key].Optional, "%s must not be settable", key)
		assert.False(t, s[key].Required, "%s must not be settable", key)
	}
}

func TestUnitEvaluationFormExporterConfig(t *testing.T) {
	exporter := EvaluationFormExporter()

	assert.Contains(t, exporter.ExcludedAttributes, "weight_mode")
	assert.Contains(t, exporter.ExcludedAttributes, "latest_version_form_name")
	assert.NotContains(t, exporter.ExcludedAttributes, "division_id")

	ref, ok := exporter.RefAttrs["division_id"]
	assert.True(t, ok, "division_id should be exported as a reference")
	assert.Equal(t, "genesyscloud_auth_division", ref.RefType)
}

func TestUnitBuildSdkDivision(t *testing.T) {
	res := ResourceEvaluationForm()

	withDivision := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"division_id": "division-123"})
	division := buildSdkDivision(withDivision)
	if assert.NotNil(t, division) {
		assert.Equal(t, "division-123", *division.Id)
	}

	withoutDivision := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	assert.Nil(t, buildSdkDivision(withoutDivision), "division must not be sent when division_id is not set")
}

func TestUnitFlattenDivisionId(t *testing.T) {
	res := ResourceEvaluationForm()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})

	divisionId := "division-456"
	flattenDivisionId(d, &platformclientv2.Writablestarrabledivision{Id: &divisionId})
	assert.Equal(t, divisionId, d.Get("division_id"))

	// A nil division in the API response must leave the existing value untouched
	flattenDivisionId(d, nil)
	assert.Equal(t, divisionId, d.Get("division_id"))
}

func TestUnitGenerateFormDivisionId(t *testing.T) {
	assert.Equal(t, "", generateFormDivisionId(""))
	assert.Equal(t, "division_id = genesyscloud_auth_division.d.id", generateFormDivisionId("genesyscloud_auth_division.d.id"))
}

func TestUnitEvaluationFormTypeSchema(t *testing.T) {
	attr := ResourceEvaluationForm().Schema["evaluation_form_type"]

	assert.True(t, attr.Optional, "evaluation_form_type should be optional")
	assert.True(t, attr.Computed, "evaluation_form_type should be computed")
	assert.False(t, attr.Required)

	for _, valid := range []string{"Traditional", "Automated"} {
		_, errs := attr.ValidateFunc(valid, "evaluation_form_type")
		assert.Empty(t, errs, "%s should be accepted", valid)
	}
	for _, invalid := range []string{"", "traditional", "Other"} {
		_, errs := attr.ValidateFunc(invalid, "evaluation_form_type")
		assert.NotEmpty(t, errs, "%q should be rejected", invalid)
	}
}

func TestUnitEvaluationFormTypeHelperReturnsNilWhenUnset(t *testing.T) {
	res := ResourceEvaluationForm()

	withType := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"evaluation_form_type": "Automated"})
	value := resourcedata.GetNillableValue[string](withType, "evaluation_form_type")
	if assert.NotNil(t, value) {
		assert.Equal(t, "Automated", *value)
	}

	withoutType := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	assert.Nil(t, resourcedata.GetNillableValue[string](withoutType, "evaluation_form_type"), "type must not be sent when not set")
}

func TestUnitGenerateFormEvaluationFormType(t *testing.T) {
	assert.Equal(t, "", generateFormEvaluationFormType(""))
	assert.Equal(t, `evaluation_form_type = "Automated"`, generateFormEvaluationFormType("Automated"))
}

func TestUnitAiScoringIdIsReadOnly(t *testing.T) {
	aiScoring := ResourceEvaluationForm().Schema["ai_scoring"].Elem.(*schema.Resource)
	id := aiScoring.Schema["id"]
	assert.True(t, id.Computed, "ai_scoring.id should be computed")
	assert.False(t, id.Optional, "ai_scoring.id is read-only in the API and must not be settable")
	assert.False(t, id.Required)
}

func TestUnitBuildSdkAiScoringDoesNotSendId(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"id": "should-not-be-sent",
			"question_group_settings": []interface{}{
				map[string]interface{}{
					"question_group_context_id": "group-1",
					"question_settings": []interface{}{
						map[string]interface{}{"question_context_id": "question-1", "enabled": true},
					},
				},
			},
		},
	}

	result := buildSdkAiScoring(input)
	if assert.NotNil(t, result) {
		assert.Nil(t, result.Id, "read-only ai_scoring.id must not be sent in the request body")
		if assert.NotNil(t, result.QuestionGroupSettings) {
			assert.Len(t, *result.QuestionGroupSettings, 1)
		}
	}
}

func TestUnitAnswerOptionBuiltInTypeValidator(t *testing.T) {
	questionGroup := ResourceEvaluationForm().Schema["question_groups"].Elem.(*schema.Resource)
	question := questionGroup.Schema["questions"].Elem.(*schema.Resource)
	answerOption := question.Schema["answer_options"].Elem.(*schema.Resource)
	builtInType := answerOption.Schema["built_in_type"]

	for _, valid := range []string{"Selected", "Unselected"} {
		_, errs := builtInType.ValidateFunc(valid, "built_in_type")
		assert.Empty(t, errs, "%s should be accepted", valid)
	}
	_, errs := builtInType.ValidateFunc("selected", "built_in_type")
	assert.NotEmpty(t, errs, "values outside the API enum should be rejected")
}

// evaluationFormUnitTestConfig returns the minimum valid resource config for the evaluation form schema.
func evaluationFormUnitTestConfig(extra map[string]interface{}) map[string]interface{} {
	config := map[string]interface{}{
		"name": "unit test evaluation form",
		"question_groups": []interface{}{
			map[string]interface{}{
				"name":   "group",
				"weight": 1.0,
				"questions": []interface{}{
					map[string]interface{}{"text": "question", "type": "freeTextQuestion"},
				},
			},
		},
	}
	for k, v := range extra {
		config[k] = v
	}
	return config
}

// stubEvaluationFormProxy installs a mocked proxy and returns pointers to the request bodies it receives.
// The mocked GET returns apiType as the form's evaluationFormType.
func stubEvaluationFormProxy(t *testing.T, apiType *string) (created **platformclientv2.Evaluationform, updated **platformclientv2.Evaluationform) {
	t.Helper()
	formId := "form-id-1"
	contextId := "context-id-1"
	var createdBody, updatedBody *platformclientv2.Evaluationform

	formResponse := func() *platformclientv2.Evaluationformresponse {
		return &platformclientv2.Evaluationformresponse{
			Id:                 platformclientv2.String(formId),
			ContextId:          platformclientv2.String(contextId),
			Name:               platformclientv2.String("unit test evaluation form"),
			EvaluationFormType: apiType,
		}
	}
	ok := &platformclientv2.APIResponse{StatusCode: http.StatusOK}

	evalProxy := &qualityFormsEvaluationProxy{}
	evalProxy.createQualityFormsEvaluationAttr = func(ctx context.Context, p *qualityFormsEvaluationProxy, f *platformclientv2.Evaluationform) (*platformclientv2.Evaluationformresponse, *platformclientv2.APIResponse, error) {
		createdBody = f
		return formResponse(), ok, nil
	}
	evalProxy.updateQualityFormsEvaluationAttr = func(ctx context.Context, p *qualityFormsEvaluationProxy, id string, f *platformclientv2.Evaluationform) (*platformclientv2.Evaluationformresponse, *platformclientv2.APIResponse, error) {
		updatedBody = f
		return formResponse(), ok, nil
	}
	evalProxy.getQualityFormsEvaluationByIdAttr = func(ctx context.Context, p *qualityFormsEvaluationProxy, id string) (*platformclientv2.Evaluationformresponse, *platformclientv2.APIResponse, error) {
		return formResponse(), ok, nil
	}
	evalProxy.getQualityFormsEvaluationsBulkContextsAttr = func(ctx context.Context, p *qualityFormsEvaluationProxy, contextIds []string) ([]platformclientv2.Evaluationformresponse, *platformclientv2.APIResponse, error) {
		return nil, ok, nil
	}
	evalProxy.getEvaluationFormRecentVerIdAttr = func(ctx context.Context, p *qualityFormsEvaluationProxy, id string) (string, *platformclientv2.APIResponse, error) {
		return id, ok, nil
	}
	internalProxy = evalProxy
	t.Cleanup(func() { internalProxy = nil })
	return &createdBody, &updatedBody
}

func unitTestProviderMeta() *provider.ProviderMeta {
	return &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}
}

func TestUnitCreateEvaluationFormSendsAndReadsBackEvaluationFormType(t *testing.T) {
	apiType := "Automated"
	created, _ := stubEvaluationFormProxy(t, &apiType)

	d := schema.TestResourceDataRaw(t, ResourceEvaluationForm().Schema, evaluationFormUnitTestConfig(map[string]interface{}{"evaluation_form_type": "Automated"}))
	diagErr := createEvaluationForm(context.Background(), d, unitTestProviderMeta())
	require.False(t, diagErr.HasError(), "create should not error: %v", diagErr)

	require.NotNil(t, *created, "proxy create should have been called")
	require.NotNil(t, (*created).EvaluationFormType, "create request must carry evaluationFormType")
	assert.Equal(t, "Automated", *(*created).EvaluationFormType)
	assert.Equal(t, "Automated", d.Get("evaluation_form_type"), "value from the API response must be stored in state")
}

func TestUnitUpdateEvaluationFormSendsEvaluationFormType(t *testing.T) {
	apiType := "Traditional"
	_, updated := stubEvaluationFormProxy(t, &apiType)

	d := schema.TestResourceDataRaw(t, ResourceEvaluationForm().Schema, evaluationFormUnitTestConfig(map[string]interface{}{"evaluation_form_type": "Traditional"}))
	d.SetId("form-id-1")
	diagErr := updateEvaluationForm(context.Background(), d, unitTestProviderMeta())
	require.False(t, diagErr.HasError(), "update should not error: %v", diagErr)

	require.NotNil(t, *updated, "proxy update should have been called")
	require.NotNil(t, (*updated).EvaluationFormType, "update request must carry evaluationFormType")
	assert.Equal(t, "Traditional", *(*updated).EvaluationFormType)
}

func TestUnitUpdateEvaluationFormOmitsEvaluationFormTypeWhenNotSet(t *testing.T) {
	_, updated := stubEvaluationFormProxy(t, nil)

	d := schema.TestResourceDataRaw(t, ResourceEvaluationForm().Schema, evaluationFormUnitTestConfig(nil))
	d.SetId("form-id-1")
	diagErr := updateEvaluationForm(context.Background(), d, unitTestProviderMeta())
	require.False(t, diagErr.HasError(), "update should not error: %v", diagErr)

	require.NotNil(t, *updated, "proxy update should have been called")
	assert.Nil(t, (*updated).EvaluationFormType, "evaluationFormType must not be sent when it is not configured")
}

func TestUnitReadEvaluationFormStoresEvaluationFormType(t *testing.T) {
	apiType := "Automated"
	stubEvaluationFormProxy(t, &apiType)

	d := schema.TestResourceDataRaw(t, ResourceEvaluationForm().Schema, evaluationFormUnitTestConfig(nil))
	d.SetId("form-id-1")
	diagErr := readEvaluationForm(context.Background(), d, unitTestProviderMeta())
	require.False(t, diagErr.HasError(), "read should not error: %v", diagErr)

	assert.Equal(t, "Automated", d.Get("evaluation_form_type"))
}
func TestUnitEvaluationFormAnswerOptionIdSchema(t *testing.T) {
	idSchema := evaluationFormAnswerOptionsResource.Schema["id"]
	assert.True(t, idSchema.Optional, "answer option id should be settable")
	assert.True(t, idSchema.Computed, "answer option id should still be read from the platform")
	assert.True(t, evaluationFormAnswerOptionsResource.Schema["context_id"].Computed)
	assert.False(t, evaluationFormAnswerOptionsResource.Schema["context_id"].Optional, "context_id must stay read-only")
}
func TestUnitBuildSdkAnswerOptionsSendsId(t *testing.T) {
	options := BuildSdkAnswerOptions([]interface{}{
		map[string]interface{}{"id": "option-1", "text": "Yes", "value": 1},
		map[string]interface{}{"id": "", "text": "No", "value": 0},
		map[string]interface{}{"text": "Maybe", "value": 2},
	})
	if assert.NotNil(t, options) && assert.Len(t, *options, 3) {
		if assert.NotNil(t, (*options)[0].Id) {
			assert.Equal(t, "option-1", *(*options)[0].Id)
		}
		assert.Nil(t, (*options)[1].Id, "an empty id must not be sent")
		assert.Nil(t, (*options)[2].Id, "a missing id must not be sent")
	}
}
func TestUnitBuildSdkAnswerOptionsKeepsIdOnMultipleSelectOptions(t *testing.T) {
	options := BuildSdkAnswerOptions([]interface{}{
		map[string]interface{}{"id": "selected-id", "value": 1, "built_in_type": "Selected"},
		map[string]interface{}{"id": "unselected-id", "value": 0, "built_in_type": "Unselected"},
	})
	if assert.NotNil(t, options) && assert.Len(t, *options, 2) {
		assert.Equal(t, "selected-id", *(*options)[0].Id)
		assert.Equal(t, "Selected", *(*options)[0].BuiltInType)
		assert.Equal(t, "unselected-id", *(*options)[1].Id)
	}
}
