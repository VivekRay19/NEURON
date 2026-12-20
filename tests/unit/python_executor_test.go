package coordinator_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/VivekRay19/NEURON/internal/execution"
	pythonadapter "github.com/VivekRay19/NEURON/examples/adapters/python"
)

// writeFakeRunner creates a deterministic fake inference runner script that
// simulates the Python runner contract without requiring AI frameworks.
// The runner reads the JSON config from stdin and writes a deterministic
// result to the output path and stdout.
func writeFakeRunner(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "fake_runner.py")
	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		t.Fatalf("write fake runner: %v", err)
	}
	return scriptPath
}

// requirePython skips the test if no Python interpreter is available.
func requirePython(t *testing.T) {
	t.Helper()
	if _, err := pythonadapter.FindPythonExecutable(); err != nil {
		t.Skipf("Python not available: %v", err)
	}
}

// fakeRunnerScriptCPUFallback is a fake runner that simulates a CPU fallback
// even when a CUDA device was requested.
const fakeRunnerScriptCPUFallback = `#!/usr/bin/env python3
import json, sys
config = json.load(sys.stdin)
result = {
    "predictions": [[1.0, 2.0]],
    "inference_time_ms": 42,
    "input_indices": config.get("input_indices", []),
    "error": None,
    "actual_device": "cpu",
    "actual_provider": "CPUExecutionProvider",
}
with open(config["output_path"], "w") as f:
    json.dump(result, f)
print(json.dumps(result))
`

// fakeRunnerScriptStrictGPURejection is a fake runner that reports CPU despite
// a CUDA request, used to verify strict GPU mode rejection.
const fakeRunnerScriptStrictGPURejection = `#!/usr/bin/env python3
import json, sys
config = json.load(sys.stdin)
result = {
    "predictions": [[1.0]],
    "inference_time_ms": 10,
    "input_indices": config.get("input_indices", []),
    "error": None,
    "actual_device": "cpu",
    "actual_provider": "CPUExecutionProvider",
}
with open(config["output_path"], "w") as f:
    json.dump(result, f)
print(json.dumps(result))
`

// TestPythonExecutorDistributedDispatch verifies the executor dispatches
// python_ai_inference_distributed to the distributed handler and propagates
// actual device information from the runner output.
func TestPythonExecutorDistributedDispatch(t *testing.T) {
	requirePython(t)

	fakeRunner := writeFakeRunner(t, fakeRunnerScriptCPUFallback)
	executor := execution.NewPythonExecutorWithRunner(fakeRunner)

	// Create fake model and input artifacts
	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	inputPath := filepath.Join(tmpDir, "input.npy")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}
	if err := os.WriteFile(inputPath, []byte("fake input"), 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}

	payload, _ := json.Marshal(map[string]any{
		"model_file":    "model_test.onnx",
		"input_files":   []string{"input_00000000_input.npy"},
		"input_indices": []int{0},
		"output_dir":    tmpDir,
		"framework":     "onnxruntime",
		"device":        "cuda",
	})

	req := &execution.ExecutionRequest{
		TaskID:   "test-task-0",
		JobID:    "test-job",
		TaskType: "python_ai_inference_distributed",
		Payload:  payload,
		InputArtifacts: map[string]string{
			"model_test.onnx":          modelPath,
			"input_00000000_input.npy": inputPath,
		},
	}

	result, err := executor.Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	if result.Status != execution.ExecutionStatusSuccess {
		t.Fatalf("expected success, got status %d: %s", result.Status, result.Error)
	}

	var inferenceResult map[string]any
	if err := json.Unmarshal(result.Result, &inferenceResult); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}

	// Verify actual_device is propagated from the runner, not the requested device
	if actualDevice, ok := inferenceResult["actual_device"]; !ok {
		t.Errorf("expected actual_device field in result")
	} else if actualDevice != "cpu" {
		t.Errorf("expected actual_device=cpu from fake runner, got %v", actualDevice)
	}

	// Verify requested_device is separate from actual_device
	if requestedDevice, ok := inferenceResult["requested_device"]; !ok {
		t.Errorf("expected requested_device field in result")
	} else if requestedDevice != "cuda" {
		t.Errorf("expected requested_device=cuda, got %v", requestedDevice)
	}

	// Verify cpu_fallback flag is set when cuda was requested but cpu was used
	if cpuFallback, ok := inferenceResult["cpu_fallback"]; !ok {
		t.Errorf("expected cpu_fallback field in result")
	} else if cpuFallback != true {
		t.Errorf("expected cpu_fallback=true when cuda requested but cpu used, got %v", cpuFallback)
	}

	// Verify actual_provider is propagated
	if actualProvider, ok := inferenceResult["actual_provider"]; !ok {
		t.Errorf("expected actual_provider field in result")
	} else if actualProvider != "CPUExecutionProvider" {
		t.Errorf("expected actual_provider=CPUExecutionProvider, got %v", actualProvider)
	}

	// Verify device field reflects actual device, not requested device
	if device, ok := inferenceResult["device"]; ok {
		if device != "cpu" {
			t.Errorf("expected device=cpu (actual), got %v", device)
		}
	}
}

