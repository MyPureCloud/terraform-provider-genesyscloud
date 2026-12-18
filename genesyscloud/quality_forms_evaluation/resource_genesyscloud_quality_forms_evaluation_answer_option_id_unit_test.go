package quality_forms_evaluation

import (
	"context"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v205/platformclientv2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func answerOptionsConfig(texts []string, ids map[int]string) []interface{} {
	options := make([]interface{}, 0, len(texts))
	for i, text := range texts {
		option := map[string]interface{}{"text": text, "value": i}
		if id, ok := ids[i]; ok {
			option["id"] = id
		}
		options = append(options, option)
	}
	return options
}

func formGroupsConfig(questionOptions []interface{}, optionQuestionOptions []interface{}) []interface{} {
	question := map[string]interface{}{"text": "Q1", "answer_options": questionOptions}
	if optionQuestionOptions != nil {
		question = map[string]interface{}{
			"text": "Q1",
			"type": "multipleSelectQuestion",
			"multiple_select_option_questions": []interface{}{
				map[string]interface{}{"text": "Opt", "answer_options": optionQuestionOptions},
			},
		}
	}
	return []interface{}{map[string]interface{}{"name": "G", "weight": 1.0, "questions": []interface{}{question}}}
}

func rawAnswerOptions(texts []string, ids map[int]string) cty.Value {
	options := make([]cty.Value, 0, len(texts))
	for i, text := range texts {
		id := cty.NullVal(cty.String)
		if v, ok := ids[i]; ok {
			id = cty.StringVal(v)
		}
		options = append(options, cty.ObjectVal(map[string]cty.Value{"text": cty.StringVal(text), "id": id}))
	}
	return cty.TupleVal(options)
}

func rawFormConfig(questionOptions cty.Value, optionQuestionOptions *cty.Value) cty.Value {
	question := map[string]cty.Value{
		"answer_options":                   questionOptions,
		"multiple_select_option_questions": cty.NullVal(cty.DynamicPseudoType),
	}
	if optionQuestionOptions != nil {
		question["multiple_select_option_questions"] = cty.TupleVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{"answer_options": *optionQuestionOptions}),
		})
	}
	group := cty.ObjectVal(map[string]cty.Value{"questions": cty.TupleVal([]cty.Value{cty.ObjectVal(question)})})
	return cty.ObjectVal(map[string]cty.Value{"question_groups": cty.TupleVal([]cty.Value{group})})
}

func planUpdateData(t *testing.T, stateGroups, configGroups []interface{}, rawConfig cty.Value) *schema.ResourceData {
	t.Helper()
	res := ResourceEvaluationForm()
	d0 := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"name": "F"})
	d0.SetId("form-1")
	require.NoError(t, d0.Set("question_groups", stateGroups))
	state := d0.State()
	rc := terraform.NewResourceConfigRaw(map[string]interface{}{"name": "F", "question_groups": configGroups})
	sm := schema.InternalMap(res.Schema)
	diff, err := sm.Diff(context.Background(), state, rc, nil, nil, true)
	require.NoError(t, err)
	require.NotNil(t, diff)
	diff.RawConfig = rawConfig
	d, err := sm.Data(state, diff)
	require.NoError(t, err)
	return d
}

func sentOptionIds(options *[]platformclientv2.Answeroption) []string {
	ids := make([]string, 0)
	for _, option := range *options {
		if option.Id == nil {
			ids = append(ids, "")
		} else {
			ids = append(ids, *option.Id)
		}
	}
	return ids
}

func TestUnitUpdateDoesNotSendAnswerOptionIdsMissingFromConfig(t *testing.T) {
	texts := []string{"No", "Maybe"}
	stateOptions := answerOptionsConfig([]string{"Yes", "No", "Maybe"}, map[int]string{0: "AAA", 1: "BBB", 2: "CCC"})
	stateGroups := formGroupsConfig(stateOptions, nil)

	d := planUpdateData(t, stateGroups, formGroupsConfig(answerOptionsConfig(texts, nil), nil), rawFormConfig(rawAnswerOptions(texts, nil), nil))

	groups := *buildSdkQuestionGroups(d)
	require.Len(t, groups, 1)
	options := (*groups[0].Questions)[0].AnswerOptions
	require.NotNil(t, options)
	assert.Equal(t, []string{"", ""}, sentOptionIds(options), "state ids must not be sent when the config has no ids")
}

func TestUnitUpdateSendsOnlyAnswerOptionIdsWrittenInConfig(t *testing.T) {
	texts := []string{"Yes", "No", "Maybe"}
	stateOptions := answerOptionsConfig(texts, map[int]string{0: "AAA", 1: "BBB", 2: "CCC"})
	stateGroups := formGroupsConfig(stateOptions, nil)
	configIds := map[int]string{0: "AAA", 2: "CCC"}

	d := planUpdateData(t, stateGroups, formGroupsConfig(answerOptionsConfig(texts, configIds), nil), rawFormConfig(rawAnswerOptions(texts, configIds), nil))

	groups := *buildSdkQuestionGroups(d)
	options := (*groups[0].Questions)[0].AnswerOptions
	require.NotNil(t, options)
	assert.Equal(t, []string{"AAA", "", "CCC"}, sentOptionIds(options))
}

func TestUnitUpdateSendsOnlyConfiguredIdsOnMultipleSelectOptionQuestions(t *testing.T) {
	texts := []string{"Selected", "Unselected"}
	stateOptions := answerOptionsConfig(texts, map[int]string{0: "SEL", 1: "UNSEL"})
	stateGroups := formGroupsConfig(nil, stateOptions)
	configIds := map[int]string{0: "SEL"}
	configOptions := answerOptionsConfig(texts, configIds)
	rawOptions := rawAnswerOptions(texts, configIds)

	d := planUpdateData(t, stateGroups, formGroupsConfig(nil, configOptions), rawFormConfig(cty.NullVal(cty.DynamicPseudoType), &rawOptions))

	groups := *buildSdkQuestionGroups(d)
	optionQuestions := (*groups[0].Questions)[0].MultipleSelectOptionQuestions
	require.NotNil(t, optionQuestions)
	assert.Equal(t, []string{"SEL", ""}, sentOptionIds((*optionQuestions)[0].AnswerOptions))
}

func TestUnitBuildSdkQuestionGroupsKeepsIdsWithoutRawConfig(t *testing.T) {
	texts := []string{"Yes", "No"}
	config := formGroupsConfig(answerOptionsConfig(texts, map[int]string{0: "AAA", 1: "BBB"}), nil)
	d := schema.TestResourceDataRaw(t, ResourceEvaluationForm().Schema, map[string]interface{}{"name": "F", "question_groups": config})
	require.True(t, d.GetRawConfig().IsNull(), "data built outside a Terraform run carries no raw config")

	groups := *buildSdkQuestionGroups(d)
	options := (*groups[0].Questions)[0].AnswerOptions
	require.NotNil(t, options)
	assert.Equal(t, []string{"AAA", "BBB"}, sentOptionIds(options))
}

func TestUnitIsAnswerOptionIdConfigured(t *testing.T) {
	object := func(id cty.Value) cty.Value { return cty.ObjectVal(map[string]cty.Value{"id": id}) }
	assert.True(t, isAnswerOptionIdConfigured(object(cty.StringVal("AAA"))))
	assert.False(t, isAnswerOptionIdConfigured(object(cty.StringVal(""))))
	assert.False(t, isAnswerOptionIdConfigured(object(cty.NullVal(cty.String))))
	assert.True(t, isAnswerOptionIdConfigured(object(cty.UnknownVal(cty.String))))
}
