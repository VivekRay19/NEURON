package coordinator_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	python "github.com/VivekRay19/NEURON/examples/adapters/python"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// TestPythonDistributedPlanUniqueArtifactNames verifies that distributed
// inference plans use unique deterministic logical artifact names instead
// of bare file basenames that can collide across source directories.
func TestPythonDistributedPlanUniqueArtifactNames(t *testing.T) {
	pyAdapter := python.NewAdapter()

	// Create input files with identical basenames in different directories
	tmpDir := t.TempDir()
	dirA := filepath.Join(tmpDir, "dirA")
	dirB := filepath.Join(tmpDir, "dirB")
	if err := os.MkdirAll(dirA, 0o755); err != nil {
		t.Fatalf("mkdir dirA: %v", err)
	}
	if err := os.MkdirAll(dirB, 0o755); err != nil {
		t.Fatalf("mkdir dirB: %v", err)
	}

	modelPath := filepath.Join(tmpDir, "model.onnx")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	inputA := filepath.Join(dirA, "input.npy")
	inputB := filepath.Join(dirB, "input.npy")
	if err := os.WriteFile(inputA, []byte("fake input A"), 0o600); err != nil {
		t.Fatalf("write input A: %v", err)
	}
	if err := os.WriteFile(inputB, []byte("fake input B"), 0o600); err != nil {
		t.Fatalf("write input B: %v", err)
	}

	request := adapter.WorkloadRequest{
		WorkloadID:   "test-distributed-names",
		AdapterID:    pyAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference_distributed",
		Config: map[string]any{
			"model_file":      modelPath,
			"input_files":     []string{inputA, inputB},
			"output_dir":      filepath.Join(tmpDir, "outputs"),
			"framework":       "onnxruntime",
			"device":          "cpu",
			"task_batch_size": 1,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := pyAdapter.Plan(context.Background(), request)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}

	// Verify input dependency names are unique
	depNames := make(map[string]bool)
	for _, dep := range plan.InputDependencies {
		if depNames[dep.Name] {
			t.Errorf("duplicate input dependency name: %s", dep.Name)
		}
		depNames[dep.Name] = true
	}

	// Verify logical names contain index and basename for determinism
	for _, dep := range plan.InputDependencies {
		if dep.Name == "input.npy" {
			t.Errorf("bare basename %q used as logical name; expected unique logical name", dep.Name)
		}
	}

	// Verify two tasks were created (one per input, batch size 1)
	if len(plan.Tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(plan.Tasks))
	}

	// Verify each task payload contains unique input files
	for i, task := range plan.Tasks {
		var payload map[string]any
		if err := json.Unmarshal(task.Payload, &payload); err != nil {
			t.Fatalf("task %d: unmarshal payload: %v", i, err)
		}
		inputFiles, ok := payload["input_files"].([]any)
		if !ok || len(inputFiles) == 0 {
			t.Errorf("task %d: expected input_files in payload", i)
			continue
		}
		for _, f := range inputFiles {
			if fname, ok := f.(string); ok {
				if fname == "input.npy" {
					t.Errorf("task %d: bare basename %q used in payload", i, fname)
				}
			}
		}
	}

	// Verify compatibility requirements advertise distributed inference capability
	if len(plan.CompatibilityRequirements.RequiredTaskTypes) == 0 {
		t.Errorf("expected required task types in compatibility requirements")
	}
	foundDistributed := false
	for _, tt := range plan.CompatibilityRequirements.RequiredTaskTypes {
		if tt == "python_ai_inference_distributed" {
			foundDistributed = true
		}
	}
	if !foundDistributed {
		t.Errorf("expected python_ai_inference_distributed in required task types, got %v", plan.CompatibilityRequirements.RequiredTaskTypes)
	}
}

