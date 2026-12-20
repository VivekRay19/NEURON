package batchtext

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/compute"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// BatchTextAnalysisAdapter implements the ApplicationAdapter interface for batch text analysis.
type BatchTextAnalysisAdapter struct {
	adapter.BaseAdapter
	mu       sync.RWMutex
	registry *adapter.AdapterRegistry
}

// NewBatchTextAnalysisAdapter creates a new batch text analysis adapter.
func NewBatchTextAnalysisAdapter(registry *adapter.AdapterRegistry) *BatchTextAnalysisAdapter {
	return &BatchTextAnalysisAdapter{
		registry: registry,
	}
}

// NewAdapter creates an adapter not bound to a registry. Register it with
// AdapterRegistry.Register before submitting workloads.
func NewAdapter() *BatchTextAnalysisAdapter {
	return NewBatchTextAnalysisAdapter(nil)
}

// Manifest returns the adapter manifest.
func (a *BatchTextAnalysisAdapter) Manifest() adapter.AdapterManifest {
	return Manifest()
}

// OptionalCapabilities returns the optional capabilities this adapter supports.
func (a *BatchTextAnalysisAdapter) OptionalCapabilities() []adapter.AdapterCapability {
	return []adapter.AdapterCapability{
		adapter.CapabilityDiscovery,
		adapter.CapabilityAggregation,
	}
}

// Discover discovers text files in the specified directory.
func (a *BatchTextAnalysisAdapter) Discover(ctx context.Context, scope adapter.ApplicationScope) ([]adapter.DiscoveredWorkload, error) {
	// This would typically scan for applications with text files
	// For the example, we return a single discoverable workload
	return []adapter.DiscoveredWorkload{
		{
			WorkloadID:        "batch-text-analysis-discovered",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "batch-text-analysis",
			Description:       "Batch analysis of text files in a directory",
			EstimatedTasks:    0, // Unknown until planned
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             0.5,
				MemoryBytes:          64 * 1024 * 1024, // 64MB
				PreferredCPUCores:    1.0,
				PreferredMemoryBytes: 256 * 1024 * 1024, // 256MB
			},
			Configuration: map[string]any{
				"input_directory":        "",
				"file_pattern":           "*.txt",
				"include_subdirectories": true,
				"analysis_types":         []string{"word_count", "char_freq", "line_count"},
				"min_word_length":        1,
				"case_sensitive":         false,
			},
			Metadata: adapter.Metadata{
				"description": "Analyzes text files for word counts, character frequencies, and line counts",
			},
		},
	}, nil
}

