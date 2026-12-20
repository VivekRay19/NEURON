package python

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// PythonAdapter implements the ApplicationAdapter interface for Python execution.
type PythonAdapter struct {
	adapter.BaseAdapter
	mu       sync.RWMutex
	registry *adapter.AdapterRegistry
}

// NewPythonAdapter creates a new Python adapter.
func NewPythonAdapter(registry *adapter.AdapterRegistry) *PythonAdapter {
	return &PythonAdapter{
		registry: registry,
	}
}

// NewAdapter creates an adapter not bound to a registry. Register it with
// AdapterRegistry.Register before submitting workloads.
func NewAdapter() *PythonAdapter {
	return NewPythonAdapter(nil)
}

// Manifest returns the adapter manifest.
func (a *PythonAdapter) Manifest() adapter.AdapterManifest {
	return Manifest()
}

// OptionalCapabilities returns the optional capabilities this adapter supports.
func (a *PythonAdapter) OptionalCapabilities() []adapter.AdapterCapability {
	return []adapter.AdapterCapability{
		adapter.CapabilityDiscovery,
		adapter.CapabilityAggregation,
	}
}

// Discover discovers available Python runtimes and workloads.
func (a *PythonAdapter) Discover(ctx context.Context, scope adapter.ApplicationScope) ([]adapter.DiscoveredWorkload, error) {
	// Look for Python executable
	pythonPath, err := FindPythonExecutable()
	if err != nil {
		// Python not found, return empty discovery
		return []adapter.DiscoveredWorkload{}, nil
	}

	version, err := GetPythonVersion(pythonPath)
	if err != nil {
		version = "unknown"
	}

	impl, _ := GetPythonImplementation(pythonPath)
	arch, _ := GetPythonArch(pythonPath)

	// Get installed packages
	packages, _ := GetInstalledPackages(pythonPath)

	// Detect AI/ML frameworks
	frameworks := DetectFrameworks(pythonPath, packages)

	// Detect hardware capabilities
	hwCaps := DetectHardwareCapabilities(pythonPath, frameworks)

	workloads := []adapter.DiscoveredWorkload{
		{
			WorkloadID:        "python-script",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "python_script",
			Description:       "General Python script execution",
			EstimatedTasks:    1,
			EstimatedDuration: 60,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             1,
				MemoryBytes:          1 * 1024 * 1024 * 1024,
				PreferredCPUCores:    2,
				PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"python_path":     pythonPath,
				"python_version":  version,
				"python_impl":     impl,
				"python_arch":     arch,
				"packages":        packages,
				"frameworks":      frameworks,
				"hw_capabilities": hwCaps,
			},
			Metadata: adapter.Metadata{
				"description":    "General Python script execution",
				"python_path":    pythonPath,
				"python_version": version,
				"python_impl":    impl,
				"python_arch":    arch,
			},
		},
		{
			WorkloadID:        "python-batch",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "python_batch",
			Description:       "Batch Python processing (independent tasks)",
			EstimatedTasks:    0,
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             1,
				MemoryBytes:          1 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"python_path":     pythonPath,
				"python_version":  version,
				"python_impl":     impl,
				"python_arch":     arch,
				"packages":        packages,
				"frameworks":      frameworks,
				"hw_capabilities": hwCaps,
			},
			Metadata: adapter.Metadata{
				"description": "Batch Python processing for independent tasks",
			},
		},
		{
			WorkloadID:        "python-ai-inference",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "python_ai_inference",
			Description:       "AI/ML model inference using Python frameworks",
			EstimatedTasks:    0,
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          4 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
				GPUCount:             1,
			},
			Configuration: map[string]any{
				"python_path":     pythonPath,
				"python_version":  version,
				"python_impl":     impl,
				"python_arch":     arch,
				"packages":        packages,
				"frameworks":      frameworks,
				"hw_capabilities": hwCaps,
			},
			Metadata: adapter.Metadata{
				"description": "AI/ML model inference workloads",
			},
		},
		{
			WorkloadID:        "python-ml-train",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "python_ml_train",
			Description:       "ML model training (independent training jobs)",
			EstimatedTasks:    0,
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             4,
				MemoryBytes:          8 * 1024 * 1024 * 1024,
				PreferredCPUCores:    8,
				PreferredMemoryBytes: 16 * 1024 * 1024 * 1024,
				GPUCount:             1,
			},
			Configuration: map[string]any{
				"python_path":     pythonPath,
				"python_version":  version,
				"python_impl":     impl,
				"python_arch":     arch,
				"packages":        packages,
				"frameworks":      frameworks,
				"hw_capabilities": hwCaps,
			},
			Metadata: adapter.Metadata{
				"description": "ML model training workloads",
			},
		},
		{
			WorkloadID:        "python-data-processing",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "python_data_processing",
			Description:       "Data processing with pandas, numpy, etc.",
			EstimatedTasks:    0,
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          4 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"python_path":     pythonPath,
				"python_version":  version,
				"python_impl":     impl,
				"python_arch":     arch,
				"packages":        packages,
				"frameworks":      frameworks,
				"hw_capabilities": hwCaps,
			},
			Metadata: adapter.Metadata{
				"description": "Data processing workloads",
			},
		},
	}

	return workloads, nil
}

// Plan creates an execution plan for Python workloads.
func (a *PythonAdapter) Plan(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	if err := request.Validate(); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("invalid request: %w", err)
	}

	switch request.WorkloadType {
	case "python_script":
		return a.planScript(ctx, request)
	case "python_batch":
		return a.planBatch(ctx, request)
	case "python_ai_inference":
		return a.planAIInference(ctx, request)
	case "python_ai_inference_distributed":
		return a.planAIInferenceDistributed(ctx, request)
	case "python_ml_train":
		return a.planMLTrain(ctx, request)
	case "python_data_processing":
		return a.planDataProcessing(ctx, request)
	default:
		return adapter.WorkloadPlan{}, fmt.Errorf("unsupported workload type: %s", request.WorkloadType)
	}
}

