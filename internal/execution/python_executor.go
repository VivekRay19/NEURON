package execution

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	pythonadapter "github.com/VivekRay19/NEURON/examples/adapters/python"
)

// PythonExecutor implements TaskExecutor for Python execution tasks.
type PythonExecutor struct {
	mu      sync.RWMutex
	running map[string]context.CancelFunc
	// runnerScriptPath optionally overrides inference runner script discovery.
	// When set, it takes precedence over environment and path-based discovery.
	runnerScriptPath string
}

// NewPythonExecutor creates a new Python executor.
func NewPythonExecutor() *PythonExecutor {
	return &PythonExecutor{
		running: make(map[string]context.CancelFunc),
	}
}

// NewPythonExecutorWithRunner creates a Python executor with an explicit
// inference runner script path. Intended for tests and packaged deployments.
func NewPythonExecutorWithRunner(runnerScriptPath string) *PythonExecutor {
	return &PythonExecutor{
		running:          make(map[string]context.CancelFunc),
		runnerScriptPath: runnerScriptPath,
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
		"python_ai_inference_distributed",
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
	case "python_ai_inference_distributed":
		result, err = e.executeAIInferenceDistributed(ctx, req)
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

	// Resolve Python executable
	pythonPath, err := pythonadapter.FindPythonExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("python executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve model and input files from InputArtifacts (M19 asset pipeline)
	modelFile := e.resolveInputFile(req.InputArtifacts, payload.ModelFile)
	if modelFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("model file not found in artifacts: %s", payload.ModelFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	inputFile := e.resolveInputFile(req.InputArtifacts, payload.InputFile)
	if inputFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found in artifacts: %s", payload.InputFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Create temporary output file
	outputDir, err := os.MkdirTemp("", "inference-output-*")
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create output directory: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}
	defer os.RemoveAll(outputDir)

	outputFile := filepath.Join(outputDir, payload.OutputFile)

	// Build config for static inference runner
	config := map[string]any{
		"model_path":      modelFile,
		"input_paths":     []string{inputFile},
		"output_path":     outputFile,
		"framework":       payload.Framework,
		"device":          payload.Device,
		"input_indices":   []int{0},
		"requirements_file": payload.RequirementsFile,
		"virtual_env":     payload.VirtualEnv,
	}
	configBytes, _ := json.Marshal(config)

	// Find the static inference runner script
	runnerPath := e.findInferenceRunner()
	if runnerPath == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           "inference runner script not found",
			ExecutionTimeMs: 0,
		}, nil
	}

	// Execute static inference runner with config via stdin
	cmd := exec.CommandContext(ctx, pythonPath, runnerPath)
	cmd.Stdin = bytes.NewReader(configBytes)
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

	// Parse result from runner stdout
	var inferenceResult PythonAIInferenceResult
	if err := json.Unmarshal([]byte(stdout), &inferenceResult); err != nil {
		// Runner might have written error to stdout
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse runner output: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	if inferenceResult.Error != "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           inferenceResult.Error,
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Verify output file exists
	if _, err := os.Stat(outputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("output file not created: %s", outputFile),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Record device metadata truthfully: requested device is what the workload
	// asked for; actual device/provider are what the runner really used.
	inferenceResult.ModelFile = payload.ModelFile
	inferenceResult.Framework = payload.Framework
	inferenceResult.RequestedDevice = payload.Device
	if inferenceResult.ActualDevice == "" {
		// Runner did not report an actual device; do not claim the requested one.
		inferenceResult.ActualDevice = "unknown"
	}
	inferenceResult.CPUFallback = payload.Device != "" && payload.Device != "cpu" && inferenceResult.ActualDevice == "cpu"
	inferenceResult.Device = inferenceResult.ActualDevice
	inferenceResult.InferenceTimeMs = executionTimeMs

	resultBytes, _ := json.Marshal(inferenceResult)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": outputFile},
	}, nil
}

func (e *PythonExecutor) executeAIInferenceDistributed(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload PythonAIInferenceDistributedPayload
	var err error
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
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
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve model file from InputArtifacts
	modelFile := e.resolveInputFile(req.InputArtifacts, payload.ModelFile)
	if modelFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("model file not found in artifacts: %s", payload.ModelFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve input files from InputArtifacts
	inputFiles := make([]string, len(payload.InputFiles))
	for i, name := range payload.InputFiles {
		path := e.resolveInputFile(req.InputArtifacts, name)
		if path == "" {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusFailed,
				Error:           fmt.Sprintf("input file not found in artifacts: %s", name),
				ExecutionTimeMs: 0,
			}, nil
		}
		inputFiles[i] = path
	}

	// Create temporary output directory
	outputDir, err := os.MkdirTemp("", "inference-output-*")
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create output directory: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}
	defer os.RemoveAll(outputDir)

	// Build config for static inference runner
	config := map[string]any{
		"model_path":      modelFile,
		"input_paths":     inputFiles,
		"output_path":     filepath.Join(outputDir, "output.json"),
		"framework":       payload.Framework,
		"device":          payload.Device,
		"input_indices":   payload.InputIndices,
		"requirements_file": payload.RequirementsFile,
		"virtual_env":     payload.VirtualEnv,
	}
	configBytes, _ := json.Marshal(config)

	// Find the static inference runner script
	runnerPath := e.findInferenceRunner()
	if runnerPath == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           "inference runner script not found",
			ExecutionTimeMs: 0,
		}, nil
	}

	// Execute static inference runner with config via stdin
	cmd := exec.CommandContext(ctx, pythonPath, runnerPath)
	cmd.Stdin = bytes.NewReader(configBytes)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("distributed inference failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Parse result from runner stdout
	var inferenceResult PythonAIInferenceDistributedResult
	if err := json.Unmarshal([]byte(stdout), &inferenceResult); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse runner output: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	if inferenceResult.Error != "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           inferenceResult.Error,
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Strict GPU mode: reject CPU fallback when a non-CPU device was required.
	if payload.StrictGPU && payload.Device != "" && payload.Device != "cpu" &&
		(inferenceResult.ActualDevice == "cpu" || inferenceResult.ActualDevice == "") {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("strict GPU mode: requested device %q but actual execution device is %q", payload.Device, inferenceResult.ActualDevice),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Verify output file exists
	outputFile := filepath.Join(outputDir, "output.json")
	if _, err := os.Stat(outputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("output file not created: %s", outputFile),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Record device metadata truthfully: requested device is what the workload
	// asked for; actual device/provider are what the runner really used.
	inferenceResult.ModelFile = payload.ModelFile
	inferenceResult.Framework = payload.Framework
	inferenceResult.RequestedDevice = payload.Device
	if inferenceResult.ActualDevice == "" {
		// Runner did not report an actual device; do not claim the requested one.
		inferenceResult.ActualDevice = "unknown"
	}
	inferenceResult.CPUFallback = payload.Device != "" && payload.Device != "cpu" && inferenceResult.ActualDevice == "cpu"
	inferenceResult.Device = inferenceResult.ActualDevice
	inferenceResult.InferenceTimeMs = executionTimeMs

	resultBytes, _ := json.Marshal(inferenceResult)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": outputFile},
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
	// RequestedDevice is the device requested by the workload submission.
	RequestedDevice string `json:"requested_device,omitempty"`
	// ActualDevice is the device the model actually executed on, as reported
	// by the inference runner. Never assume this equals the requested device.
	ActualDevice string `json:"actual_device,omitempty"`
	// ActualProvider is the execution provider actually used (e.g. CUDAExecutionProvider).
	ActualProvider string `json:"actual_provider,omitempty"`
	// CPUFallback indicates the model requested a non-CPU device but executed on CPU.
	CPUFallback bool `json:"cpu_fallback,omitempty"`
	Error       string `json:"error,omitempty"`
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

// PythonAIInferenceDistributedPayload represents the payload for a distributed AI inference task.
type PythonAIInferenceDistributedPayload struct {
	ModelFile        string   `json:"model_file"`
	InputFiles       []string `json:"input_files"`
	OutputDir        string   `json:"output_dir"`
	Framework        string   `json:"framework"`
	Device           string   `json:"device"`
	InputIndices     []int    `json:"input_indices,omitempty"`
	RequirementsFile string   `json:"requirements_file,omitempty"`
	MinPythonVersion string   `json:"min_python_version,omitempty"`
	MaxPythonVersion string   `json:"max_python_version,omitempty"`
	VirtualEnv       bool     `json:"virtual_env,omitempty"`
	// StrictGPU requires the requested non-CPU device to be actually available.
	// When true, CPU fallback is rejected and the task fails instead.
	StrictGPU bool `json:"strict_gpu,omitempty"`
}

// PythonAIInferenceDistributedResult represents the result of a distributed AI inference task.
type PythonAIInferenceDistributedResult struct {
	OutputFile       string `json:"output_file,omitempty"`
	Predictions      any    `json:"predictions,omitempty"`
	InferenceTimeMs  int64  `json:"inference_time_ms"`
	InputIndices     []int  `json:"input_indices"`
	ModelFile        string `json:"model_file"`
	Framework        string `json:"framework"`
	Device           string `json:"device"`
	// RequestedDevice is the device requested by the workload submission.
	RequestedDevice string `json:"requested_device,omitempty"`
	// ActualDevice is the device the model actually executed on, as reported
	// by the inference runner. Never assume this equals the requested device.
	ActualDevice string `json:"actual_device,omitempty"`
	// ActualProvider is the execution provider actually used (e.g. CUDAExecutionProvider).
	ActualProvider string `json:"actual_provider,omitempty"`
	// CPUFallback indicates the model requested a non-CPU device but executed on CPU.
	CPUFallback bool `json:"cpu_fallback,omitempty"`
	Error       string `json:"error,omitempty"`
}

// resolveInputFile finds the input file from the downloaded artifacts.
// The inputArtifacts map uses logical artifact names (asset IDs) as keys.
func (e *PythonExecutor) resolveInputFile(inputArtifacts map[string]string, filename string) string {
	if inputArtifacts == nil {
		return ""
	}
	// Try exact key match first (logical artifact name / asset ID)
	if path, ok := inputArtifacts[filename]; ok {
		return path
	}
	// Try basename match as fallback
	base := filepath.Base(filename)
	if path, ok := inputArtifacts[base]; ok {
		return path
	}
	// No ambiguous suffix matching - return error instead of guessing
	return ""
}

// findInferenceRunner locates the static inference runner script.
//
// Resolution order:
//  1. Explicit runnerScriptPath override (tests, packaged deployments)
//  2. NEURON_PYTHON_RUNNER environment variable (deprecated: NEXUS_PYTHON_RUNNER)
//  3. python_runner/ next to the executable (production packaging)
//  4. Repository-relative paths from the working directory (development)
func (e *PythonExecutor) findInferenceRunner() string {
	const relPath = "python_runner" + string(os.PathSeparator) + "inference_runner.py"

	// 1. Explicit override
	if e.runnerScriptPath != "" {
		if absPath, err := filepath.Abs(e.runnerScriptPath); err == nil {
			if _, err := os.Stat(absPath); err == nil {
				return absPath
			}
		}
	}

	// 2. Environment variable override
	envPath := os.Getenv("NEURON_PYTHON_RUNNER")
	if envPath == "" {
		// Backward-compatible fallback
		envPath = os.Getenv("NEXUS_PYTHON_RUNNER")
	}
	if envPath != "" {
		if absPath, err := filepath.Abs(envPath); err == nil {
			if _, err := os.Stat(absPath); err == nil {
				return absPath
			}
		}
	}

	// 3. Packaged alongside the executable
	if execPath, err := os.Executable(); err == nil {
		packagedPath := filepath.Join(filepath.Dir(execPath), relPath)
		if _, err := os.Stat(packagedPath); err == nil {
			return packagedPath
		}
	}

	// 4. Repository-relative paths (development)
	possiblePaths := []string{
		filepath.Join("internal", "execution", relPath),
		filepath.Join("..", "internal", "execution", relPath),
		filepath.Join("..", "..", "internal", "execution", relPath),
	}
	for _, p := range possiblePaths {
		absPath, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if _, err := os.Stat(absPath); err == nil {
			return absPath
		}
	}

	return ""
}

