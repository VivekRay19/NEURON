package blender

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// BlenderAdapter implements the ApplicationAdapter interface for Blender rendering.
type BlenderAdapter struct {
	adapter.BaseAdapter
	mu       sync.RWMutex
	registry *adapter.AdapterRegistry
}

// NewBlenderAdapter creates a new Blender adapter.
func NewBlenderAdapter(registry *adapter.AdapterRegistry) *BlenderAdapter {
	return &BlenderAdapter{
		registry: registry,
	}
}

// NewAdapter creates an adapter not bound to a registry. Register it with
// AdapterRegistry.Register before submitting workloads.
func NewAdapter() *BlenderAdapter {
	return NewBlenderAdapter(nil)
}

// Manifest returns the adapter manifest.
func (a *BlenderAdapter) Manifest() adapter.AdapterManifest {
	return Manifest()
}

// OptionalCapabilities returns the optional capabilities this adapter supports.
func (a *BlenderAdapter) OptionalCapabilities() []adapter.AdapterCapability {
	return []adapter.AdapterCapability{
		adapter.CapabilityDiscovery,
		adapter.CapabilityAggregation,
	}
}

// Discover discovers available Blender workloads (scene files).
func (a *BlenderAdapter) Discover(ctx context.Context, scope adapter.ApplicationScope) ([]adapter.DiscoveredWorkload, error) {
	// Look for Blender executable
	blenderPath, err := FindBlenderExecutable()
	if err != nil {
		// Blender not found, return empty discovery
		return []adapter.DiscoveredWorkload{}, nil
	}

	version, err := GetBlenderVersion(blenderPath)
	if err != nil {
		version = "unknown"
	}

	// Detect available devices
	devices, _ := DetectBlenderDevices(blenderPath)

	return []adapter.DiscoveredWorkload{
		{
			WorkloadID:        "blender-render-frame",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "blender_render_frame",
			Description:       "Blender 3D rendering (frame-based distribution)",
			EstimatedTasks:    0, // Unknown until planned
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          4 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"blender_path":          blenderPath,
				"blender_version":       version,
				"render_engine":         "CYCLES",
				"device_type":           "CPU",
				"available_devices":     devices,
				"frame_start":           1,
				"frame_end":             100,
				"frame_step":            1,
				"resolution_x":          1920,
				"resolution_y":          1080,
				"resolution_percentage": 100,
				"output_format":         "PNG",
				"color_mode":            "RGBA",
			},
			Metadata: adapter.Metadata{
				"description":       "Distributed Blender rendering using frame-based distribution",
				"blender_path":      blenderPath,
				"blender_version":   version,
				"available_devices": strings.Join(devices, ","),
			},
		},
		{
			WorkloadID:        "blender-render-tile",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "blender_render_tile",
			Description:       "Blender 3D rendering (tile-based distribution for single frame)",
			EstimatedTasks:    0, // Unknown until planned
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          4 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"blender_path":          blenderPath,
				"blender_version":       version,
				"render_engine":         "CYCLES",
				"device_type":           "CPU",
				"available_devices":     devices,
				"frame":                 1,
				"resolution_x":          1920,
				"resolution_y":          1080,
				"resolution_percentage": 100,
				"tile_x":                0,
				"tile_y":                0,
				"tile_width":            256,
				"tile_height":           256,
				"output_format":         "PNG",
				"color_mode":            "RGBA",
			},
			Metadata: adapter.Metadata{
				"description":       "Distributed Blender rendering using tile-based distribution",
				"blender_path":      blenderPath,
				"blender_version":   version,
				"available_devices": strings.Join(devices, ","),
			},
		},
	}, nil
}

// Plan creates an execution plan for Blender rendering.
func (a *BlenderAdapter) Plan(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	if err := request.Validate(); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("invalid request: %w", err)
	}

	switch request.WorkloadType {
	case "blender_render_frame":
		return a.planFrameRendering(ctx, request)
	case "blender_render_tile":
		return a.planTileRendering(ctx, request)
	default:
		return adapter.WorkloadPlan{}, fmt.Errorf("unsupported workload type: %s", request.WorkloadType)
	}
}