// TestPythonDistributedAggregationDeterministicOrdering verifies that
// distributed aggregation produces deterministic output ordered by original
// input indices, regardless of task completion order.
func TestPythonDistributedAggregationDeterministicOrdering(t *testing.T) {
	pyAdapter := python.NewAdapter()

	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	inputs := make([]string, 4)
	for i := range inputs {
		inputs[i] = filepath.Join(tmpDir, "input.npy")
		if err := os.WriteFile(inputs[i], []byte("fake"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}
	}

	request := adapter.WorkloadRequest{
		WorkloadID:   "test-aggregation-ordering",
		AdapterID:    pyAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference_distributed",
		Config: map[string]any{
			"model_file":      modelPath,
			"input_files":     inputs,
			"output_dir":      filepath.Join(tmpDir, "outputs"),
			"framework":       "onnxruntime",
			"device":          "cpu",
			"task_batch_size": 2,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := pyAdapter.Plan(context.Background(), request)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}

	// Build task results in reverse completion order (task 1 before task 0)
	results := []adapter.TaskResult{
		{
			TaskID: plan.Tasks[1].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out1.json","predictions":[[3.0],[4.0]],"inference_time_ms":20,"input_indices":[2,3],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
		{
			TaskID: plan.Tasks[0].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out0.json","predictions":[[1.0],[2.0]],"inference_time_ms":10,"input_indices":[0,1],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
	}

	appResult, err := pyAdapter.AggregateResults(context.Background(), plan, results)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}

	if appResult.Status != adapter.ApplicationResultStatusCompleted {
		t.Errorf("expected completed status, got %s", appResult.Status)
	}

	// Parse aggregated output
	var aggOutput struct {
		TotalInputs     int              `json:"total_inputs"`
		CompletedInputs int              `json:"completed_inputs"`
		FailedInputs    int              `json:"failed_inputs"`
		ExpectedInputs  int              `json:"expected_inputs"`
		Results         []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(appResult.AggregatedOutput, &aggOutput); err != nil {
		t.Fatalf("unmarshal aggregated output: %v", err)
	}

	// Verify counts
	if aggOutput.TotalInputs != 4 {
		t.Errorf("expected total_inputs=4, got %d", aggOutput.TotalInputs)
	}
	if aggOutput.CompletedInputs != 4 {
		t.Errorf("expected completed_inputs=4, got %d", aggOutput.CompletedInputs)
	}
	if aggOutput.ExpectedInputs != 4 {
		t.Errorf("expected expected_inputs=4, got %d", aggOutput.ExpectedInputs)
	}

	// Verify results are ordered by input index (task with indices [0,1] first)
	if len(aggOutput.Results) != 2 {
		t.Fatalf("expected 2 result entries, got %d", len(aggOutput.Results))
	}
	firstIndices := aggOutput.Results[0]["input_indices"]
	if indices, ok := firstIndices.([]any); ok {
		if len(indices) > 0 {
			if first, ok := indices[0].(float64); ok && first != 0 {
				t.Errorf("expected first result to have input index 0, got %v", first)
			}
		}
	} else {
		t.Errorf("expected input_indices to be an array, got %T", firstIndices)
	}
}

// TestPythonDistributedAggregationMissingInputs verifies that missing
// input results are detected and reported.
func TestPythonDistributedAggregationMissingInputs(t *testing.T) {
	pyAdapter := python.NewAdapter()

	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	inputs := make([]string, 4)
	for i := range inputs {
		inputs[i] = filepath.Join(tmpDir, "input.npy")
		if err := os.WriteFile(inputs[i], []byte("fake"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}
	}

	request := adapter.WorkloadRequest{
		WorkloadID:   "test-aggregation-missing",
		AdapterID:    pyAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference_distributed",
		Config: map[string]any{
			"model_file":      modelPath,
			"input_files":     inputs,
			"output_dir":      filepath.Join(tmpDir, "outputs"),
			"framework":       "onnxruntime",
			"device":          "cpu",
			"task_batch_size": 2,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := pyAdapter.Plan(context.Background(), request)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}

	// Only complete one task (indices 0,1); task 1 (indices 2,3) is missing
	results := []adapter.TaskResult{
		{
			TaskID: plan.Tasks[0].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out0.json","predictions":[[1.0],[2.0]],"inference_time_ms":10,"input_indices":[0,1],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
	}

	appResult, err := pyAdapter.AggregateResults(context.Background(), plan, results)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}

	// Should be partial, not completed, because inputs 2 and 3 are missing
	if appResult.Status != adapter.ApplicationResultStatusPartial {
		t.Errorf("expected partial status for missing inputs, got %s", appResult.Status)
	}

	var aggOutput struct {
		CompletedInputs int `json:"completed_inputs"`
		MissingInputs   int `json:"missing_inputs"`
	}
	if err := json.Unmarshal(appResult.AggregatedOutput, &aggOutput); err != nil {
		t.Fatalf("unmarshal aggregated output: %v", err)
	}

	if aggOutput.CompletedInputs != 2 {
		t.Errorf("expected completed_inputs=2, got %d", aggOutput.CompletedInputs)
	}
	if aggOutput.MissingInputs != 2 {
		t.Errorf("expected missing_inputs=2, got %d", aggOutput.MissingInputs)
	}
}

// TestPythonDistributedAggregationDuplicateInputs verifies that duplicate
// input indices are detected and reported.
func TestPythonDistributedAggregationDuplicateInputs(t *testing.T) {
	pyAdapter := python.NewAdapter()

	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	inputs := make([]string, 2)
	for i := range inputs {
		inputs[i] = filepath.Join(tmpDir, "input.npy")
		if err := os.WriteFile(inputs[i], []byte("fake"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}
	}

	request := adapter.WorkloadRequest{
		WorkloadID:   "test-aggregation-duplicate",
		AdapterID:    pyAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference_distributed",
		Config: map[string]any{
			"model_file":      modelPath,
			"input_files":     inputs,
			"output_dir":      filepath.Join(tmpDir, "outputs"),
			"framework":       "onnxruntime",
			"device":          "cpu",
			"task_batch_size": 1,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := pyAdapter.Plan(context.Background(), request)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}

	// Both tasks claim the same input index (duplicate)
	results := []adapter.TaskResult{
		{
			TaskID: plan.Tasks[0].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out0.json","predictions":[[1.0]],"inference_time_ms":10,"input_indices":[0],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
		{
			TaskID: plan.Tasks[1].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out1.json","predictions":[[2.0]],"inference_time_ms":10,"input_indices":[0],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
	}

	appResult, err := pyAdapter.AggregateResults(context.Background(), plan, results)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}

	// Should be partial because input index 0 is duplicated and index 1 is missing
	if appResult.Status != adapter.ApplicationResultStatusPartial {
		t.Errorf("expected partial status for duplicate inputs, got %s", appResult.Status)
	}

	var aggOutput struct {
		CompletedInputs int `json:"completed_inputs"`
		DuplicateInputs int `json:"duplicate_inputs"`
		MissingInputs   int `json:"missing_inputs"`
	}
	if err := json.Unmarshal(appResult.AggregatedOutput, &aggOutput); err != nil {
		t.Fatalf("unmarshal aggregated output: %v", err)
	}

	if aggOutput.CompletedInputs != 1 {
		t.Errorf("expected completed_inputs=1 (deduplicated), got %d", aggOutput.CompletedInputs)
	}
	if aggOutput.DuplicateInputs != 1 {
		t.Errorf("expected duplicate_inputs=1, got %d", aggOutput.DuplicateInputs)
	}
	if aggOutput.MissingInputs != 1 {
		t.Errorf("expected missing_inputs=1, got %d", aggOutput.MissingInputs)
	}
}

// TestPythonDistributedAggregationInvalidIndices verifies that out-of-range
// input indices are rejected as malformed.
func TestPythonDistributedAggregationInvalidIndices(t *testing.T) {
	pyAdapter := python.NewAdapter()

	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	inputs := make([]string, 2)
	for i := range inputs {
		inputs[i] = filepath.Join(tmpDir, "input.npy")
		if err := os.WriteFile(inputs[i], []byte("fake"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}
	}

	request := adapter.WorkloadRequest{
		WorkloadID:   "test-aggregation-invalid-indices",
		AdapterID:    pyAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference_distributed",
		Config: map[string]any{
			"model_file":      modelPath,
			"input_files":     inputs,
			"output_dir":      filepath.Join(tmpDir, "outputs"),
			"framework":       "onnxruntime",
			"device":          "cpu",
			"task_batch_size": 1,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := pyAdapter.Plan(context.Background(), request)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}

	// Task claims input index 99 which is out of range
	results := []adapter.TaskResult{
		{
			TaskID: plan.Tasks[0].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out0.json","predictions":[[1.0]],"inference_time_ms":10,"input_indices":[99],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
		{
			TaskID: plan.Tasks[1].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out1.json","predictions":[[2.0]],"inference_time_ms":10,"input_indices":[1],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
	}

	appResult, err := pyAdapter.AggregateResults(context.Background(), plan, results)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}

	// Should be partial because index 99 is invalid and index 0 is missing
	if appResult.Status != adapter.ApplicationResultStatusPartial {
		t.Errorf("expected partial status for invalid indices, got %s", appResult.Status)
	}

	var aggOutput struct {
		CompletedInputs int `json:"completed_inputs"`
		MissingInputs   int `json:"missing_inputs"`
	}
	if err := json.Unmarshal(appResult.AggregatedOutput, &aggOutput); err != nil {
		t.Fatalf("unmarshal aggregated output: %v", err)
	}

	// Index 1 is valid and completed; index 99 is invalid (malformed); index 0 is missing
	if aggOutput.CompletedInputs != 1 {
		t.Errorf("expected completed_inputs=1, got %d", aggOutput.CompletedInputs)
	}
	if aggOutput.MissingInputs != 1 {
		t.Errorf("expected missing_inputs=1, got %d", aggOutput.MissingInputs)
	}
}

// TestPythonDistributedAggregationMalformedResults verifies that malformed
// task results are rejected rather than silently counted.
func TestPythonDistributedAggregationMalformedResults(t *testing.T) {
	pyAdapter := python.NewAdapter()

	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	inputs := make([]string, 2)
	for i := range inputs {
		inputs[i] = filepath.Join(tmpDir, "input.npy")
		if err := os.WriteFile(inputs[i], []byte("fake"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}
	}

	request := adapter.WorkloadRequest{
		WorkloadID:   "test-aggregation-malformed",
		AdapterID:    pyAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference_distributed",
		Config: map[string]any{
			"model_file":      modelPath,
			"input_files":     inputs,
			"output_dir":      filepath.Join(tmpDir, "outputs"),
			"framework":       "onnxruntime",
			"device":          "cpu",
			"task_batch_size": 1,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := pyAdapter.Plan(context.Background(), request)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}

	results := []adapter.TaskResult{
		{
			TaskID: plan.Tasks[0].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`not valid json`),
		},
		{
			TaskID: plan.Tasks[1].TaskID,
			Status: adapter.TaskResultStatusCompleted,
			Result: []byte(`{"output_file":"out1.json","predictions":[[2.0]],"inference_time_ms":10,"input_indices":[1],"model_file":"model_test.onnx","framework":"onnxruntime","device":"cpu","actual_device":"cpu","actual_provider":"CPUExecutionProvider"}`),
		},
	}

	appResult, err := pyAdapter.AggregateResults(context.Background(), plan, results)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}

	// Should be partial because one task is malformed
	if appResult.Status != adapter.ApplicationResultStatusPartial {
		t.Errorf("expected partial status for malformed results, got %s", appResult.Status)
	}

	var aggOutput struct {
		CompletedInputs int `json:"completed_inputs"`
		MissingInputs   int `json:"missing_inputs"`
	}
	if err := json.Unmarshal(appResult.AggregatedOutput, &aggOutput); err != nil {
		t.Fatalf("unmarshal aggregated output: %v", err)
	}

	if aggOutput.CompletedInputs != 1 {
		t.Errorf("expected completed_inputs=1, got %d", aggOutput.CompletedInputs)
	}
	if aggOutput.MissingInputs != 1 {
		t.Errorf("expected missing_inputs=1, got %d", aggOutput.MissingInputs)
	}
}