// planScript creates a plan for a single Python script execution.
func (a *PythonAdapter) planScript(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Extract configuration
	pythonPath, _ := request.Config["python_path"].(string)
	if pythonPath == "" {
		pythonPath, _ = FindPythonExecutable()
		if pythonPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("python executable not found")
		}
	}

	scriptFile, _ := request.Config["script_file"].(string)
	if scriptFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("script_file is required")
	}

	// Validate script file exists
	if _, err := os.Stat(scriptFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("script file not found: %s", scriptFile)
	}

	// Extract execution parameters
	args, _ := request.Config["args"].([]any)
	argStrings := make([]string, len(args))
	for i, arg := range args {
		argStrings[i] = fmt.Sprintf("%v", arg)
	}

	envVars, _ := request.Config["env"].(map[string]any)
	envMap := make(map[string]string)
	for k, v := range envVars {
		envMap[k] = fmt.Sprintf("%v", v)
	}

	requirementsFile, _ := request.Config["requirements_file"].(string)
	minPythonVersion, _ := request.Config["min_python_version"].(string)
	maxPythonVersion, _ := request.Config["max_python_version"].(string)
	virtualEnv, _ := request.Config["virtual_env"].(bool)

	// Create payload for the task
	payload := PythonScriptPayload{
		ScriptFile:       scriptFile,
		Args:             argStrings,
		Env:              envMap,
		RequirementsFile: requirementsFile,
		MinPythonVersion: minPythonVersion,
		MaxPythonVersion: maxPythonVersion,
		VirtualEnv:       virtualEnv,
	}
	payloadBytes, _ := json.Marshal(payload)

	taskID := fmt.Sprintf("%s-script", request.WorkloadID)

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "python_script",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"python_path":        pythonPath,
				"script_file":        scriptFile,
				"args":               argStrings,
				"env":                envMap,
				"requirements_file":  requirementsFile,
				"min_python_version": minPythonVersion,
				"max_python_version": maxPythonVersion,
				"virtual_env":        virtualEnv,
			},
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:   taskID,
				TaskType: "python_script",
				Payload:  payloadBytes,
				ResourceNeeds: adapter.ResourceRequirements{
					CPUCores:             1,
					MemoryBytes:          1 * 1024 * 1024 * 1024,
					PreferredCPUCores:    2,
					PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
				},
				Dependencies: nil,
				RetryPolicy: adapter.RetryPolicy{
					MaxRetries:        3,
					BackoffBase:       time.Second,
					BackoffMax:        30 * time.Second,
					BackoffMultiplier: 2.0,
				},
				Checkpointable: false,
				Timeout:        60 * time.Minute,
			},
		},
		InputDependencies: []adapter.InputDependency{
			{
				Name:      filepath.Base(scriptFile),
				Path:      scriptFile,
				SHA256:    "", // Will be computed by asset cache
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"exit_code", "stdout", "stderr"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "single",
				Format: "json",
			},
		},
		AggregationStrategy: "single",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"python_script"},
			RequiredCapabilities: []string{"python_script"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planBatch creates a plan for batch Python processing.
func (a *PythonAdapter) planBatch(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	pythonPath, _ := request.Config["python_path"].(string)
	if pythonPath == "" {
		pythonPath, _ = FindPythonExecutable()
		if pythonPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("python executable not found")
		}
	}

	scriptFile, _ := request.Config["script_file"].(string)
	if scriptFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("script_file is required")
	}

	if _, err := os.Stat(scriptFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("script file not found: %s", scriptFile)
	}

	// Batch configuration
	inputFilesRaw, ok := request.Config["input_files"]
	if !ok {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_files is required for batch processing")
	}

	var inputFiles []any
	switch v := inputFilesRaw.(type) {
	case []any:
		inputFiles = v
	case []string:
		inputFiles = make([]any, len(v))
		for i, s := range v {
			inputFiles[i] = s
		}
	default:
		return adapter.WorkloadPlan{}, fmt.Errorf("input_files must be a list")
	}

	if len(inputFiles) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_files is required for batch processing")
	}

	argTemplate, _ := request.Config["arg_template"].(string)
	envVars, _ := request.Config["env"].(map[string]any)
	envMap := make(map[string]string)
	for k, v := range envVars {
		envMap[k] = fmt.Sprintf("%v", v)
	}

	requirementsFile, _ := request.Config["requirements_file"].(string)
	minPythonVersion, _ := request.Config["min_python_version"].(string)
	maxPythonVersion, _ := request.Config["max_python_version"].(string)
	virtualEnv, _ := request.Config["virtual_env"].(bool)

	var tasks []adapter.TaskDefinition
	for i, inputFile := range inputFiles {
		inputFileStr := fmt.Sprintf("%v", inputFile)
		taskID := fmt.Sprintf("%s-batch-%d", request.WorkloadID, i)

		// Build args from template
		args := []string{scriptFile}
		if argTemplate != "" {
			args = append(args, strings.ReplaceAll(argTemplate, "{input}", inputFileStr))
		} else {
			args = append(args, inputFileStr)
		}

		payload := PythonScriptPayload{
			ScriptFile:       scriptFile,
			Args:             args,
			Env:              envMap,
			RequirementsFile: requirementsFile,
			MinPythonVersion: minPythonVersion,
			MaxPythonVersion: maxPythonVersion,
			VirtualEnv:       virtualEnv,
		}
		payloadBytes, _ := json.Marshal(payload)

		tasks = append(tasks, adapter.TaskDefinition{
			TaskID:   taskID,
			TaskType: "python_script",
			Payload:  payloadBytes,
			ResourceNeeds: adapter.ResourceRequirements{
				CPUCores:             1,
				MemoryBytes:          1 * 1024 * 1024 * 1024,
				PreferredCPUCores:    2,
				PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			},
			Dependencies: nil,
			RetryPolicy: adapter.RetryPolicy{
				MaxRetries:        3,
				BackoffBase:       time.Second,
				BackoffMax:        30 * time.Second,
				BackoffMultiplier: 2.0,
			},
			Checkpointable: false,
			Timeout:        60 * time.Minute,
		})
	}

	if len(tasks) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("no tasks to execute")
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "python_batch",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"python_path":        pythonPath,
				"script_file":        scriptFile,
				"input_files":        inputFiles,
				"arg_template":       argTemplate,
				"env":                envMap,
				"requirements_file":  requirementsFile,
				"min_python_version": minPythonVersion,
				"max_python_version": maxPythonVersion,
				"virtual_env":        virtualEnv,
			},
		},
		Tasks: tasks,
		InputDependencies: []adapter.InputDependency{
			{
				Name:      filepath.Base(scriptFile),
				Path:      scriptFile,
				SHA256:    "",
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    len(tasks),
			RequiredResultFields: []string{"exit_code", "stdout", "stderr"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "merge",
				Format: "json",
			},
		},
		AggregationStrategy: "merge",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"python_script"},
			RequiredCapabilities: []string{"python_script"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planAIInference creates a plan for AI inference workloads.
func (a *PythonAdapter) planAIInference(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	pythonPath, _ := request.Config["python_path"].(string)
	if pythonPath == "" {
		pythonPath, _ = FindPythonExecutable()
		if pythonPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("python executable not found")
		}
	}

	modelFile, _ := request.Config["model_file"].(string)
	if modelFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("model_file is required")
	}

	inputFile, _ := request.Config["input_file"].(string)
	if inputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_file is required")
	}

	outputFile, _ := request.Config["output_file"].(string)

	framework, _ := request.Config["framework"].(string)
	if framework == "" {
		framework = "auto"
	}

	device, _ := request.Config["device"].(string)
	if device == "" {
		device = "cpu"
	}

	batchSize := toInt(request.Config["batch_size"], 1)
	requirementsFile, _ := request.Config["requirements_file"].(string)
	minPythonVersion, _ := request.Config["min_python_version"].(string)
	maxPythonVersion, _ := request.Config["max_python_version"].(string)
	virtualEnv, _ := request.Config["virtual_env"].(bool)

	// Validate files exist
	if _, err := os.Stat(modelFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("model file not found: %s", modelFile)
	}
	if _, err := os.Stat(inputFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("input file not found: %s", inputFile)
	}

	// Use unique deterministic logical artifact names instead of bare
	// file basenames, which can collide across source directories.
	modelLogicalName := fmt.Sprintf("model_%s", filepath.Base(modelFile))
	inputLogicalName := fmt.Sprintf("input_%08d_%s", 0, filepath.Base(inputFile))
	outputFileName := filepath.Base(outputFile)
	if outputFileName == "" || outputFileName == "." {
		outputFileName = fmt.Sprintf("%s_output.json", request.WorkloadID)
	}

	payload := PythonAIInferencePayload{
		ModelFile:        modelLogicalName,
		InputFile:        inputLogicalName,
		OutputFile:       outputFileName,
		Framework:        framework,
		Device:           device,
		BatchSize:        batchSize,
		RequirementsFile: requirementsFile,
		MinPythonVersion: minPythonVersion,
		MaxPythonVersion: maxPythonVersion,
		VirtualEnv:       virtualEnv,
	}
	payloadBytes, _ := json.Marshal(payload)

	taskID := fmt.Sprintf("%s-inference", request.WorkloadID)

	resourceNeeds := adapter.ResourceRequirements{
		CPUCores:             2,
		MemoryBytes:          4 * 1024 * 1024 * 1024,
		PreferredCPUCores:    4,
		PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
	}
	if device != "cpu" {
		resourceNeeds.GPUCount = 1
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "python_ai_inference",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"python_path":         pythonPath,
				"model_file":          modelFile,
				"model_logical_name":  modelLogicalName,
				"input_file":          inputFile,
				"input_logical_name":  inputLogicalName,
				"output_file":         outputFileName,
				"framework":           framework,
				"device":              device,
				"batch_size":          batchSize,
				"requirements_file":   requirementsFile,
				"min_python_version":  minPythonVersion,
				"max_python_version":  maxPythonVersion,
				"virtual_env":         virtualEnv,
			},
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:        taskID,
				TaskType:      "python_ai_inference",
				Payload:       payloadBytes,
				ResourceNeeds: resourceNeeds,
				Dependencies:  nil,
				RetryPolicy: adapter.RetryPolicy{
					MaxRetries:        2,
					BackoffBase:       time.Second,
					BackoffMax:        30 * time.Second,
					BackoffMultiplier: 2.0,
				},
				Checkpointable: false,
				Timeout:        30 * time.Minute,
			},
		},
		InputDependencies: []adapter.InputDependency{
			{
				Name:      modelLogicalName,
				Path:      modelFile,
				SHA256:    "",
				SizeBytes: 0,
				Required:  true,
			},
			{
				Name:      inputLogicalName,
				Path:      inputFile,
				SHA256:    "",
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"output_file", "predictions", "inference_time_ms"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "single",
				Format: "json",
			},
		},
		AggregationStrategy: "single",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"python_ai_inference"},
			RequiredCapabilities: []string{"python_ai_inference"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planAIInferenceDistributed creates a plan for distributed AI inference workloads.
// This splits input data across multiple tasks for parallel inference.
func (a *PythonAdapter) planAIInferenceDistributed(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	pythonPath, _ := request.Config["python_path"].(string)
	if pythonPath == "" {
		pythonPath, _ = FindPythonExecutable()
		if pythonPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("python executable not found")
		}
	}

	modelFile, _ := request.Config["model_file"].(string)
	if modelFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("model_file is required")
	}

	// Input can be provided as a single file (to be split) or as multiple files
	inputFilesRaw, ok := request.Config["input_files"]
	if !ok {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_files is required for distributed inference")
	}

	var inputFiles []string
	switch v := inputFilesRaw.(type) {
	case []any:
		inputFiles = make([]string, len(v))
		for i, f := range v {
			inputFiles[i] = fmt.Sprintf("%v", f)
		}
	case []string:
		inputFiles = v
	default:
		return adapter.WorkloadPlan{}, fmt.Errorf("input_files must be a list of file paths")
	}

	if len(inputFiles) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("at least one input file is required")
	}

	// Validate all input files exist
	for _, f := range inputFiles {
		if _, err := os.Stat(f); err != nil {
			return adapter.WorkloadPlan{}, fmt.Errorf("input file not found: %s", f)
		}
	}

	outputDir, _ := request.Config["output_dir"].(string)
	if outputDir == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("output_dir is required for distributed inference")
	}

	framework, _ := request.Config["framework"].(string)
	if framework == "" {
		framework = "auto"
	}

	device, _ := request.Config["device"].(string)
	if device == "" {
		device = "cpu"
	}

	// Batch size: number of input files per task
	taskBatchSize := toInt(request.Config["task_batch_size"], 1)
	if taskBatchSize <= 0 {
		taskBatchSize = 1
	}

	requirementsFile, _ := request.Config["requirements_file"].(string)
	minPythonVersion, _ := request.Config["min_python_version"].(string)
	maxPythonVersion, _ := request.Config["max_python_version"].(string)
	virtualEnv, _ := request.Config["virtual_env"].(bool)

	// Validate model file exists
	if _, err := os.Stat(modelFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("model file not found: %s", modelFile)
	}

	// Strict GPU mode: reject CPU fallback when a non-CPU device was requested.
	strictGPU, _ := request.Config["strict_gpu"].(bool)

	// Use unique deterministic logical artifact names instead of bare
	// file basenames, which can collide when different source directories
	// contain files with identical names.
	modelLogicalName := fmt.Sprintf("model_%s", filepath.Base(modelFile))
	inputLogicalNames := make([]string, len(inputFiles))
	for idx, f := range inputFiles {
		inputLogicalNames[idx] = fmt.Sprintf("input_%08d_%s", idx, filepath.Base(f))
	}

	// Create tasks - one task per batch of input files
	var tasks []adapter.TaskDefinition
	taskIndex := 0
	for i := 0; i < len(inputFiles); i += taskBatchSize {
		end := i + taskBatchSize
		if end > len(inputFiles) {
			end = len(inputFiles)
		}

		taskID := fmt.Sprintf("%s-inference-%d", request.WorkloadID, taskIndex)
		taskIndex++

		// Create payload for this batch using logical artifact names
		batchInputFiles := make([]string, len(inputFiles[i:end]))
		batchInputIndices := make([]int, len(inputFiles[i:end]))
		for j, idx := range inputRange(i, end) {
			batchInputFiles[j] = inputLogicalNames[idx]
			// Track original global input index
			batchInputIndices[j] = idx
		}

		payload := PythonAIInferenceDistributedPayload{
			ModelFile:        modelLogicalName,
			InputFiles:       batchInputFiles,
			InputIndices:     batchInputIndices,
			OutputDir:        outputDir,
			Framework:        framework,
			Device:           device,
			RequirementsFile: requirementsFile,
			MinPythonVersion: minPythonVersion,
			MaxPythonVersion: maxPythonVersion,
			VirtualEnv:       virtualEnv,
			StrictGPU:        strictGPU,
		}
		payloadBytes, _ := json.Marshal(payload)

		resourceNeeds := adapter.ResourceRequirements{
			CPUCores:             2,
			MemoryBytes:          4 * 1024 * 1024 * 1024,
			PreferredCPUCores:    4,
			PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
		}
		if device != "cpu" {
			resourceNeeds.GPUCount = 1
		}

		tasks = append(tasks, adapter.TaskDefinition{
			TaskID:        taskID,
			TaskType:      "python_ai_inference_distributed",
			Payload:       payloadBytes,
			ResourceNeeds: resourceNeeds,
			Dependencies:  nil,
			RetryPolicy: adapter.RetryPolicy{
				MaxRetries:        2,
				BackoffBase:       time.Second,
				BackoffMax:        30 * time.Second,
				BackoffMultiplier: 2.0,
			},
			Checkpointable: false,
			Timeout:        30 * time.Minute,
		})
	}

	if len(tasks) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("no tasks to execute")
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "python_ai_inference_distributed",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"python_path":        pythonPath,
				"model_file":         modelFile,
				"model_logical_name": modelLogicalName,
				"input_files":        inputFiles,
				"input_logical_names": inputLogicalNames,
				"output_dir":         outputDir,
				"framework":          framework,
				"device":             device,
				"task_batch_size":    taskBatchSize,
				"requirements_file":  requirementsFile,
				"min_python_version": minPythonVersion,
				"max_python_version": maxPythonVersion,
				"virtual_env":        virtualEnv,
				"strict_gpu":         strictGPU,
			},
		},
		Tasks: tasks,
		InputDependencies: func() []adapter.InputDependency {
			deps := []adapter.InputDependency{
				{
					Name:      modelLogicalName,
					Path:      modelFile,
					SHA256:    "",
					SizeBytes: 0,
					Required:  true,
				},
			}
			for idx, f := range inputFiles {
				deps = append(deps, adapter.InputDependency{
					Name:      inputLogicalNames[idx],
					Path:      f,
					SHA256:    "",
					SizeBytes: 0,
					Required:  true,
				})
			}
			return deps
		}(),
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    len(tasks),
			RequiredResultFields: []string{"output_file", "predictions", "inference_time_ms", "input_indices"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "merge",
				Format: "json",
			},
		},
		AggregationStrategy: "merge",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"python_ai_inference_distributed"},
			RequiredCapabilities: []string{"python_ai_inference_distributed"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// inputRange returns the half-open integer range [start, end).
func inputRange(start, end int) []int {
	r := make([]int, 0, end-start)
	for i := start; i < end; i++ {
		r = append(r, i)
	}
	return r
}

// planMLTrain creates a plan for ML training workloads.
func (a *PythonAdapter) planMLTrain(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	pythonPath, _ := request.Config["python_path"].(string)
	if pythonPath == "" {
		pythonPath, _ = FindPythonExecutable()
		if pythonPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("python executable not found")
		}
	}

	scriptFile, _ := request.Config["script_file"].(string)
	if scriptFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("script_file is required")
	}

	if _, err := os.Stat(scriptFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("script file not found: %s", scriptFile)
	}

	// Training data
	trainDataFile, _ := request.Config["train_data_file"].(string)
	valDataFile, _ := request.Config["val_data_file"].(string)
	modelOutputFile, _ := request.Config["model_output_file"].(string)

	framework, _ := request.Config["framework"].(string)
	if framework == "" {
		framework = "auto"
	}

	device, _ := request.Config["device"].(string)
	if device == "" {
		device = "cpu"
	}

	epochs := toInt(request.Config["epochs"], 10)
	batchSize := toInt(request.Config["batch_size"], 32)
	learningRate := toFloat(request.Config["learning_rate"], 0.001)
	requirementsFile, _ := request.Config["requirements_file"].(string)
	minPythonVersion, _ := request.Config["min_python_version"].(string)
	maxPythonVersion, _ := request.Config["max_python_version"].(string)
	virtualEnv, _ := request.Config["virtual_env"].(bool)

	// Validate data files if provided
	if trainDataFile != "" {
		if _, err := os.Stat(trainDataFile); err != nil {
			return adapter.WorkloadPlan{}, fmt.Errorf("train data file not found: %s", trainDataFile)
		}
	}
	if valDataFile != "" {
		if _, err := os.Stat(valDataFile); err != nil {
			return adapter.WorkloadPlan{}, fmt.Errorf("validation data file not found: %s", valDataFile)
		}
	}

	payload := PythonMLTrainPayload{
		ScriptFile:       scriptFile,
		TrainDataFile:    trainDataFile,
		ValDataFile:      valDataFile,
		ModelOutputFile:  modelOutputFile,
		Framework:        framework,
		Device:           device,
		Epochs:           epochs,
		BatchSize:        batchSize,
		LearningRate:     learningRate,
		RequirementsFile: requirementsFile,
		MinPythonVersion: minPythonVersion,
		MaxPythonVersion: maxPythonVersion,
		VirtualEnv:       virtualEnv,
	}
	payloadBytes, _ := json.Marshal(payload)

	taskID := fmt.Sprintf("%s-train", request.WorkloadID)

	resourceNeeds := adapter.ResourceRequirements{
		CPUCores:             4,
		MemoryBytes:          8 * 1024 * 1024 * 1024,
		PreferredCPUCores:    8,
		PreferredMemoryBytes: 16 * 1024 * 1024 * 1024,
	}
	if device != "cpu" {
		resourceNeeds.GPUCount = 1
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "python_ml_train",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"python_path":        pythonPath,
				"script_file":        scriptFile,
				"train_data_file":    trainDataFile,
				"val_data_file":      valDataFile,
				"model_output_file":  modelOutputFile,
				"framework":          framework,
				"device":             device,
				"epochs":             epochs,
				"batch_size":         batchSize,
				"learning_rate":      learningRate,
				"requirements_file":  requirementsFile,
				"min_python_version": minPythonVersion,
				"max_python_version": maxPythonVersion,
				"virtual_env":        virtualEnv,
			},
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:        taskID,
				TaskType:      "python_ml_train",
				Payload:       payloadBytes,
				ResourceNeeds: resourceNeeds,
				Dependencies:  nil,
				RetryPolicy: adapter.RetryPolicy{
					MaxRetries:        1,
					BackoffBase:       10 * time.Second,
					BackoffMax:        5 * time.Minute,
					BackoffMultiplier: 2.0,
				},
				Checkpointable: true,
				Timeout:        4 * time.Hour,
			},
		},
		InputDependencies: func() []adapter.InputDependency {
			deps := []adapter.InputDependency{
				{
					Name:      filepath.Base(scriptFile),
					Path:      scriptFile,
					SHA256:    "",
					SizeBytes: 0,
					Required:  true,
				},
			}
			if trainDataFile != "" {
				deps = append(deps, adapter.InputDependency{
					Name:      filepath.Base(trainDataFile),
					Path:      trainDataFile,
					SHA256:    "",
					SizeBytes: 0,
					Required:  true,
				})
			}
			if valDataFile != "" {
				deps = append(deps, adapter.InputDependency{
					Name:      filepath.Base(valDataFile),
					Path:      valDataFile,
					SHA256:    "",
					SizeBytes: 0,
					Required:  false,
				})
			}
			return deps
		}(),
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"model_output_file", "metrics", "training_time_ms"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "single",
				Format: "json",
			},
		},
		AggregationStrategy: "single",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"python_ml_train"},
			RequiredCapabilities: []string{"python_ml_train"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: true,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planDataProcessing creates a plan for data processing workloads.
func (a *PythonAdapter) planDataProcessing(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	pythonPath, _ := request.Config["python_path"].(string)
	if pythonPath == "" {
		pythonPath, _ = FindPythonExecutable()
		if pythonPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("python executable not found")
		}
	}

	scriptFile, _ := request.Config["script_file"].(string)
	if scriptFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("script_file is required")
	}

	if _, err := os.Stat(scriptFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("script file not found: %s", scriptFile)
	}

	outputFile, _ := request.Config["output_file"].(string)
	argTemplate, _ := request.Config["arg_template"].(string)
	envVars, _ := request.Config["env"].(map[string]any)
	envMap := make(map[string]string)
	for k, v := range envVars {
		envMap[k] = fmt.Sprintf("%v", v)
	}

	requirementsFile, _ := request.Config["requirements_file"].(string)
	minPythonVersion, _ := request.Config["min_python_version"].(string)
	maxPythonVersion, _ := request.Config["max_python_version"].(string)
	virtualEnv, _ := request.Config["virtual_env"].(bool)

	// Handle input_files as []any or []string
	var inputFiles []any
	if inputFilesRaw, ok := request.Config["input_files"]; ok {
		switch v := inputFilesRaw.(type) {
		case []any:
			inputFiles = v
		case []string:
			inputFiles = make([]any, len(v))
			for i, s := range v {
				inputFiles[i] = s
			}
		}
	}

	var tasks []adapter.TaskDefinition
	if len(inputFiles) > 0 {
		// Partitioned processing
		for i, inputFile := range inputFiles {
			inputFileStr := fmt.Sprintf("%v", inputFile)
			taskID := fmt.Sprintf("%s-process-%d", request.WorkloadID, i)

			args := []string{scriptFile}
			if argTemplate != "" {
				args = append(args, strings.ReplaceAll(argTemplate, "{input}", inputFileStr))
			} else {
				args = append(args, inputFileStr)
			}
			if outputFile != "" {
				args = append(args, fmt.Sprintf("%s.part%d", outputFile, i))
			}

			payload := PythonScriptPayload{
				ScriptFile:       scriptFile,
				Args:             args,
				Env:              envMap,
				RequirementsFile: requirementsFile,
				MinPythonVersion: minPythonVersion,
				MaxPythonVersion: maxPythonVersion,
				VirtualEnv:       virtualEnv,
			}
			payloadBytes, _ := json.Marshal(payload)

			tasks = append(tasks, adapter.TaskDefinition{
				TaskID:   taskID,
				TaskType: "python_script",
				Payload:  payloadBytes,
				ResourceNeeds: adapter.ResourceRequirements{
					CPUCores:             2,
					MemoryBytes:          4 * 1024 * 1024 * 1024,
					PreferredCPUCores:    4,
					PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
				},
				Dependencies: nil,
				RetryPolicy: adapter.RetryPolicy{
					MaxRetries:        3,
					BackoffBase:       time.Second,
					BackoffMax:        30 * time.Second,
					BackoffMultiplier: 2.0,
				},
				Checkpointable: false,
				Timeout:        60 * time.Minute,
			})
		}
	} else {
		// Single processing task
		taskID := fmt.Sprintf("%s-process", request.WorkloadID)
		payload := PythonScriptPayload{
			ScriptFile:       scriptFile,
			Args:             []string{scriptFile},
			Env:              envMap,
			RequirementsFile: requirementsFile,
			MinPythonVersion: minPythonVersion,
			MaxPythonVersion: maxPythonVersion,
			VirtualEnv:       virtualEnv,
		}
		payloadBytes, _ := json.Marshal(payload)

		tasks = append(tasks, adapter.TaskDefinition{
			TaskID:   taskID,
			TaskType: "python_script",
			Payload:  payloadBytes,
			ResourceNeeds: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          4 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
			},
			Dependencies: nil,
			RetryPolicy: adapter.RetryPolicy{
				MaxRetries:        3,
				BackoffBase:       time.Second,
				BackoffMax:        30 * time.Second,
				BackoffMultiplier: 2.0,
			},
			Checkpointable: false,
			Timeout:        60 * time.Minute,
		})
	}

	if len(tasks) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("no tasks to execute")
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "python_data_processing",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"python_path":        pythonPath,
				"script_file":        scriptFile,
				"input_files":        inputFiles,
				"output_file":        outputFile,
				"arg_template":       argTemplate,
				"env":                envMap,
				"requirements_file":  requirementsFile,
				"min_python_version": minPythonVersion,
				"max_python_version": maxPythonVersion,
				"virtual_env":        virtualEnv,
			},
		},
		Tasks: tasks,
		InputDependencies: func() []adapter.InputDependency {
			deps := []adapter.InputDependency{
				{
					Name:      filepath.Base(scriptFile),
					Path:      scriptFile,
					SHA256:    "",
					SizeBytes: 0,
					Required:  true,
				},
			}
			for _, inputFile := range inputFiles {
				inputFileStr := fmt.Sprintf("%v", inputFile)
				deps = append(deps, adapter.InputDependency{
					Name:      filepath.Base(inputFileStr),
					Path:      inputFileStr,
					SHA256:    "",
					SizeBytes: 0,
					Required:  true,
				})
			}
			return deps
		}(),
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    len(tasks),
			RequiredResultFields: []string{"exit_code", "stdout", "stderr"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "merge",
				Format: "json",
			},
		},
		AggregationStrategy: "merge",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"python_script"},
			RequiredCapabilities: []string{"python_script"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// Validate validates a workload plan.
func (a *PythonAdapter) Validate(ctx context.Context, plan adapter.WorkloadPlan) error {
	if plan.WorkloadID == "" {
		return fmt.Errorf("workload_id is required")
	}
	if plan.AdapterID != a.Manifest().ID {
		return fmt.Errorf("adapter ID mismatch: expected %s, got %s", a.Manifest().ID, plan.AdapterID)
	}
	if len(plan.Tasks) == 0 {
		return fmt.Errorf("at least one task is required")
	}
	validTypes := map[string]bool{
		"python_script":                true,
		"python_ai_inference":          true,
		"python_ai_inference_distributed": true,
		"python_ml_train":              true,
		"python_data_processing":       true,
	}
	for i, task := range plan.Tasks {
		if task.TaskID == "" {
			return fmt.Errorf("task %d: task_id is required", i)
		}
		if !validTypes[task.TaskType] {
			return fmt.Errorf("task %d: unsupported task type %s", i, task.TaskType)
		}
	}
	return nil
}

// AggregateResults aggregates task results into a final application result.
func (a *PythonAdapter) AggregateResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	switch plan.WorkloadType {
	case "python_script":
		return a.aggregateScript(ctx, plan, results)
	case "python_batch":
		return a.aggregateBatch(ctx, plan, results)
	case "python_ai_inference":
		return a.aggregateAIInference(ctx, plan, results)
	case "python_ai_inference_distributed":
		return a.aggregateAIInferenceDistributed(ctx, plan, results)
	case "python_ml_train":
		return a.aggregateMLTrain(ctx, plan, results)
	case "python_data_processing":
		return a.aggregateDataProcessing(ctx, plan, results)
	default:
		return adapter.ApplicationResult{}, fmt.Errorf("unsupported workload type for aggregation: %s", plan.WorkloadType)
	}
}