// planFrameRendering creates a plan for frame-based distributed rendering.
func (a *BlenderAdapter) planFrameRendering(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Extract configuration
	blenderPath, _ := request.Config["blender_path"].(string)
	if blenderPath == "" {
		blenderPath, _ = FindBlenderExecutable()
		if blenderPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("blender executable not found")
		}
	}

	_ = request.Config["blender_version"]
	renderEngine, _ := request.Config["render_engine"].(string)
	if renderEngine == "" {
		renderEngine = "CYCLES"
	}
	deviceType, _ := request.Config["device_type"].(string)
	if deviceType == "" {
		deviceType = "CPU"
	}

	frameStart := toInt(request.Config["frame_start"], 1)
	frameEnd := toInt(request.Config["frame_end"], frameStart)
	frameStep := toInt(request.Config["frame_step"], 1)
	resolutionX := toInt(request.Config["resolution_x"], 1920)
	resolutionY := toInt(request.Config["resolution_y"], 1080)
	resolutionPercentage := toInt(request.Config["resolution_percentage"], 100)
	outputFormat, _ := request.Config["output_format"].(string)
	if outputFormat == "" {
		outputFormat = "PNG"
	}
	colorMode, _ := request.Config["color_mode"].(string)
	if colorMode == "" {
		colorMode = "RGBA"
	}

	sceneFile, _ := request.Config["scene_file"].(string)
	if sceneFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("scene_file is required")
	}

	// Validate scene file exists
	if _, err := os.Stat(sceneFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("scene file not found: %s", sceneFile)
	}

	// Validate frame range
	if frameEnd < frameStart {
		return adapter.WorkloadPlan{}, fmt.Errorf("frame_end must be >= frame_start")
	}
	if frameStep <= 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("frame_step must be > 0")
	}

	// Create task definitions - one task per frame (or frame range)
	var tasks []adapter.TaskDefinition
	for frame := frameStart; frame <= frameEnd; frame += frameStep {
		taskID := fmt.Sprintf("%s-frame-%d", request.WorkloadID, frame)

		// Create payload for the task
		payload := BlenderRenderPayload{
			SceneFile:     sceneFile,
			Frame:         frame,
			RenderEngine:  renderEngine,
			DeviceType:    deviceType,
			ResolutionX:   resolutionX,
			ResolutionY:   resolutionY,
			ResolutionPct: resolutionPercentage,
			OutputFormat:  outputFormat,
			ColorMode:     colorMode,
			OutputPath:    "", // Will be set by worker
		}
		payloadBytes, _ := json.Marshal(payload)

		tasks = append(tasks, adapter.TaskDefinition{
			TaskID:   taskID,
			TaskType: "blender_render_frame",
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
			Timeout:        30 * time.Minute,
		})
	}

	if len(tasks) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("no frames to render")
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "blender_render_frame",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"blender_path":          blenderPath,
				"blender_version":       toString(request.Config["blender_version"]),
				"scene_file":            sceneFile,
				"render_engine":         renderEngine,
				"device_type":           deviceType,
				"frame_start":           frameStart,
				"frame_end":             frameEnd,
				"frame_step":            frameStep,
				"resolution_x":          resolutionX,
				"resolution_y":          resolutionY,
				"resolution_percentage": resolutionPercentage,
				"output_format":         outputFormat,
				"color_mode":            colorMode,
			},
		},
		Tasks: tasks,
		InputDependencies: []adapter.InputDependency{
			{
				Name:      filepath.Base(sceneFile),
				Path:      sceneFile,
				SHA256:    "", // Will be computed by asset cache
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    len(tasks),
			RequiredResultFields: []string{"output_file", "frame", "render_time_ms"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "merge",
				Format: "json",
			},
		},
		AggregationStrategy: "merge",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"blender_render_frame"},
			RequiredCapabilities: []string{"blender_render"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planTileRendering creates a plan for tile-based distributed rendering of a single frame.
func (a *BlenderAdapter) planTileRendering(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Extract configuration
	blenderPath, _ := request.Config["blender_path"].(string)
	if blenderPath == "" {
		blenderPath, _ = FindBlenderExecutable()
		if blenderPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("blender executable not found")
		}
	}

	_ = request.Config["blender_version"]
	renderEngine, _ := request.Config["render_engine"].(string)
	if renderEngine == "" {
		renderEngine = "CYCLES"
	}
	deviceType, _ := request.Config["device_type"].(string)
	if deviceType == "" {
		deviceType = "CPU"
	}

	frame := toInt(request.Config["frame"], 1)
	resolutionX := toInt(request.Config["resolution_x"], 1920)
	resolutionY := toInt(request.Config["resolution_y"], 1080)
	resolutionPercentage := toInt(request.Config["resolution_percentage"], 100)
	tileWidth := toInt(request.Config["tile_width"], 256)
	tileHeight := toInt(request.Config["tile_height"], 256)
	outputFormat, _ := request.Config["output_format"].(string)
	if outputFormat == "" {
		outputFormat = "PNG"
	}
	colorMode, _ := request.Config["color_mode"].(string)
	if colorMode == "" {
		colorMode = "RGBA"
	}

	sceneFile, _ := request.Config["scene_file"].(string)
	if sceneFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("scene_file is required")
	}

	// Validate scene file exists
	if _, err := os.Stat(sceneFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("scene file not found: %s", sceneFile)
	}

	// Validate tile configuration
	if tileWidth <= 0 || tileWidth > resolutionX {
		return adapter.WorkloadPlan{}, fmt.Errorf("tile_width must be > 0 and <= resolution_x")
	}
	if tileHeight <= 0 || tileHeight > resolutionY {
		return adapter.WorkloadPlan{}, fmt.Errorf("tile_height must be > 0 and <= resolution_y")
	}

	// Calculate tile grid
	tilesX := (resolutionX + tileWidth - 1) / tileWidth
	tilesY := (resolutionY + tileHeight - 1) / tileHeight
	totalTiles := tilesX * tilesY

	if totalTiles == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("no tiles to render")
	}

	// Create task definitions - one task per tile
	var tasks []adapter.TaskDefinition
	for tileY := 0; tileY < tilesY; tileY++ {
		for tileX := 0; tileX < tilesX; tileX++ {
			// Calculate actual tile dimensions (edge tiles may be smaller)
			actualTileWidth := tileWidth
			if tileX == tilesX-1 {
				actualTileWidth = resolutionX - tileX*tileWidth
			}
			actualTileHeight := tileHeight
			if tileY == tilesY-1 {
				actualTileHeight = resolutionY - tileY*tileHeight
			}

			taskID := fmt.Sprintf("%s-tile-%d-%d", request.WorkloadID, tileY, tileX)

			// Create payload for the tile task
			payload := BlenderRenderTilePayload{
				SceneFile:       sceneFile,
				Frame:           frame,
				RenderEngine:    renderEngine,
				DeviceType:      deviceType,
				ResolutionX:     resolutionX,
				ResolutionY:     resolutionY,
				ResolutionPct:   resolutionPercentage,
				TileX:           tileX,
				TileY:           tileY,
				TileWidth:       actualTileWidth,
				TileHeight:      actualTileHeight,
				OutputFormat:    outputFormat,
				ColorMode:       colorMode,
				OutputPath:      "", // Will be set by worker
			}
			payloadBytes, _ := json.Marshal(payload)

			tasks = append(tasks, adapter.TaskDefinition{
				TaskID:   taskID,
				TaskType: "blender_render_tile",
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
				Timeout:        30 * time.Minute,
			})
		}
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "blender_render_tile",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"blender_path":          blenderPath,
				"blender_version":       toString(request.Config["blender_version"]),
				"scene_file":            sceneFile,
				"render_engine":         renderEngine,
				"device_type":           deviceType,
				"frame":                 frame,
				"resolution_x":          resolutionX,
				"resolution_y":          resolutionY,
				"resolution_percentage": resolutionPercentage,
				"tile_width":            tileWidth,
				"tile_height":           tileHeight,
				"tiles_x":               tilesX,
				"tiles_y":               tilesY,
				"output_format":         outputFormat,
				"color_mode":            colorMode,
			},
		},
		Tasks: tasks,
		InputDependencies: []adapter.InputDependency{
			{
				Name:      filepath.Base(sceneFile),
				Path:      sceneFile,
				SHA256:    "", // Will be computed by asset cache
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    len(tasks),
			RequiredResultFields: []string{"output_file", "tile_x", "tile_y", "tile_width", "tile_height", "render_time_ms"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "composite",
				Format: "image",
			},
		},
		AggregationStrategy: "composite",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"blender_render_tile"},
			RequiredCapabilities: []string{"blender_render"},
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
func (a *BlenderAdapter) Validate(ctx context.Context, plan adapter.WorkloadPlan) error {
	if plan.WorkloadID == "" {
		return fmt.Errorf("workload_id is required")
	}
	if plan.AdapterID != a.Manifest().ID {
		return fmt.Errorf("adapter ID mismatch: expected %s, got %s", a.Manifest().ID, plan.AdapterID)
	}
	if len(plan.Tasks) == 0 {
		return fmt.Errorf("at least one task is required")
	}
	validTaskTypes := map[string]bool{
		"blender_render_frame": true,
		"blender_render_tile":  true,
	}
	for i, task := range plan.Tasks {
		if task.TaskID == "" {
			return fmt.Errorf("task %d: task_id is required", i)
		}
		if !validTaskTypes[task.TaskType] {
			return fmt.Errorf("task %d: unsupported task type %s", i, task.TaskType)
		}
	}
	return nil
}

