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

	blenderadapter "github.com/VivekRay19/NEURON/examples/adapters/blender"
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
	return []string{"blender_render_frame", "blender_render_tile"}
}

// Execute runs a Blender render task and returns the result.
func (e *BlenderExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	// Determine task type from payload
	var framePayload BlenderRenderPayload
	if err := json.Unmarshal(req.Payload, &framePayload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Check if it's a tile rendering task by looking for tile fields
	var tilePayload BlenderRenderTilePayload
	isTileTask := false
	if err := json.Unmarshal(req.Payload, &tilePayload); err == nil {
		if tilePayload.TileWidth > 0 && tilePayload.TileHeight > 0 {
			isTileTask = true
		}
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

	// Get scene file from input artifacts (downloaded by worker asset manager)
	sceneFile := e.resolveSceneFile(req.InputArtifacts, framePayload.SceneFile, tilePayload.SceneFile)
	if sceneFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           "scene file not found in input artifacts",
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Validate scene file exists
	if _, err := os.Stat(sceneFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("scene file not found: %s", sceneFile),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Create temporary output directory for this task
	outputDir, err := os.MkdirTemp("", "blender-output-*")
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create output directory: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}
	defer os.RemoveAll(outputDir) // Cleanup on completion

	// Build Blender command based on task type
	var args []string
	var outputFile string
	var resultPayload interface{}

	if isTileTask {
		args, outputFile, resultPayload = e.buildTileRenderArgs(&tilePayload, outputDir, blenderPath)
	} else {
		args, outputFile, resultPayload = e.buildFrameRenderArgs(&framePayload, outputDir, blenderPath)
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
	cmd.Dir = filepath.Dir(sceneFile)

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
	if _, err := os.Stat(outputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("output file not found: %s", outputFile),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	resultBytes, _ := json.Marshal(resultPayload)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": outputFile},
	}, nil
}

// resolveSceneFile finds the scene file from input artifacts or uses the payload path.
func (e *BlenderExecutor) resolveSceneFile(inputArtifacts map[string]string, frameSceneFile, tileSceneFile string) string {
	// First check input artifacts (downloaded by worker asset manager)
	for name, path := range inputArtifacts {
		// Look for .blend files
		if strings.HasSuffix(strings.ToLower(name), ".blend") || strings.HasSuffix(strings.ToLower(path), ".blend") {
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}

	// Fallback to payload scene file (for backward compatibility)
	sceneFile := frameSceneFile
	if sceneFile == "" {
		sceneFile = tileSceneFile
	}
	if sceneFile != "" {
		if _, err := os.Stat(sceneFile); err == nil {
			return sceneFile
		}
	}

	return ""
}

// buildFrameRenderArgs builds the Blender command line for frame rendering.
func (e *BlenderExecutor) buildFrameRenderArgs(payload *BlenderRenderPayload, outputDir, blenderPath string) ([]string, string, BlenderRenderResult) {
	// Output path template - Blender will replace #### with frame number
	outputPath := filepath.Join(outputDir, "frame_")

	args := []string{
		"-b", payload.SceneFile,
		"-E", payload.RenderEngine,
		"-f", fmt.Sprintf("%d", payload.Frame),
		"-o", outputPath,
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

	// Expected output file
	outputFile := filepath.Join(outputDir, fmt.Sprintf("frame_%04d.%s", payload.Frame, strings.ToLower(payload.OutputFormat)))

	result := BlenderRenderResult{
		Frame:        payload.Frame,
		OutputFile:   outputFile,
		RenderTimeMs: 0, // Will be set by caller
	}

	return args, outputFile, result
}

// buildTileRenderArgs builds the Blender command line for tile rendering.
func (e *BlenderExecutor) buildTileRenderArgs(payload *BlenderRenderTilePayload, outputDir, blenderPath string) ([]string, string, BlenderRenderTileResult) {
	// Output path template for tile
	outputPath := filepath.Join(outputDir, fmt.Sprintf("tile_%d_%d_", payload.TileY, payload.TileX))

	// Blender border rendering uses normalized coordinates (0.0 to 1.0)
	// Calculate border for this tile
	borderMinX := float64(payload.TileX*payload.TileWidth) / float64(payload.ResolutionX)
	borderMaxX := float64((payload.TileX+1)*payload.TileWidth) / float64(payload.ResolutionX)
	borderMinY := float64(payload.TileY*payload.TileHeight) / float64(payload.ResolutionY)
	borderMaxY := float64((payload.TileY+1)*payload.TileHeight) / float64(payload.ResolutionY)

	// Clamp to [0, 1]
	if borderMaxX > 1.0 {
		borderMaxX = 1.0
	}
	if borderMaxY > 1.0 {
		borderMaxY = 1.0
	}

	args := []string{
		"-b", payload.SceneFile,
		"-E", payload.RenderEngine,
		"-f", fmt.Sprintf("%d", payload.Frame),
		"-o", outputPath,
		"-F", payload.OutputFormat,
		// Border rendering for tile
		"--render-border", fmt.Sprintf("%.4f,%.4f,%.4f,%.4f", borderMinX, borderMinY, borderMaxX, borderMaxY),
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

	// Expected output file
	outputFile := filepath.Join(outputDir, fmt.Sprintf("tile_%d_%d_%04d.%s", payload.TileY, payload.TileX, payload.Frame, strings.ToLower(payload.OutputFormat)))

	result := BlenderRenderTileResult{
		TileX:        payload.TileX,
		TileY:        payload.TileY,
		TileWidth:    payload.TileWidth,
		TileHeight:   payload.TileHeight,
		OutputFile:   outputFile,
		RenderTimeMs: 0, // Will be set by caller
	}

	return args, outputFile, result
}

// BlenderRenderPayload represents the payload for a Blender render frame task.
type BlenderRenderPayload struct {
	SceneFile     string `json:"scene_file"`
	Frame         int    `json:"frame"`
	RenderEngine  string `json:"render_engine"`
	DeviceType    string `json:"device_type"`
	ResolutionX   int    `json:"resolution_x"`
	ResolutionY   int    `json:"resolution_y"`
	ResolutionPct int    `json:"resolution_percentage"`
	OutputFormat  string `json:"output_format"`
	ColorMode     string `json:"color_mode"`
	OutputPath    string `json:"output_path"`
}

// BlenderRenderTilePayload represents the payload for a Blender render tile task.
type BlenderRenderTilePayload struct {
	SceneFile       string `json:"scene_file"`
	Frame           int    `json:"frame"`
	RenderEngine    string `json:"render_engine"`
	DeviceType      string `json:"device_type"`
	ResolutionX     int    `json:"resolution_x"`
	ResolutionY     int    `json:"resolution_y"`
	ResolutionPct   int    `json:"resolution_percentage"`
	TileX           int    `json:"tile_x"`
	TileY           int    `json:"tile_y"`
	TileWidth       int    `json:"tile_width"`
	TileHeight      int    `json:"tile_height"`
	OutputFormat    string `json:"output_format"`
	ColorMode       string `json:"color_mode"`
	OutputPath      string `json:"output_path"`
}

// BlenderRenderResult represents the result of a single frame render task.
type BlenderRenderResult struct {
	Frame        int    `json:"frame"`
	OutputFile   string `json:"output_file"`
	RenderTimeMs int64  `json:"render_time_ms"`
	Error        string `json:"error,omitempty"`
}

// BlenderRenderTileResult represents the result of a single tile render task.
type BlenderRenderTileResult struct {
	TileX        int    `json:"tile_x"`
	TileY        int    `json:"tile_y"`
	TileWidth    int    `json:"tile_width"`
	TileHeight   int    `json:"tile_height"`
	OutputFile   string `json:"output_file"`
	RenderTimeMs int64  `json:"render_time_ms"`
	Error        string `json:"error,omitempty"`
}
