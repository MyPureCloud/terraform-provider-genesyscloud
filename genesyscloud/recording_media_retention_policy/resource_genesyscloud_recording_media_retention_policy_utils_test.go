package recording_media_retention_policy

import (
	"context"
	"testing"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

// Regression test: flattenCallMediaPolicyConditions must carry the duration condition through,
// otherwise exporting a call media policy silently drops it.
func TestUnitFlattenCallMediaPolicyConditionsDuration(t *testing.T) {
	target := "DURATION"
	operator := "GREATER_THAN"
	durationRange := "300000"
	mode := "Over"

	conditions := &platformclientv2.Callmediapolicyconditions{
		Duration: &platformclientv2.Durationcondition{
			DurationTarget:   &target,
			DurationOperator: &operator,
			DurationRange:    &durationRange,
			DurationMode:     &mode,
		},
	}

	flattened := flattenCallMediaPolicyConditions(conditions, nil)
	if len(flattened) != 1 {
		t.Fatalf("expected 1 flattened conditions block, got %d", len(flattened))
	}

	conditionsMap := flattened[0].(map[string]interface{})
	durationList, ok := conditionsMap["duration"].([]interface{})
	if !ok || len(durationList) != 1 {
		t.Fatalf("expected duration to be flattened into a 1-item list, got %#v", conditionsMap["duration"])
	}

	durationMap := durationList[0].(map[string]interface{})
	expected := map[string]string{
		"duration_target":   target,
		"duration_operator": operator,
		"duration_range":    durationRange,
		"duration_mode":     mode,
	}
	for key, want := range expected {
		if got := durationMap[key]; got != want {
			t.Errorf("duration.%s = %v, want %v", key, got, want)
		}
	}
}

func TestUnitFlattenCallMediaPolicyConditionsNoDuration(t *testing.T) {
	flattened := flattenCallMediaPolicyConditions(&platformclientv2.Callmediapolicyconditions{}, nil)
	if len(flattened) != 1 {
		t.Fatalf("expected 1 flattened conditions block, got %d", len(flattened))
	}
	if _, ok := flattened[0].(map[string]interface{})["duration"]; ok {
		t.Errorf("duration must not be set when the API returns none")
	}
}

func TestUnitFloat32ToFloat64KeepsDecimalValue(t *testing.T) {
	for _, want := range []float64{0.5, 12.5, 33.3, 66.67, 100} {
		if got := float32ToFloat64(float32(want)); got != want {
			t.Errorf("float32ToFloat64(float32(%v)) = %v, want %v", want, got, want)
		}
	}
}

func TestUnitBuildAssignMeteredAssignmentByAgentPercentageSampling(t *testing.T) {
	assignments := []interface{}{
		map[string]interface{}{
			"max_number_evaluations": 0,
			"percentage":             33.3,
			"minimum":                2,
			"time_zone":              "EST",
			"evaluation_form_id":     "",
			"evaluator_ids":          []interface{}{"evaluator-1"},
			"time_interval":          []interface{}{},
		},
	}

	err, built := buildAssignMeteredAssignmentByAgent(assignments, nil, context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if built == nil || len(*built) != 1 {
		t.Fatalf("expected 1 built assignment, got %#v", built)
	}

	got := (*built)[0]
	if got.Percentage == nil || *got.Percentage != float32(33.3) {
		t.Errorf("Percentage = %v, want 33.3", got.Percentage)
	}
	if got.Minimum == nil || *got.Minimum != 2 {
		t.Errorf("Minimum = %v, want 2", got.Minimum)
	}
}

func TestUnitBuildAssignMeteredAssignmentByAgentOmitsUnsetSampling(t *testing.T) {
	assignments := []interface{}{
		map[string]interface{}{
			"max_number_evaluations": 5,
			"percentage":             0.0,
			"minimum":                0,
			"time_zone":              "EST",
			"evaluation_form_id":     "",
			"evaluator_ids":          []interface{}{},
			"time_interval":          []interface{}{},
		},
	}

	err, built := buildAssignMeteredAssignmentByAgent(assignments, nil, context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := (*built)[0]
	if got.Percentage != nil {
		t.Errorf("Percentage must be nil when 0, got %v", *got.Percentage)
	}
	if got.Minimum != nil {
		t.Errorf("Minimum must be nil when 0, got %v", *got.Minimum)
	}
}

func TestUnitFlattenAssignMeteredAssignmentByAgentPercentageSampling(t *testing.T) {
	percentage := float32(33.3)
	minimum := 2
	maxEvaluations := 0

	assignments := []platformclientv2.Meteredassignmentbyagent{
		{
			MaxNumberEvaluations: &maxEvaluations,
			Percentage:           &percentage,
			Minimum:              &minimum,
		},
	}

	err, flattened := flattenAssignMeteredAssignmentByAgent(&assignments, nil, context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(flattened) != 1 {
		t.Fatalf("expected 1 flattened assignment, got %d", len(flattened))
	}

	assignmentMap := flattened[0].(map[string]interface{})
	if got := assignmentMap["percentage"]; got != 33.3 {
		t.Errorf("percentage = %v, want 33.3", got)
	}
	if got := assignmentMap["minimum"]; got != 2 {
		t.Errorf("minimum = %v, want 2", got)
	}
}

func TestUnitBuildAssignMeteredAssignmentByAgentAgentConnectedTimeCriteria(t *testing.T) {
	assignments := []interface{}{
		map[string]interface{}{
			"max_number_evaluations": 1,
			"time_zone":              "EST",
			"evaluation_form_id":     "",
			"evaluator_ids":          []interface{}{},
			"time_interval":          []interface{}{},
			"agent_connected_time_criteria": []interface{}{
				map[string]interface{}{
					"duration_target":   "DURATION",
					"duration_operator": "GREATER_THAN",
					"duration_range":    "30000",
					"duration_mode":     "Over",
				},
			},
		},
	}

	err, built := buildAssignMeteredAssignmentByAgent(assignments, nil, context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	criteria := (*built)[0].AgentConnectedTimeCriteria
	if criteria == nil {
		t.Fatalf("AgentConnectedTimeCriteria must be built when configured")
	}
	if criteria.DurationTarget == nil || *criteria.DurationTarget != "DURATION" ||
		criteria.DurationOperator == nil || *criteria.DurationOperator != "GREATER_THAN" ||
		criteria.DurationRange == nil || *criteria.DurationRange != "30000" ||
		criteria.DurationMode == nil || *criteria.DurationMode != "Over" {
		t.Errorf("unexpected AgentConnectedTimeCriteria: %+v", criteria)
	}
}

func TestUnitBuildAssignMeteredAssignmentByAgentWithoutAgentConnectedTimeCriteria(t *testing.T) {
	assignments := []interface{}{
		map[string]interface{}{
			"max_number_evaluations":        1,
			"time_zone":                     "EST",
			"evaluation_form_id":            "",
			"evaluator_ids":                 []interface{}{},
			"time_interval":                 []interface{}{},
			"agent_connected_time_criteria": []interface{}{},
		},
	}

	err, built := buildAssignMeteredAssignmentByAgent(assignments, nil, context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if (*built)[0].AgentConnectedTimeCriteria != nil {
		t.Errorf("AgentConnectedTimeCriteria must be nil when not configured")
	}
}

func TestUnitFlattenAssignMeteredAssignmentByAgentAgentConnectedTimeCriteria(t *testing.T) {
	target, operator, durationRange, mode := "DURATION_RANGE", "BETWEEN", "10000/60000", "Between"
	assignments := []platformclientv2.Meteredassignmentbyagent{
		{
			AgentConnectedTimeCriteria: &platformclientv2.Durationcondition{
				DurationTarget:   &target,
				DurationOperator: &operator,
				DurationRange:    &durationRange,
				DurationMode:     &mode,
			},
		},
	}

	err, flattened := flattenAssignMeteredAssignmentByAgent(&assignments, nil, context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	criteriaList, ok := flattened[0].(map[string]interface{})["agent_connected_time_criteria"].([]interface{})
	if !ok || len(criteriaList) != 1 {
		t.Fatalf("expected agent_connected_time_criteria as a 1-item list, got %#v", flattened[0])
	}
	criteria := criteriaList[0].(map[string]interface{})
	want := map[string]string{
		"duration_target":   target,
		"duration_operator": operator,
		"duration_range":    durationRange,
		"duration_mode":     mode,
	}
	for key, value := range want {
		if criteria[key] != value {
			t.Errorf("agent_connected_time_criteria.%s = %v, want %v", key, criteria[key], value)
		}
	}
}

func TestUnitFlattenAssignMeteredAssignmentByAgentWithoutSampling(t *testing.T) {
	maxEvaluations := 5
	assignments := []platformclientv2.Meteredassignmentbyagent{{MaxNumberEvaluations: &maxEvaluations}}

	err, flattened := flattenAssignMeteredAssignmentByAgent(&assignments, nil, context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assignmentMap := flattened[0].(map[string]interface{})
	if _, ok := assignmentMap["percentage"]; ok {
		t.Errorf("percentage must not be set when the API returns none")
	}
	if _, ok := assignmentMap["minimum"]; ok {
		t.Errorf("minimum must not be set when the API returns none")
	}
	if _, ok := assignmentMap["agent_connected_time_criteria"]; ok {
		t.Errorf("agent_connected_time_criteria must not be set when the API returns none")
	}
}