// Plan creates an execution plan for batch text analysis.
func (a *BatchTextAnalysisAdapter) Plan(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Validate request
	if err := request.Validate(); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("invalid request: %w", err)
	}

	// Extract configuration
	inputDir, _ := request.Config["input_directory"].(string)
	filePattern, _ := request.Config["file_pattern"].(string)
	if filePattern == "" {
		filePattern = "*.txt"
	}
	includeSubdirs, _ := request.Config["include_subdirectories"].(bool)
	analysisTypes := toStringSlice(request.Config["analysis_types"])
	minWordLength := toInt(request.Config["min_word_length"], 1)
	caseSensitive, _ := request.Config["case_sensitive"].(bool)

	if inputDir == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_directory is required")
	}

	// Scan for files
	files, err := a.scanFiles(inputDir, filePattern, includeSubdirs)
	if err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("failed to scan files: %w", err)
	}

	if len(files) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("no files found matching pattern %s in %s", filePattern, inputDir)
	}

	// Create task definitions - one task per file
	tasks := make([]adapter.TaskDefinition, len(files))
	for i, file := range files {
		relPath, _ := filepath.Rel(inputDir, file)
		taskID := fmt.Sprintf("%s-task-%d", request.WorkloadID, i)

		// Create payload for the task
		payload := BatchTextAnalysisPayload{
			FilePath:      file,
			RelPath:       relPath,
			AnalysisTypes: analysisTypes,
			MinWordLength: minWordLength,
			CaseSensitive: caseSensitive,
		}
		payloadBytes, _ := json.Marshal(payload)

		tasks[i] = adapter.TaskDefinition{
			TaskID:   taskID,
			TaskType: "batch-text-analysis-task",
			Payload:  payloadBytes,
			ResourceNeeds: adapter.ResourceRequirements{
				CPUCores:             0.25,
				MemoryBytes:          32 * 1024 * 1024, // 32MB per task
				PreferredCPUCores:    0.5,
				PreferredMemoryBytes: 128 * 1024 * 1024, // 128MB
			},
			Dependencies: nil,
			RetryPolicy: adapter.RetryPolicy{
				MaxRetries:        3,
				BackoffBase:       time.Second,
				BackoffMax:        30 * time.Second,
				BackoffMultiplier: 2.0,
			},
			Checkpointable: false,
			MaxRetries:     3,
			Timeout:        5 * time.Minute,
		}
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "batch-text-analysis",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1, // One task per file
			Config: map[string]any{
				"input_directory":        inputDir,
				"file_pattern":           filePattern,
				"include_subdirectories": includeSubdirs,
				"analysis_types":         analysisTypes,
				"min_word_length":        minWordLength,
				"case_sensitive":         caseSensitive,
			},
		},
		Tasks:             tasks,
		InputDependencies: nil, // Files read directly by workers
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    len(tasks),
			RequiredResultFields: []string{"word_count", "char_freq", "line_count"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "merge",
				Format: "json",
			},
		},
		AggregationStrategy: "merge",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes: []string{"batch-text-analysis-task"},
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
func (a *BatchTextAnalysisAdapter) Validate(ctx context.Context, plan adapter.WorkloadPlan) error {
	if plan.WorkloadID == "" {
		return fmt.Errorf("workload_id is required")
	}
	if plan.AdapterID != a.Manifest().ID {
		return fmt.Errorf("adapter ID mismatch: expected %s, got %s", a.Manifest().ID, plan.AdapterID)
	}
	if len(plan.Tasks) == 0 {
		return fmt.Errorf("at least one task is required")
	}
	for i, task := range plan.Tasks {
		if task.TaskID == "" {
			return fmt.Errorf("task %d: task_id is required", i)
		}
		if task.TaskType != "batch-text-analysis-task" {
			return fmt.Errorf("task %d: unsupported task type %s", i, task.TaskType)
		}
	}
	return nil
}

// AggregateResults aggregates task results into a final application result.
func (a *BatchTextAnalysisAdapter) AggregateResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	var (
		totalWords int64
		totalChars int64
		totalLines int64
		totalFiles int
		charFreq   = make(map[rune]int64)
		wordFreq   = make(map[string]int64)
		mu         sync.Mutex
	)

	for _, result := range results {
		if result.Status != adapter.TaskResultStatusCompleted {
			continue
		}

		var taskResult BatchTextAnalysisResult
		if err := json.Unmarshal(result.Result, &taskResult); err != nil {
			// Skip malformed results
			continue
		}

		mu.Lock()
		totalWords += taskResult.WordCount
		totalChars += taskResult.CharCount
		totalLines += taskResult.LineCount
		totalFiles++
		for char, count := range taskResult.CharFreq {
			charFreq[char] += count
		}
		for word, count := range taskResult.WordFreq {
			wordFreq[word] += count
		}
		mu.Unlock()
	}

	// Create aggregated output
	aggOutput := AggregatedTextAnalysisOutput{
		TotalFiles:    totalFiles,
		TotalWords:    totalWords,
		TotalChars:    totalChars,
		TotalLines:    totalLines,
		CharFrequency: charFreq,
		WordFrequency: wordFreq,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	completed := 0
	failed := 0
	for _, result := range results {
		switch result.Status {
		case adapter.TaskResultStatusCompleted:
			completed++
		case adapter.TaskResultStatusFailed, adapter.TaskResultStatusCancelled:
			failed++
		}
	}

	status := adapter.ApplicationResultStatusCompleted
	if completed == 0 && failed > 0 {
		status = adapter.ApplicationResultStatusFailed
	} else if failed > 0 {
		status = adapter.ApplicationResultStatusPartial
	}

	appResult := adapter.ApplicationResult{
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
			TotalTasks:     len(plan.Tasks),
			CompletedTasks: completed,
			FailedTasks:    failed,
		},
	}

	return appResult, nil
}

// OnWorkloadStateChange handles workload state changes.
func (a *BatchTextAnalysisAdapter) OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState adapter.WorkloadState) error {
	// Could be used to log state changes or trigger callbacks
	return nil
}