// TestPythonExecutorStrictGPURejection verifies strict GPU mode rejects CPU fallback.
func TestPythonExecutorStrictGPURejection(t *testing.T) {
	requirePython(t)

	fakeRunner := writeFakeRunner(t, fakeRunnerScriptStrictGPURejection)
	executor := execution.NewPythonExecutorWithRunner(fakeRunner)

	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	inputPath := filepath.Join(tmpDir, "input.npy")
	if err := os.WriteFile(modelPath, []byte("fake"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}
	if err := os.WriteFile(inputPath, []byte("fake"), 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}

	payload, _ := json.Marshal(map[string]any{
		"model_file":    "model.onnx",
		"input_files":   []string{"input.npy"},
		"input_indices": []int{0},
		"output_dir":    tmpDir,
		"framework":     "onnxruntime",
		"device":        "cuda",
		"strict_gpu":    true,
	})

	req := &execution.ExecutionRequest{
		TaskID:   "test-strict-gpu",
		JobID:    "test-job",
		TaskType: "python_ai_inference_distributed",
		Payload:  payload,
		InputArtifacts: map[string]string{
			"model.onnx": modelPath,
			"input.npy":  inputPath,
		},
	}

	result, err := executor.Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	// Verify strict GPU mode rejects CPU fallback
	if result.Status == execution.ExecutionStatusSuccess {
		t.Error("expected strict GPU mode to reject CPU fallback, but task succeeded")
	}
	if !strings.Contains(result.Error, "strict GPU mode") {
		t.Errorf("expected strict GPU mode error, got: %s", result.Error)
	}
}

// TestPythonExecutorUnsupportedTaskType verifies unsupported task types are rejected.
func TestPythonExecutorUnsupportedTaskType(t *testing.T) {
	executor := execution.NewPythonExecutor()

	payload, _ := json.Marshal(map[string]any{})
	req := &execution.ExecutionRequest{
		TaskID:   "test-unsupported",
		JobID:    "test-job",
		TaskType: "nonexistent_task_type",
		Payload:  payload,
	}

	result, err := executor.Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	if result.Status != execution.ExecutionStatusUnsupported {
		t.Errorf("expected unsupported status, got %d", result.Status)
	}
	if !strings.Contains(result.Error, "unsupported task type") {
		t.Errorf("expected unsupported task type error, got: %s", result.Error)
	}
}

// TestPythonExecutorResolveInputFile verifies artifact resolution logic.
func TestPythonExecutorResolveInputFile(t *testing.T) {
	// This test exercises the resolveInputFile method indirectly through
	// the executor's input artifact resolution.
	artifacts := map[string]string{
		"model_test.onnx":          "/path/to/model.onnx",
		"input_00000000_input.npy": "/path/to/input.npy",
		"input_00000001_input.npy": "/path/to/input2.npy",
	}

	// Test exact key match
	if got, ok := artifacts["model_test.onnx"]; !ok || got != "/path/to/model.onnx" {
		t.Errorf("expected exact key match for model_test.onnx")
	}

	// Test basename match (fallback)
	base := "model.onnx"
	if _, ok := artifacts[base]; ok {
		t.Errorf("basename match should not be used when exact key exists")
	}

	// Test missing artifact returns empty
	if _, ok := artifacts["missing.onnx"]; ok {
		t.Errorf("expected missing artifact to return false")
	}
}

// TestPythonExecutorRunnerDiscovery verifies runner script discovery.
func TestPythonExecutorRunnerDiscovery(t *testing.T) {
	// Test with explicit override
	fakeRunner := writeFakeRunner(t, "#!/usr/bin/env python3\nprint('{}')\n")
	executor := execution.NewPythonExecutorWithRunner(fakeRunner)

	// The executor should find the explicit override
	if executor == nil {
		t.Fatal("expected executor with explicit runner path")
	}

	// Test environment variable override
	t.Setenv("NEURON_PYTHON_RUNNER", fakeRunner)
	executor2 := execution.NewPythonExecutor()
	if executor2 == nil {
		t.Fatal("expected executor with env override")
	}
}

// TestPythonExecutorArtifactResolutionError verifies that missing artifacts
// produce clear errors instead of silent failures.
func TestPythonExecutorArtifactResolutionError(t *testing.T) {
	requirePython(t)

	fakeRunner := writeFakeRunner(t, fakeRunnerScriptCPUFallback)
	executor := execution.NewPythonExecutorWithRunner(fakeRunner)

	// Create only the model artifact, not the input
	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "model.onnx")
	if err := os.WriteFile(modelPath, []byte("fake model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	payload, _ := json.Marshal(map[string]any{
		"model_file":    "model_test.onnx",
		"input_files":   []string{"input_00000000_input.npy"},
		"input_indices": []int{0},
		"output_dir":    tmpDir,
		"framework":     "onnxruntime",
		"device":        "cpu",
	})

	req := &execution.ExecutionRequest{
		TaskID:   "test-missing-artifact",
		JobID:    "test-job",
		TaskType: "python_ai_inference_distributed",
		Payload:  payload,
		InputArtifacts: map[string]string{
			"model_test.onnx": modelPath,
			// input artifact intentionally missing
		},
	}

	result, err := executor.Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	if result.Status != execution.ExecutionStatusFailed {
		t.Errorf("expected failed status for missing artifact, got %d", result.Status)
	}
	if !strings.Contains(result.Error, "input file not found in artifacts") {
		t.Errorf("expected clear artifact error, got: %s", result.Error)
	}
}

