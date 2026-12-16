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

	blenderadapter "github.com/nexus/examples/adapters/blender"
)

// BlenderExecutor implements TaskExecutor for Blender rendering tasks.
type BlenderExecutor struct {
	mu      sync.RWMutex
	running map[string]context.CancelFunc
}

// NewBlenderExecutor creates a new Blender executor.
func NewBlenderExecutor() *BlenderExecutor {
	return &BlenderExecutor{
		running: make(map[string]context.CancelFunc),
	}
}

// RuntimeID returns the unique identifier for this executor's runtime.
func (e *BlenderExecutor) RuntimeID() string {
	return "blender"
}

// RuntimeVersion returns the version of this executor's runtime.
func (e *BlenderExecutor) RuntimeVersion() string {
	return "1.0"
}

// Cancel signals the executor to cancel any ongoing execution for the given task.
func (e *BlenderExecutor) Cancel(taskID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cancel, ok := e.running[taskID]; ok {
		cancel()
		return nil
	}
	return fmt.Errorf("task %s not running", taskID)
}

// SupportedTaskTypes returns the task types this executor can handle.
func (e *BlenderExecutor) SupportedTaskTypes() []string {
	return []string{"blender_render_frame"}
}

// Execute runs a Blender render task and returns the result.
func (e *BlenderExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	// Parse the payload
	var payload BlenderRenderPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Validate scene file exists
	if _, err := os.Stat(payload.SceneFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("scene file not found: %s", payload.SceneFile),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Resolve Blender executable
	blenderPath, err := blenderadapter.FindBlenderExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("blender executable not found: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Create output directory
	outputDir := filepath.Dir(payload.OutputPath)
	if outputDir != "" {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusFailed,
				Error:           fmt.Sprintf("failed to create output directory: %v", err),
				ExecutionTimeMs: time.Since(startTime).Milliseconds(),
			}, nil
		}
	}

	// Build Blender command
	// blender -b scene.blend -E CYCLES -f frame -o output_path -F PNG
	args := []string{
		"-b", payload.SceneFile,
		"-E", payload.RenderEngine,
		"-f", fmt.Sprintf("%d", payload.Frame),
		"-o", payload.OutputPath,
		"-F", payload.OutputFormat,
	}

	if payload.DeviceType != "" && payload.DeviceType != "CPU" {
		args = append(args, "-D", payload.DeviceType)
	}

	if payload.ResolutionX > 0 && payload.ResolutionY > 0 {
		args = append(args, "-x", fmt.Sprintf("%d", payload.ResolutionX))
		args = append(args, "-y", fmt.Sprintf("%d", payload.ResolutionY))
	}

	if payload.ResolutionPct > 0 && payload.ResolutionPct != 100 {
		args = append(args, "-p", fmt.Sprintf("%d", payload.ResolutionPct))
	}

	// Check if the task is already running
	e.mu.Lock()
	if _, running := e.running[req.TaskID]; running {
		e.mu.Unlock()
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("task %s is already running", req.TaskID),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Create a cancellable context for this task execution
	taskCtx, cancel := context.WithCancel(ctx)
	e.running[req.TaskID] = cancel
	e.mu.Unlock()

	// Ensure cleanup
	defer func() {
		e.mu.Lock()
		delete(e.running, req.TaskID)
		e.mu.Unlock()
	}()

	// Execute Blender
	cmd := exec.CommandContext(taskCtx, blenderPath, args...)
	cmd.Dir = filepath.Dir(payload.SceneFile)

	// Capture stdout and stderr
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		if taskCtx.Err() == context.Canceled {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusCancelled,
				Error:           "task cancelled",
				ExecutionTimeMs: executionTimeMs,
			}, nil
		}

		// Determine if error is retryable
		status := ExecutionStatusFailed
		if isRetryableError(err) {
			status = ExecutionStatusRetryable
		}

		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          status,
			Error:           fmt.Sprintf("blender failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Verify output file exists
	// Blender outputs files like frame_0001.png, frame_0002.png, etc.
	outputFile := findOutputFile(filepath.Dir(payload.OutputPath), payload.Frame, payload.OutputFormat)

	result := BlenderRenderResult{
		Frame:          payload.Frame,
		OutputFile:     outputFile,
		RenderTimeMs:   executionTimeMs,
	}
	resultBytes, _ := json.Marshal(result)

	return &TaskExecutionResult{
		TaskID:            req.TaskID,
		Status:            ExecutionStatusSuccess,
		Result:            resultBytes,
		ExecutionTimeMs:   executionTimeMs,
		OutputArtifacts:   map[string]string{"output_file": outputFile},
	}, nil
}

// BlenderRenderPayload represents the payload for a Blender render frame task.
type BlenderRenderPayload struct {
	SceneFile       string `json:"scene_file"`
	Frame           int    `json:"frame"`
	RenderEngine    string `json:"render_engine"`
	DeviceType      string `json:"device_type"`
	ResolutionX     int    `json:"resolution_x"`
	ResolutionY     int    `json:"resolution_y"`
	ResolutionPct   int    `json:"resolution_percentage"`
	OutputFormat    string `json:"output_format"`
	ColorMode       string `json:"color_mode"`
	OutputPath      string `json:"output_path"`
}

// BlenderRenderResult represents the result of a single frame render task.
type BlenderRenderResult struct {
	Frame          int    `json:"frame"`
	OutputFile     string `json:"output_file"`
	RenderTimeMs   int64  `json:"render_time_ms"`
	Error          string `json:"error,omitempty"`
}

// findOutputFile finds the rendered output file for a given frame.
func findOutputFile(outputDir string, frame int, format string) string {
	// Blender outputs files like frame_0001.png, frame_0002.png, etc.
	// The exact pattern depends on the output path template
	pattern := fmt.Sprintf("*%04d.%s", frame, strings.ToLower(format))
	matches, _ := filepath.Glob(filepath.Join(outputDir, pattern))
	if len(matches) > 0 {
		return matches[0]
	}

	// Try alternative pattern
	pattern = fmt.Sprintf("frame_%04d.%s", frame, strings.ToLower(format))
	matches, _ = filepath.Glob(filepath.Join(outputDir, pattern))
	if len(matches) > 0 {
		return matches[0]
	}

	return ""
}