// AggregateResults aggregates task results into a final application result.
func (a *BlenderAdapter) AggregateResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	switch plan.WorkloadType {
	case "blender_render_frame":
		return a.aggregateFrameResults(ctx, plan, results)
	case "blender_render_tile":
		return a.aggregateTileResults(ctx, plan, results)
	default:
		return adapter.ApplicationResult{}, fmt.Errorf("unsupported workload type for aggregation: %s", plan.WorkloadType)
	}
}

// aggregateFrameResults aggregates frame rendering results.
func (a *BlenderAdapter) aggregateFrameResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	var (
		completedFrames []map[string]any
		totalRenderTime int64
		completed       int
		failed          int
	)

	for _, result := range results {
		if result.Status != adapter.TaskResultStatusCompleted {
			failed++
			continue
		}

		var frameResult BlenderRenderResult
		if err := json.Unmarshal(result.Result, &frameResult); err != nil {
			// Skip malformed results
			continue
		}

		completedFrames = append(completedFrames, map[string]any{
			"frame":          frameResult.Frame,
			"output_file":    frameResult.OutputFile,
			"render_time_ms": frameResult.RenderTimeMs,
		})
		totalRenderTime += frameResult.RenderTimeMs
		completed++
	}

	status := adapter.ApplicationResultStatusCompleted
	if completed == 0 && failed > 0 {
		status = adapter.ApplicationResultStatusFailed
	} else if failed > 0 {
		status = adapter.ApplicationResultStatusPartial
	}

	aggOutput := BlenderAggregatedOutput{
		TotalFrames:       len(plan.Tasks),
		CompletedFrames:   completed,
		FailedFrames:      failed,
		TotalRenderTimeMs: totalRenderTime,
		Frames:            completedFrames,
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
			TotalComputeTime: time.Duration(totalRenderTime) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// aggregateTileResults aggregates tile rendering results.
func (a *BlenderAdapter) aggregateTileResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	var (
		completedTiles  []map[string]any
		totalRenderTime int64
		completed       int
		failed          int
	)

	// Get expected tile grid from job config
	tilesX := toInt(plan.JobConfig.Config["tiles_x"], 0)
	tilesY := toInt(plan.JobConfig.Config["tiles_y"], 0)

	for _, result := range results {
		if result.Status != adapter.TaskResultStatusCompleted {
			failed++
			continue
		}

		var tileResult BlenderRenderTileResult
		if err := json.Unmarshal(result.Result, &tileResult); err != nil {
			// Skip malformed results
			continue
		}

		completedTiles = append(completedTiles, map[string]any{
			"tile_x":         tileResult.TileX,
			"tile_y":         tileResult.TileY,
			"tile_width":     tileResult.TileWidth,
			"tile_height":    tileResult.TileHeight,
			"output_file":    tileResult.OutputFile,
			"render_time_ms": tileResult.RenderTimeMs,
		})
		totalRenderTime += tileResult.RenderTimeMs
		completed++
	}

	status := adapter.ApplicationResultStatusCompleted
	if completed == 0 && failed > 0 {
		status = adapter.ApplicationResultStatusFailed
	} else if failed > 0 {
		status = adapter.ApplicationResultStatusPartial
	}

	aggOutput := BlenderTileAggregatedOutput{
		TotalTiles:       len(plan.Tasks),
		CompletedTiles:   completed,
		FailedTiles:      failed,
		TotalRenderTimeMs: totalRenderTime,
		TilesX:           tilesX,
		TilesY:           tilesY,
		Tiles:            completedTiles,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "composite",
			Format: "image",
		},
		CompletedAt: time.Now(),
		Statistics: adapter.WorkloadStatistics{
			TotalTasks:       len(plan.Tasks),
			CompletedTasks:   completed,
			FailedTasks:      failed,
			TotalDuration:    0,
			TotalComputeTime: time.Duration(totalRenderTime) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// OnWorkloadStateChange handles workload state changes.
func (a *BlenderAdapter) OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState adapter.WorkloadState) error {
	return nil
}

// BlenderRenderPayload represents the payload for a single frame render task.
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
	OutputPath    string `json:"output_path,omitempty"`
}

