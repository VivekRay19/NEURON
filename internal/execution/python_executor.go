package execution

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	pythonadapter "github.com/nexus/examples/adapters/python"
)

// PythonExecutor implements TaskExecutor for Python execution tasks.
type PythonExecutor struct {
	mu      sync.RWMutex
	running map[string]context.CancelFunc
}

// NewPythonExecutor creates a new Python executor.
func NewPythonExecutor() *PythonExecutor {
	return &PythonExecutor{
		running: make(map[string]context.CancelFunc),
	}
}

// RuntimeID returns the unique identifier for this executor's runtime.
func (e *PythonExecutor) RuntimeID() string {
	return "python"
}

// RuntimeVersion returns the version of this executor's runtime.
func (e *PythonExecutor) RuntimeVersion() string {
	return "1.0"
}

// Cancel signals the executor to cancel any ongoing execution for the given task.
func (e *PythonExecutor) Cancel(taskID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cancel, ok := e.running[taskID]; ok {
		cancel()
		return nil
	}
	return fmt.Errorf("task %s not running", taskID)
}

// SupportedTaskTypes returns the task types this executor can handle.
func (e *PythonExecutor) SupportedTaskTypes() []string {
	return []string{
		"python_script",
		"python_batch",
		"python_ai_inference",
		"python_ml_train",
		"python_data_processing",
	}
}