// aggregateScript aggregates single script execution results.
func (a *PythonAdapter) aggregateScript(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if len(results) == 0 {
		return adapter.ApplicationResult{}, fmt.Errorf("no results to aggregate")
	}

	result := results[0]
	status := adapter.ApplicationResultStatusCompleted
	if result.Status != adapter.TaskResultStatusCompleted {
		status = adapter.ApplicationResultStatusFailed
	}

	var scriptResult PythonScriptResult
	if result.Status == adapter.TaskResultStatusCompleted {
		json.Unmarshal(result.Result, &scriptResult)
	}

	aggOutput := PythonScriptAggregatedOutput{
		ExitCode:      scriptResult.ExitCode,
		Stdout:        scriptResult.Stdout,
		Stderr:        scriptResult.Stderr,
		ExecutionTime: result.ExecutionTimeMs,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "single",
			Format: "json",
		},
		CompletedAt: time.Now(),
		Statistics: adapter.WorkloadStatistics{
			TotalTasks:       len(plan.Tasks),
			CompletedTasks:   1,
			FailedTasks:      0,
			TotalDuration:    0,
			TotalComputeTime: time.Duration(result.ExecutionTimeMs) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// aggregateBatch aggregates batch processing results.
func (a *PythonAdapter) aggregateBatch(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	var (
		completedResults []map[string]any
		completed        int
		failed           int
		totalTime        int64
	)

	for _, result := range results {
		if result.Status != adapter.TaskResultStatusCompleted {
			failed++
			continue
		}

		var scriptResult PythonScriptResult
		if err := json.Unmarshal(result.Result, &scriptResult); err != nil {
			continue
		}

		completedResults = append(completedResults, map[string]any{
			"task_id":        result.TaskID,
			"exit_code":      scriptResult.ExitCode,
			"stdout":         scriptResult.Stdout,
			"stderr":         scriptResult.Stderr,
			"execution_time": result.ExecutionTimeMs,
		})
		totalTime += result.ExecutionTimeMs
		completed++
	}

	status := adapter.ApplicationResultStatusCompleted
	if completed == 0 && failed > 0 {
		status = adapter.ApplicationResultStatusFailed
	} else if failed > 0 {
		status = adapter.ApplicationResultStatusPartial
	}

	aggOutput := PythonBatchAggregatedOutput{
		TotalTasks:     len(plan.Tasks),
		CompletedTasks: completed,
		FailedTasks:    failed,
		TotalTimeMs:    totalTime,
		Results:        completedResults,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "merge",
			Format: "json",
		},
		CompletedAt: time.Now(),
		Statistics: adapter.WorkloadStatistics{
			TotalTasks:       len(plan.Tasks),
			CompletedTasks:   completed,
			FailedTasks:      failed,
			TotalDuration:    0,
			TotalComputeTime: time.Duration(totalTime) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// aggregateAIInference aggregates AI inference results.
func (a *PythonAdapter) aggregateAIInference(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if len(results) == 0 {
		return adapter.ApplicationResult{}, fmt.Errorf("no results to aggregate")
	}

	result := results[0]
	status := adapter.ApplicationResultStatusCompleted
	if result.Status != adapter.TaskResultStatusCompleted {
		status = adapter.ApplicationResultStatusFailed
	}

	var inferenceResult PythonAIInferenceResult
	if result.Status == adapter.TaskResultStatusCompleted {
		json.Unmarshal(result.Result, &inferenceResult)
	}

	aggOutput := PythonAIInferenceAggregatedOutput{
		OutputFile:      inferenceResult.OutputFile,
		Predictions:     inferenceResult.Predictions,
		InferenceTimeMs: inferenceResult.InferenceTimeMs,
		ModelFile:       inferenceResult.ModelFile,
		Framework:       inferenceResult.Framework,
		Device:          inferenceResult.Device,
		ExecutionTimeMs: result.ExecutionTimeMs,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "single",
			Format: "json",
		},
		CompletedAt: time.Now(),
		Statistics: adapter.WorkloadStatistics{
			TotalTasks:       len(plan.Tasks),
			CompletedTasks:   1,
			FailedTasks:      0,
			TotalDuration:    0,
			TotalComputeTime: time.Duration(result.ExecutionTimeMs) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// aggregateAIInferenceDistributed aggregates distributed AI inference results.
func (a *PythonAdapter) aggregateAIInferenceDistributed(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	var (
		completedResults []map[string]any
		completedTasks   int
		failedTasks      int
		malformedTasks   int
		totalTime        int64
		modelFile        string
		framework        string
		device           string
		// Track all seen input indices for duplicate/missing detection
		seenIndices    = make(map[int]bool)
		duplicateCount int
		invalidIndices []int
	)

	// Get expected total inputs from plan config
	expectedInputs := 0
	switch v := plan.JobConfig.Config["input_files"].(type) {
	case []any:
		expectedInputs = len(v)
	case []string:
		expectedInputs = len(v)
	}

	// Parse and validate all task results first
	type parsedResult struct {
		taskID   string
		result   PythonAIInferenceDistributedResult
	}
	var parsed []parsedResult

	for _, result := range results {
		if result.Status != adapter.TaskResultStatusCompleted {
			failedTasks++
			continue
		}

		var inferenceResult PythonAIInferenceDistributedResult
		if err := json.Unmarshal(result.Result, &inferenceResult); err != nil {
			malformedTasks++
			continue
		}

		// Reject results with missing input indices metadata
		if len(inferenceResult.InputIndices) == 0 {
			malformedTasks++
			continue
		}

		// Validate indices are within the expected range
		indexValid := true
		for _, idx := range inferenceResult.InputIndices {
			if idx < 0 || (expectedInputs > 0 && idx >= expectedInputs) {
				indexValid = false
				invalidIndices = append(invalidIndices, idx)
			}
		}
		if !indexValid {
			malformedTasks++
			continue
		}

		parsed = append(parsed, parsedResult{taskID: result.TaskID, result: inferenceResult})
	}

	// Sort parsed results by their lowest input index for deterministic ordering
	sort.Slice(parsed, func(i, j int) bool {
		if len(parsed[i].result.InputIndices) == 0 {
			return false
		}
		if len(parsed[j].result.InputIndices) == 0 {
			return true
		}
		return parsed[i].result.InputIndices[0] < parsed[j].result.InputIndices[0]
	})

	// Build ordered results and count inputs
	var completedInputs int
	for _, p := range parsed {
		// Check for duplicate input indices
		for _, idx := range p.result.InputIndices {
			if seenIndices[idx] {
				duplicateCount++
			} else {
				seenIndices[idx] = true
				completedInputs++
			}
		}

		completedResults = append(completedResults, map[string]any{
			"task_id":           p.taskID,
			"output_file":       p.result.OutputFile,
			"predictions":       p.result.Predictions,
			"inference_time_ms": p.result.InferenceTimeMs,
			"input_indices":     p.result.InputIndices,
		})
		totalTime += p.result.InferenceTimeMs
		modelFile = p.result.ModelFile
		framework = p.result.Framework
		device = p.result.ActualDevice
		if device == "" {
			device = p.result.Device
		}
		completedTasks++
	}

	// Check for missing input indices
	missingCount := 0
	if expectedInputs > 0 {
		for i := 0; i < expectedInputs; i++ {
			if !seenIndices[i] {
				missingCount++
			}
		}
	}

	status := adapter.ApplicationResultStatusCompleted
	if expectedInputs > 0 && completedInputs < expectedInputs {
		// Some inputs missing or duplicate
		status = adapter.ApplicationResultStatusPartial
	} else if failedTasks == len(results) {
		status = adapter.ApplicationResultStatusFailed
	}

	aggOutput := PythonAIInferenceDistributedAggregatedOutput{
		TotalInputs:       expectedInputs,
		CompletedInputs:   completedInputs,
		FailedInputs:      missingCount + duplicateCount,
		TotalTimeMs:       totalTime,
		Results:           completedResults,
		ModelFile:         modelFile,
		Framework:         framework,
		Device:            device,
		ExecutionTimeMs:   totalTime,
		DuplicateInputs:   duplicateCount,
		MissingInputs:     missingCount,
		ExpectedInputs:    expectedInputs,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "merge",
			Format: "json",
		},
		CompletedAt: time.Now(),
		Statistics: adapter.WorkloadStatistics{
			TotalTasks:       len(plan.Tasks),
			CompletedTasks:   completedTasks,
			FailedTasks:      failedTasks + malformedTasks,
			TotalDuration:    0,
			TotalComputeTime: time.Duration(totalTime) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// aggregateMLTrain aggregates ML training results.
func (a *PythonAdapter) aggregateMLTrain(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if len(results) == 0 {
		return adapter.ApplicationResult{}, fmt.Errorf("no results to aggregate")
	}

	result := results[0]
	status := adapter.ApplicationResultStatusCompleted
	if result.Status != adapter.TaskResultStatusCompleted {
		status = adapter.ApplicationResultStatusFailed
	}

	var trainResult PythonMLTrainResult
	if result.Status == adapter.TaskResultStatusCompleted {
		json.Unmarshal(result.Result, &trainResult)
	}

	aggOutput := PythonMLTrainAggregatedOutput{
		ModelOutputFile: trainResult.ModelOutputFile,
		Metrics:         trainResult.Metrics,
		TrainingTimeMs:  trainResult.TrainingTimeMs,
		EpochsCompleted: trainResult.EpochsCompleted,
		Framework:       trainResult.Framework,
		Device:          trainResult.Device,
		ExecutionTimeMs: result.ExecutionTimeMs,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "single",
			Format: "json",
		},
		CompletedAt: time.Now(),
		Statistics: adapter.WorkloadStatistics{
			TotalTasks:       len(plan.Tasks),
			CompletedTasks:   1,
			FailedTasks:      0,
			TotalDuration:    0,
			TotalComputeTime: time.Duration(result.ExecutionTimeMs) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// aggregateDataProcessing aggregates data processing results.
func (a *PythonAdapter) aggregateDataProcessing(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	return a.aggregateBatch(ctx, plan, results)
}

// OnWorkloadStateChange handles workload state changes.
func (a *PythonAdapter) OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState adapter.WorkloadState) error {
	return nil
}

// --- Payload and Result Types ---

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

// PythonScriptAggregatedOutput represents aggregated script output.
type PythonScriptAggregatedOutput struct {
	ExitCode      int    `json:"exit_code"`
	Stdout        string `json:"stdout,omitempty"`
	Stderr        string `json:"stderr,omitempty"`
	ExecutionTime int64  `json:"execution_time_ms"`
}

// PythonBatchAggregatedOutput represents aggregated batch output.
type PythonBatchAggregatedOutput struct {
	TotalTasks     int              `json:"total_tasks"`
	CompletedTasks int              `json:"completed_tasks"`
	FailedTasks    int              `json:"failed_tasks"`
	TotalTimeMs    int64            `json:"total_time_ms"`
	Results        []map[string]any `json:"results"`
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

// PythonAIInferenceAggregatedOutput represents aggregated AI inference output.
type PythonAIInferenceAggregatedOutput struct {
	OutputFile      string `json:"output_file,omitempty"`
	Predictions     any    `json:"predictions,omitempty"`
	InferenceTimeMs int64  `json:"inference_time_ms"`
	ModelFile       string `json:"model_file"`
	Framework       string `json:"framework"`
	Device          string `json:"device"`
	ExecutionTimeMs int64  `json:"execution_time_ms"`
}

// PythonAIInferenceDistributedPayload represents the payload for a distributed AI inference task.
type PythonAIInferenceDistributedPayload struct {
	ModelFile        string   `json:"model_file"`
	InputFiles       []string `json:"input_files"`
	InputIndices     []int    `json:"input_indices,omitempty"`
	OutputDir        string   `json:"output_dir"`
	Framework        string   `json:"framework"`
	Device           string   `json:"device"`
	RequirementsFile string   `json:"requirements_file,omitempty"`
	MinPythonVersion string   `json:"min_python_version,omitempty"`
	MaxPythonVersion string   `json:"max_python_version,omitempty"`
	VirtualEnv       bool     `json:"virtual_env,omitempty"`
	// StrictGPU requires the requested non-CPU device to be actually available.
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
	// by the inference runner.
	ActualDevice string `json:"actual_device,omitempty"`
	// ActualProvider is the execution provider actually used.
	ActualProvider string `json:"actual_provider,omitempty"`
	// CPUFallback indicates a non-CPU device was requested but CPU was used.
	CPUFallback bool `json:"cpu_fallback,omitempty"`
	Error       string `json:"error,omitempty"`
}

// PythonAIInferenceDistributedAggregatedOutput represents aggregated distributed AI inference output.
type PythonAIInferenceDistributedAggregatedOutput struct {
	TotalInputs      int                    `json:"total_inputs"`
	CompletedInputs  int                    `json:"completed_inputs"`
	FailedInputs     int                    `json:"failed_inputs"`
	TotalTimeMs      int64                  `json:"total_time_ms"`
	Results          []map[string]any       `json:"results"`
	ModelFile        string                 `json:"model_file"`
	Framework        string                 `json:"framework"`
	Device           string                 `json:"device"`
	ExecutionTimeMs  int64                  `json:"execution_time_ms"`
	DuplicateInputs  int                    `json:"duplicate_inputs,omitempty"`
	MissingInputs    int                    `json:"missing_inputs,omitempty"`
	ExpectedInputs   int                    `json:"expected_inputs,omitempty"`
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

// PythonMLTrainAggregatedOutput represents aggregated ML training output.
type PythonMLTrainAggregatedOutput struct {
	ModelOutputFile string             `json:"model_output_file,omitempty"`
	Metrics         map[string]float64 `json:"metrics,omitempty"`
	TrainingTimeMs  int64              `json:"training_time_ms"`
	EpochsCompleted int                `json:"epochs_completed"`
	Framework       string             `json:"framework"`
	Device          string             `json:"device"`
	ExecutionTimeMs int64              `json:"execution_time_ms"`
}

// --- Utility Functions ---

// FindPythonExecutable attempts to find the Python executable on the system.
func FindPythonExecutable() (string, error) {
	var paths []string

	switch runtime.GOOS {
	case "windows":
		paths = []string{
			`C:\Python312\python.exe`,
			`C:\Python311\python.exe`,
			`C:\Python310\python.exe`,
			`C:\Python39\python.exe`,
			`C:\Program Files\Python312\python.exe`,
			`C:\Program Files\Python311\python.exe`,
			`C:\Program Files\Python310\python.exe`,
			`C:\Program Files\Python39\python.exe`,
			`C:\Users\%USERNAME%\AppData\Local\Programs\Python\Python312\python.exe`,
			`C:\Users\%USERNAME%\AppData\Local\Programs\Python\Python311\python.exe`,
			`C:\Users\%USERNAME%\AppData\Local\Programs\Python\Python310\python.exe`,
			`C:\Users\%USERNAME%\AppData\Local\Programs\Python\Python39\python.exe`,
		}
	case "darwin":
		paths = []string{
			"/usr/local/bin/python3",
			"/usr/local/bin/python3.12",
			"/usr/local/bin/python3.11",
			"/usr/local/bin/python3.10",
			"/usr/local/bin/python3.9",
			"/opt/homebrew/bin/python3",
			"/opt/homebrew/bin/python3.12",
			"/opt/homebrew/bin/python3.11",
			"/opt/homebrew/bin/python3.10",
			"/usr/bin/python3",
		}
	default: // linux and others
		paths = []string{
			"/usr/bin/python3",
			"/usr/bin/python3.12",
			"/usr/bin/python3.11",
			"/usr/bin/python3.10",
			"/usr/bin/python3.9",
			"/usr/local/bin/python3",
			"/usr/local/bin/python3.12",
			"/usr/local/bin/python3.11",
			"/usr/local/bin/python3.10",
		}
	}

	// Expand environment variables in paths
	for i, path := range paths {
		paths[i] = os.ExpandEnv(path)
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	// Check PATH for common names
	names := []string{"python3", "python", "python3.12", "python3.11", "python3.10", "python3.9"}
	for _, name := range names {
		if path, err := findInPath(name); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("Python executable not found")
}

func findInPath(name string) (string, error) {
	pathEnv := os.Getenv("PATH")
	for _, dir := range filepath.SplitList(pathEnv) {
		fullPath := filepath.Join(dir, name)
		if _, err := os.Stat(fullPath); err == nil {
			return fullPath, nil
		}
		// On Windows, also check with .exe extension
		if runtime.GOOS == "windows" {
			if !strings.HasSuffix(fullPath, ".exe") {
				fullPathExe := fullPath + ".exe"
				if _, err := os.Stat(fullPathExe); err == nil {
					return fullPathExe, nil
				}
			}
		}
	}
	return "", fmt.Errorf("%s not found in PATH", name)
}

// GetPythonVersion returns the Python version string.
func GetPythonVersion(pythonPath string) (string, error) {
	cmd := exec.Command(pythonPath, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Python --version outputs to stderr and exits with 0
	}

	outputStr := string(output)
	// Parse version from output like "Python 3.12.0"
	re := regexp.MustCompile(`Python\s+(\d+\.\d+\.\d+)`)
	matches := re.FindStringSubmatch(outputStr)
	if len(matches) >= 2 {
		return matches[1], nil
	}

	// Fallback: try alternative pattern
	re2 := regexp.MustCompile(`Python\s+(\d+\.\d+)`)
	matches2 := re2.FindStringSubmatch(outputStr)
	if len(matches2) >= 2 {
		return matches2[1], nil
	}

	return "unknown", nil
}

// GetPythonImplementation returns the Python implementation name.
func GetPythonImplementation(pythonPath string) (string, error) {
	cmd := exec.Command(pythonPath, "-c", "import platform; print(platform.python_implementation())")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "unknown", err
	}
	return strings.TrimSpace(string(output)), nil
}

// GetPythonArch returns the Python architecture.
func GetPythonArch(pythonPath string) (string, error) {
	cmd := exec.Command(pythonPath, "-c", "import platform; print(platform.machine())")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return runtime.GOARCH, err
	}
	return strings.TrimSpace(string(output)), nil
}

// GetInstalledPackages returns installed Python packages.
func GetInstalledPackages(pythonPath string) (map[string]string, error) {
	cmd := exec.Command(pythonPath, "-m", "pip", "list", "--format=json")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get installed packages: %w", err)
	}

	var packages []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(output), &packages); err != nil {
		return nil, fmt.Errorf("failed to parse pip list output: %w", err)
	}

	result := make(map[string]string)
	for _, pkg := range packages {
		result[strings.ToLower(pkg.Name)] = pkg.Version
	}
	return result, nil
}

// DetectFrameworks detects AI/ML frameworks from installed packages.
func DetectFrameworks(pythonPath string, packages map[string]string) map[string]string {
	frameworks := make(map[string]string)

	// Check for PyTorch
	if version, ok := packages["torch"]; ok {
		frameworks["torch"] = version
	} else if version, ok := packages["pytorch"]; ok {
		frameworks["torch"] = version
	}

	// Check for TensorFlow
	if version, ok := packages["tensorflow"]; ok {
		frameworks["tensorflow"] = version
	} else if version, ok := packages["tensorflow-cpu"]; ok {
		frameworks["tensorflow"] = version
	} else if version, ok := packages["tensorflow-gpu"]; ok {
		frameworks["tensorflow"] = version
	}

	// Check for JAX
	if version, ok := packages["jax"]; ok {
		frameworks["jax"] = version
	}

	// Check for ONNX Runtime
	if version, ok := packages["onnxruntime"]; ok {
		frameworks["onnxruntime"] = version
	} else if version, ok := packages["onnxruntime-gpu"]; ok {
		frameworks["onnxruntime"] = version
	}

	// Check for Hugging Face transformers
	if version, ok := packages["transformers"]; ok {
		frameworks["transformers"] = version
	}

	// Core scientific stack
	if version, ok := packages["numpy"]; ok {
		frameworks["numpy"] = version
	}
	if version, ok := packages["scipy"]; ok {
		frameworks["scipy"] = version
	}
	if version, ok := packages["pandas"]; ok {
		frameworks["pandas"] = version
	}
	if version, ok := packages["scikit-learn"]; ok {
		frameworks["scikit-learn"] = version
	}

	return frameworks
}

// DetectHardwareCapabilities detects hardware capabilities via Python frameworks.
func DetectHardwareCapabilities(pythonPath string, frameworks map[string]string) map[string]any {
	caps := map[string]any{
		"cpu": true,
		"gpu": false,
	}

	// Check for CUDA availability via PyTorch
	if _, ok := frameworks["torch"]; ok {
		cmd := exec.Command(pythonPath, "-c", "import torch; print(torch.cuda.is_available()); print(torch.version.cuda); print(torch.cuda.device_count()); print([torch.cuda.get_device_name(i) for i in range(torch.cuda.device_count())] if torch.cuda.is_available() else [])")
		output, err := cmd.CombinedOutput()
		if err == nil {
			outputStr := strings.TrimSpace(string(output))
			lines := strings.Split(outputStr, "\n")
			if len(lines) >= 1 {
				caps["cuda_available"] = strings.TrimSpace(lines[0]) == "True"
			}
			if len(lines) >= 2 {
				caps["cuda_version"] = strings.TrimSpace(lines[1])
			}
			if len(lines) >= 3 {
				if count, err := strconv.Atoi(strings.TrimSpace(lines[2])); err == nil {
					caps["gpu_count"] = count
				}
			}
			if len(lines) >= 4 {
				// Parse GPU names list
				gpuNamesStr := strings.TrimSpace(lines[3])
				gpuNamesStr = strings.Trim(gpuNamesStr, "[]")
				if gpuNamesStr != "" {
					names := strings.Split(gpuNamesStr, ",")
					var gpuNames []string
					for _, n := range names {
						n = strings.TrimSpace(n)
						n = strings.Trim(n, "'\"")
						if n != "" {
							gpuNames = append(gpuNames, n)
						}
					}
					caps["gpu_names"] = gpuNames
				}
			}
			caps["gpu"] = caps["cuda_available"] == true
		}
	}

	// Check for TensorFlow GPU
	if _, ok := frameworks["tensorflow"]; ok {
		cmd := exec.Command(pythonPath, "-c", "import tensorflow as tf; gpus = tf.config.list_physical_devices('GPU'); print(len(gpus)); print([gpu.name for gpu in gpus])")
		output, err := cmd.CombinedOutput()
		if err == nil {
			outputStr := strings.TrimSpace(string(output))
			lines := strings.Split(outputStr, "\n")
			if len(lines) >= 1 {
				if count, err := strconv.Atoi(strings.TrimSpace(lines[0])); err == nil {
					caps["tf_gpu_count"] = count
					caps["tf_gpu_available"] = count > 0
				}
			}
			if len(lines) >= 2 {
				caps["tf_gpu_names"] = strings.TrimSpace(lines[1])
			}
		}
	}

	// Check for ONNX Runtime GPU
	if _, ok := frameworks["onnxruntime"]; ok {
		cmd := exec.Command(pythonPath, "-c", "import onnxruntime as ort; providers = ort.get_available_providers(); print('CUDAExecutionProvider' in providers); print('TensorrtExecutionProvider' in providers); print(providers)")
		output, err := cmd.CombinedOutput()
		if err == nil {
			outputStr := strings.TrimSpace(string(output))
			lines := strings.Split(outputStr, "\n")
			if len(lines) >= 1 {
				caps["onnx_cuda_available"] = strings.TrimSpace(lines[0]) == "True"
			}
			if len(lines) >= 2 {
				caps["onnx_tensorrt_available"] = strings.TrimSpace(lines[1]) == "True"
			}
			if len(lines) >= 3 {
				caps["onnx_providers"] = strings.TrimSpace(lines[2])
			}
		}
	}

	return caps
}

func toInt(value any, fallback int) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int32:
		return int(typed)
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case float32:
		return int(typed)
	case json.Number:
		if parsed, err := typed.Int64(); err == nil {
			return int(parsed)
		}
	}
	return fallback
}

func toFloat(value any, fallback float64) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int:
		return float64(typed)
	case int32:
		return float64(typed)
	case int64:
		return float64(typed)
	case json.Number:
		if parsed, err := typed.Float64(); err == nil {
			return parsed
		}
	}
	return fallback
}