// BlenderRenderResult represents the result of a single frame render task.
type BlenderRenderResult struct {
	Frame        int    `json:"frame"`
	OutputFile   string `json:"output_file"`
	RenderTimeMs int64  `json:"render_time_ms"`
	Error        string `json:"error,omitempty"`
}

// BlenderAggregatedOutput represents the aggregated output of a Blender workload.
type BlenderAggregatedOutput struct {
	TotalFrames       int              `json:"total_frames"`
	CompletedFrames   int              `json:"completed_frames"`
	FailedFrames      int              `json:"failed_frames"`
	TotalRenderTimeMs int64            `json:"total_render_time_ms"`
	Frames            []map[string]any `json:"frames"`
}

// BlenderRenderTilePayload represents the payload for a single tile render task.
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
	OutputPath      string `json:"output_path,omitempty"`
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

// BlenderTileAggregatedOutput represents the aggregated output of a tile-based Blender workload.
type BlenderTileAggregatedOutput struct {
	TotalTiles        int              `json:"total_tiles"`
	CompletedTiles    int              `json:"completed_tiles"`
	FailedTiles       int              `json:"failed_tiles"`
	TotalRenderTimeMs int64            `json:"total_render_time_ms"`
	TilesX            int              `json:"tiles_x"`
	TilesY            int              `json:"tiles_y"`
	Tiles             []map[string]any `json:"tiles"`
}