// BatchTextAnalysisPayload represents the payload for a single text analysis task.
type BatchTextAnalysisPayload struct {
	FilePath      string   `json:"file_path"`
	RelPath       string   `json:"rel_path"`
	AnalysisTypes []string `json:"analysis_types"`
	MinWordLength int      `json:"min_word_length"`
	CaseSensitive bool     `json:"case_sensitive"`
}

// BatchTextAnalysisResult represents the result of a single text analysis task.
type BatchTextAnalysisResult struct {
	FilePath  string           `json:"file_path"`
	RelPath   string           `json:"rel_path"`
	WordCount int64            `json:"word_count"`
	CharCount int64            `json:"char_count"`
	LineCount int64            `json:"line_count"`
	CharFreq  map[rune]int64   `json:"char_freq"`
	WordFreq  map[string]int64 `json:"word_freq"`
}

// AggregatedTextAnalysisOutput represents the final aggregated output.
type AggregatedTextAnalysisOutput struct {
	TotalFiles    int              `json:"total_files"`
	TotalWords    int64            `json:"total_words"`
	TotalChars    int64            `json:"total_chars"`
	TotalLines    int64            `json:"total_lines"`
	CharFrequency map[rune]int64   `json:"char_frequency"`
	WordFrequency map[string]int64 `json:"word_frequency"`
}

// scanFiles scans for files matching the pattern.
func (a *BatchTextAnalysisAdapter) scanFiles(rootDir, pattern string, includeSubdirs bool) ([]string, error) {
	if includeSubdirs {
		return a.scanFilesRecursive(rootDir, pattern)
	}
	return a.scanFilesNonRecursive(rootDir, pattern)
}

func (a *BatchTextAnalysisAdapter) scanFilesRecursive(rootDir, pattern string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			matched, _ := filepath.Match(pattern, d.Name())
			if matched {
				files = append(files, path)
			}
		}
		return nil
	})
	return files, err
}

func (a *BatchTextAnalysisAdapter) scanFilesNonRecursive(rootDir, pattern string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(rootDir, pattern))
	if err != nil {
		return nil, err
	}
	return matches, nil
}

// toStringSlice accepts []string, []any, or a single string so callers can use
// either JSON-decoded configuration or native Go configuration.
func toStringSlice(value any) []string {
	switch typed := value.(type) {
	case []string:
		return append([]string(nil), typed...)
	case []any:
		result := make([]string, 0, len(typed))
		for _, item := range typed {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	case string:
		if typed == "" {
			return nil
		}
		return []string{typed}
	default:
		return nil
	}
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
	case json.Number:
		if parsed, err := typed.Int64(); err == nil {
			return int(parsed)
		}
	}
	return fallback
}

// BatchTextAnalysisTaskHandler implements the worker-side compute handler.
type BatchTextAnalysisTaskHandler struct{}

func NewBatchTextAnalysisTaskHandler() *BatchTextAnalysisTaskHandler {
	return &BatchTextAnalysisTaskHandler{}
}

func (h *BatchTextAnalysisTaskHandler) Type() compute.TaskType {
	return compute.TaskType("batch-text-analysis-task")
}

func (h *BatchTextAnalysisTaskHandler) Execute(ctx context.Context, payload []byte) ([]byte, error) {
	var req BatchTextAnalysisPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// Read the file
	content, err := os.ReadFile(req.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	text := string(content)
	if !req.CaseSensitive {
		text = strings.ToLower(text)
	}

	// Perform analysis
	result := BatchTextAnalysisResult{
		FilePath:  req.FilePath,
		RelPath:   req.RelPath,
		LineCount: int64(strings.Count(text, "\n")) + 1,
		CharCount: int64(len(text)),
		CharFreq:  make(map[rune]int64),
		WordFreq:  make(map[string]int64),
	}

	// Character frequency
	for _, r := range text {
		result.CharFreq[r]++
	}

	// Word frequency
	words := strings.Fields(text)
	result.WordCount = int64(len(words))
	for _, word := range words {
		if len(word) >= req.MinWordLength {
			result.WordFreq[word]++
		}
	}

	return json.Marshal(result)
}

// Register the adapter with the registry.
func Register(registry *adapter.AdapterRegistry) error {
	return registry.Register(NewBatchTextAnalysisAdapter(registry))
}