// Execute runs a Python task and returns the result.
func (e *PythonExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var result *TaskExecutionResult
	var err error

	// Determine task type and execute appropriate handler
	switch req.TaskType {
	case "python_script":
		result, err = e.executeScript(ctx, req)
	case "python_batch":
		result, err = e.executeBatch(ctx, req)
	case "python_ai_inference":
		result, err = e.executeAIInference(ctx, req)
	case "python_ml_train":
		result, err = e.executeMLTrain(ctx, req)
	case "python_data_processing":
		result, err = e.executeDataProcessing(ctx, req)
	default:
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusUnsupported,
			Error:           fmt.Sprintf("unsupported task type: %s", req.TaskType),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           err.Error(),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	result.ExecutionTimeMs = time.Since(startTime).Milliseconds()
	return result, nil
}

func (e *PythonExecutor) executeScript(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload PythonScriptPayload
	var err error
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Validate script file exists
	if _, err := os.Stat(payload.ScriptFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("script file not found: %s", payload.ScriptFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve Python executable
	var pythonPath string
	pythonPath, err = pythonadapter.FindPythonExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("python executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Build command
	args := []string{payload.ScriptFile}
	args = append(args, payload.Args...)

	// Set up controlled environment - only allowlist safe variables
	env := getControlledPythonEnv(payload.Env)

	// Execute Python script
	cmd := exec.CommandContext(ctx, pythonPath, args...)
	cmd.Env = env
	cmd.Dir = filepath.Dir(payload.ScriptFile)

	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("python failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Get exit code
	exitCode := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	}

	result := PythonScriptResult{
		ExitCode: exitCode,
		Stdout:   stdout,
		Stderr:   stderr,
	}
	resultBytes, _ := json.Marshal(result)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{},
	}, nil
}

func (e *PythonExecutor) executeBatch(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	// For batch processing, each input file is processed as a separate task
	// This is handled by the adapter planning phase which creates multiple tasks
	// This executor just runs a single script with the given arguments
	return e.executeScript(ctx, req)
}

func (e *PythonExecutor) executeAIInference(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload PythonAIInferencePayload
	var err error
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Validate files exist
	if _, err := os.Stat(payload.ModelFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("model file not found: %s", payload.ModelFile),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}
	if _, err := os.Stat(payload.InputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found: %s", payload.InputFile),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Resolve Python executable
	var pythonPath string
	pythonPath, err = pythonadapter.FindPythonExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("python executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Create a temporary Python script for inference
	script := fmt.Sprintf(`
import json
import sys
import os

# Add the model directory to path
sys.path.insert(0, os.path.dirname("%s"))

try:
    # Load model based on framework
    if "%s" == "onnxruntime" or "%s" == "auto":
        import onnxruntime as ort
        session = ort.InferenceSession("%s")
        input_name = session.get_inputs()[0].name
        # Load input data (assuming numpy format)
        import numpy as np
        input_data = np.load("%s")
        outputs = session.run(None, {input_name: input_data})
        predictions = outputs[0].tolist()
    elif "%s" == "pytorch" or "%s" == "auto":
        import torch
        model = torch.jit.load("%s")
        model.eval()
        import numpy as np
        input_data = np.load("%s")
        with torch.no_grad():
            outputs = model(torch.from_numpy(input_data))
            predictions = outputs.numpy().tolist()
    elif "%s" == "tensorflow" or "%s" == "auto":
        import tensorflow as tf
        model = tf.saved_model.load("%s")
        import numpy as np
        input_data = np.load("%s")
        predictions = model(input_data).numpy().tolist()
    else:
        # Try to import and run custom inference
        import importlib.util
        spec = importlib.util.spec_from_file_location("model", "%s")
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        if hasattr(module, "predict"):
            import numpy as np
            input_data = np.load("%s")
            predictions = module.predict(input_data).tolist()
        else:
            raise ValueError("No predict function found")

    # Save output
    output_data = {
        "predictions": predictions,
        "inference_time_ms": 0  # Would measure actual time
    }
    with open("%s", "w") as f:
        json.dump(output_data, f)
except Exception as e:
    print(f"ERROR: {e}", file=sys.stderr)
    sys.exit(1)
`, payload.ModelFile, payload.Framework, payload.Framework, payload.ModelFile, payload.InputFile,
		payload.Framework, payload.Framework, payload.ModelFile, payload.InputFile,
		payload.Framework, payload.Framework, payload.ModelFile, payload.InputFile,
		payload.Framework, payload.Framework, payload.OutputFile)

	// Write script to temporary file
	scriptFile, err := os.CreateTemp("", "inference_*.py")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp script: %w", err)
	}
	defer os.Remove(scriptFile.Name())

	if _, err := scriptFile.WriteString(script); err != nil {
		return nil, fmt.Errorf("failed to write script: %w", err)
	}
	scriptFile.Close()

	// Execute inference script
	cmd := exec.CommandContext(ctx, pythonPath, scriptFile.Name())
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("inference failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Read output file
	var inferenceResult PythonAIInferenceResult
	if _, err := os.Stat(payload.OutputFile); err == nil {
		outputData, _ := os.ReadFile(payload.OutputFile)
		json.Unmarshal(outputData, &inferenceResult)
	}

	inferenceResult.ModelFile = payload.ModelFile
	inferenceResult.Framework = payload.Framework
	inferenceResult.Device = payload.Device
	inferenceResult.InferenceTimeMs = executionTimeMs

	resultBytes, _ := json.Marshal(inferenceResult)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": payload.OutputFile},
	}, nil
}

func (e *PythonExecutor) executeMLTrain(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload PythonMLTrainPayload
	var err error
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Validate files
	if _, err := os.Stat(payload.ScriptFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("script file not found: %s", payload.ScriptFile),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Resolve Python executable
	pythonPath, err := pythonadapter.FindPythonExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("python executable not found: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Build command
	args := []string{payload.ScriptFile}
	if payload.TrainDataFile != "" {
		args = append(args, "--train-data", payload.TrainDataFile)
	}
	if payload.ValDataFile != "" {
		args = append(args, "--val-data", payload.ValDataFile)
	}
	if payload.ModelOutputFile != "" {
		args = append(args, "--model-output", payload.ModelOutputFile)
	}
	args = append(args,
		"--framework", payload.Framework,
		"--device", payload.Device,
		"--epochs", fmt.Sprintf("%d", payload.Epochs),
		"--batch-size", fmt.Sprintf("%d", payload.BatchSize),
		"--learning-rate", fmt.Sprintf("%f", payload.LearningRate),
	)

	// Execute training script
	cmd := exec.CommandContext(ctx, pythonPath, args...)
	cmd.Dir = filepath.Dir(payload.ScriptFile)

	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("training failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Read output model file
	var trainResult PythonMLTrainResult
	if payload.ModelOutputFile != "" {
		if _, err := os.Stat(payload.ModelOutputFile); err == nil {
			trainResult.ModelOutputFile = payload.ModelOutputFile
		}
	}

	trainResult.Framework = payload.Framework
	trainResult.Device = payload.Device
	trainResult.TrainingTimeMs = executionTimeMs

	resultBytes, _ := json.Marshal(trainResult)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"model_output_file": payload.ModelOutputFile},
	}, nil
}

func (e *PythonExecutor) executeDataProcessing(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	// Data processing is similar to script execution
	return e.executeScript(ctx, req)
}

// Payload and Result Types

// PythonScriptPayload represents the payload for a Python script task.
type PythonScriptPayload struct {
	ScriptFile       string            `json:"script_file"`
	Args             []string          `json:"args,omitempty"`
	Env              map[string]string `json:"env,omitempty"`
	RequirementsFile string            `json:"requirements_file,omitempty"`
	MinPythonVersion string            `json:"min_python_version,omitempty"`
	MaxPythonVersion string            `json:"max_python_version,omitempty"`
	VirtualEnv       bool              `json:"virtual_env,omitempty"`
}

// PythonScriptResult represents the result of a Python script task.
type PythonScriptResult struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	Error    string `json:"error,omitempty"`
}

// PythonAIInferencePayload represents the payload for an AI inference task.
type PythonAIInferencePayload struct {
	ModelFile        string `json:"model_file"`
	InputFile        string `json:"input_file"`
	OutputFile       string `json:"output_file,omitempty"`
	Framework        string `json:"framework"`
	Device           string `json:"device"`
	BatchSize        int    `json:"batch_size"`
	RequirementsFile string `json:"requirements_file,omitempty"`
	MinPythonVersion string `json:"min_python_version,omitempty"`
	MaxPythonVersion string `json:"max_python_version,omitempty"`
	VirtualEnv       bool   `json:"virtual_env,omitempty"`
}

// PythonAIInferenceResult represents the result of an AI inference task.
type PythonAIInferenceResult struct {
	OutputFile      string `json:"output_file,omitempty"`
	Predictions     any    `json:"predictions,omitempty"`
	InferenceTimeMs int64  `json:"inference_time_ms"`
	ModelFile       string `json:"model_file"`
	Framework       string `json:"framework"`
	Device          string `json:"device"`
	Error           string `json:"error,omitempty"`
}

// PythonMLTrainPayload represents the payload for an ML training task.
type PythonMLTrainPayload struct {
	ScriptFile       string  `json:"script_file"`
	TrainDataFile    string  `json:"train_data_file,omitempty"`
	ValDataFile      string  `json:"val_data_file,omitempty"`
	ModelOutputFile  string  `json:"model_output_file,omitempty"`
	Framework        string  `json:"framework"`
	Device           string  `json:"device"`
	Epochs           int     `json:"epochs"`
	BatchSize        int     `json:"batch_size"`
	LearningRate     float64 `json:"learning_rate"`
	RequirementsFile string  `json:"requirements_file,omitempty"`
	MinPythonVersion string  `json:"min_python_version,omitempty"`
	MaxPythonVersion string  `json:"max_python_version,omitempty"`
	VirtualEnv       bool    `json:"virtual_env,omitempty"`
}

// PythonMLTrainResult represents the result of an ML training task.
type PythonMLTrainResult struct {
	ModelOutputFile string             `json:"model_output_file,omitempty"`
	Metrics         map[string]float64 `json:"metrics,omitempty"`
	TrainingTimeMs  int64              `json:"training_time_ms"`
	EpochsCompleted int                `json:"epochs_completed"`
	Framework       string             `json:"framework"`
	Device          string             `json:"device"`
	Error           string             `json:"error,omitempty"`
}

// getControlledPythonEnv returns a restricted environment for Python execution.
// Only allowlisted environment variables are passed through, plus any explicitly
// provided by the payload. This prevents leaking sensitive host environment variables.
func getControlledPythonEnv(userEnv map[string]string) []string {
	// Allowlisted environment variables that are safe to pass through
	allowlist := map[string]bool{
		"PATH":              true,
		"HOME":              true,
		"USER":              true,
		"USERNAME":          true,
		"TEMP":              true,
		"TMP":               true,
		"TMPDIR":            true,
		"PYTHONPATH":        true,
		"PYTHONHOME":        true,
		"VIRTUAL_ENV":       true,
		"CONDA_PREFIX":      true,
		"CONDA_DEFAULT_ENV": true,
		"LANG":              true,
		"LC_ALL":            true,
		"LC_CTYPE":          true,
	}

	env := []string{}
	// Add allowlisted variables from host environment
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 && allowlist[parts[0]] {
			env = append(env, e)
		}
	}

	// Add user-provided environment variables (these override allowlisted ones)
	for k, v := range userEnv {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	// Ensure PATH is always present
	hasPath := false
	for _, e := range env {
		if strings.HasPrefix(e, "PATH=") {
			hasPath = true
			break
		}
	}
	if !hasPath {
		if path := os.Getenv("PATH"); path != "" {
			env = append(env, "PATH="+path)
		}
	}

	return env
}