// FindBlenderExecutable attempts to find the Blender executable on the system.
func FindBlenderExecutable() (string, error) {
	var paths []string

	switch runtime.GOOS {
	case "windows":
		paths = []string{
			`C:\Program Files\Blender Foundation\Blender\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 4.2\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 4.1\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 4.0\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 3.6\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 3.5\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 3.4\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 3.3\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 3.2\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 3.1\blender.exe`,
			`C:\Program Files\Blender Foundation\Blender 3.0\blender.exe`,
			`C:\Users\%USERNAME%\AppData\Local\Programs\Blender Foundation\Blender\blender.exe`,
		}
	case "darwin":
		paths = []string{
			"/Applications/Blender.app/Contents/MacOS/Blender",
			"/Applications/Blender 4.2.app/Contents/MacOS/Blender",
			"/Applications/Blender 4.1.app/Contents/MacOS/Blender",
			"/Applications/Blender 4.0.app/Contents/MacOS/Blender",
			"/Applications/Blender 3.6.app/Contents/MacOS/Blender",
			"/usr/local/bin/blender",
			"/opt/homebrew/bin/blender",
		}
	default: // Linux
		paths = []string{
			"/usr/bin/blender",
			"/usr/local/bin/blender",
			"/snap/bin/blender",
			"/opt/blender/blender",
			"/home/$USER/blender/blender",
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

	// Check PATH
	names := []string{"blender"}
	if runtime.GOOS == "windows" {
		names = append(names, "blender.exe")
	}
	for _, name := range names {
		if path, err := findInPath(name); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("Blender executable not found")
}

func findInPath(name string) (string, error) {
	pathEnv := os.Getenv("PATH")
	for _, dir := range filepath.SplitList(pathEnv) {
		fullPath := filepath.Join(dir, name)
		if _, err := os.Stat(fullPath); err == nil {
			return fullPath, nil
		}
	}
	return "", fmt.Errorf("%s not found in PATH", name)
}

// GetBlenderVersion returns the Blender version string.
func GetBlenderVersion(blenderPath string) (string, error) {
	// Run `blender --version` and parse the output
	// Blender outputs version info to stderr
	cmd := exec.Command(blenderPath, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Blender often exits with non-zero even on --version, so we just log it
		// and try to parse the output anyway
	}

	outputStr := string(output)
	// Parse version from output like "Blender 4.2.1 (hash) ..."
	re := regexp.MustCompile(`Blender\s+(\d+\.\d+\.\d+)`)
	matches := re.FindStringSubmatch(outputStr)
	if len(matches) >= 2 {
		return matches[1], nil
	}

	// Fallback: try alternative pattern
	re2 := regexp.MustCompile(`Blender\s+(\d+\.\d+)`)
	matches2 := re2.FindStringSubmatch(outputStr)
	if len(matches2) >= 2 {
		return matches2[1], nil
	}

	return "unknown", nil
}

// detectBlenderDevices attempts to detect available rendering devices
// DetectBlenderDevices returns available rendering devices.
func DetectBlenderDevices(blenderPath string) ([]string, error) {
	// Run a Python script to detect available devices
	// This is a simplified detection - in production, you'd use Blender's Python API
	devices := []string{"CPU"}

	// Try to detect CUDA
	cmd := exec.Command(blenderPath, "-b", "-P", "-", "--")
	cmd.Stdin = strings.NewReader(`
import bpy
import sys

devices = []
try:
    prefs = bpy.context.preferences.addons['cycles'].preferences
    prefs.refresh_devices()
    for device in prefs.devices:
        if device.type == 'CUDA':
            devices.append('CUDA')
        elif device.type == 'OPTIX':
            devices.append('OPTIX')
        elif device.type == 'HIP':
            devices.append('HIP')
        elif device.type == 'METAL':
            devices.append('METAL')
except:
    pass

print(','.join(devices))
`)
	output, err := cmd.CombinedOutput()
	if err == nil {
		outputStr := strings.TrimSpace(string(output))
		if outputStr != "" {
			for _, d := range strings.Split(outputStr, ",") {
				d = strings.TrimSpace(d)
				if d != "" && d != "CPU" {
					devices = append(devices, d)
				}
			}
		}
	}

	return devices, nil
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

func toString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprintf("%v", value)
	}
}

