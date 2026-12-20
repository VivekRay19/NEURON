package ffmpeg

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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

// FFmpegAdapter implements the ApplicationAdapter interface for FFmpeg media processing.
type FFmpegAdapter struct {
	adapter.BaseAdapter
	mu       sync.RWMutex
	registry *adapter.AdapterRegistry
}

// NewFFmpegAdapter creates a new FFmpeg adapter.
func NewFFmpegAdapter(registry *adapter.AdapterRegistry) *FFmpegAdapter {
	return &FFmpegAdapter{
		registry: registry,
	}
}

// NewAdapter creates an adapter not bound to a registry. Register it with
// AdapterRegistry.Register before submitting workloads.
func NewAdapter() *FFmpegAdapter {
	return NewFFmpegAdapter(nil)
}

// Manifest returns the adapter manifest.
func (a *FFmpegAdapter) Manifest() adapter.AdapterManifest {
	return Manifest()
}

// OptionalCapabilities returns the optional capabilities this adapter supports.
func (a *FFmpegAdapter) OptionalCapabilities() []adapter.AdapterCapability {
	return []adapter.AdapterCapability{
		adapter.CapabilityDiscovery,
		adapter.CapabilityAggregation,
	}
}

// Discover discovers available FFmpeg workloads (media files).
func (a *FFmpegAdapter) Discover(ctx context.Context, scope adapter.ApplicationScope) ([]adapter.DiscoveredWorkload, error) {
	// Look for FFmpeg executable
	ffmpegPath, err := FindFFmpegExecutable()
	if err != nil {
		// FFmpeg not found, return empty discovery
		return []adapter.DiscoveredWorkload{}, nil
	}

	ffprobePath, _ := FindFFprobeExecutable()
	version, _ := GetFFmpegVersion(ffmpegPath)
	ffprobeVersion, _ := GetFFprobeVersion(ffprobePath)

	// Get available encoders/decoders/filters
	encoders, _ := GetAvailableEncoders(ffmpegPath)
	decoders, _ := GetAvailableDecoders(ffmpegPath)
	filters, _ := GetAvailableFilters(ffmpegPath)
	hwAccel, _ := GetHardwareAcceleration(ffmpegPath)

	return []adapter.DiscoveredWorkload{
		{
			WorkloadID:        "ffmpeg-transcode",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "ffmpeg_transcode",
			Description:       "FFmpeg video/audio transcoding",
			EstimatedTasks:    0,
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          2 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"ffmpeg_path":        ffmpegPath,
				"ffmpeg_version":     version,
				"ffprobe_path":       ffprobePath,
				"ffprobe_version":    ffprobeVersion,
				"available_encoders": encoders,
				"available_decoders": decoders,
				"available_filters":  filters,
				"hw_acceleration":    hwAccel,
			},
			Metadata: adapter.Metadata{
				"description":     "FFmpeg video/audio transcoding and processing",
				"ffmpeg_path":     ffmpegPath,
				"ffmpeg_version":  version,
				"ffprobe_path":    ffprobePath,
				"ffprobe_version": ffprobeVersion,
			},
		},
		{
			WorkloadID:        "ffmpeg-video-segment",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "ffmpeg_video_segment",
			Description:       "FFmpeg video segment processing (distributed)",
			EstimatedTasks:    0,
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          2 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"ffmpeg_path":     ffmpegPath,
				"ffmpeg_version":  version,
				"ffprobe_path":    ffprobePath,
				"ffprobe_version": ffprobeVersion,
			},
			Metadata: adapter.Metadata{
				"description": "Distributed video segment processing using FFmpeg",
			},
		},
		{
			WorkloadID:        "ffmpeg-audio-process",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "ffmpeg_audio_process",
			Description:       "FFmpeg audio processing",
			EstimatedTasks:    0,
			EstimatedDuration: 0,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             1,
				MemoryBytes:          1 * 1024 * 1024 * 1024,
				PreferredCPUCores:    2,
				PreferredMemoryBytes: 2 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"ffmpeg_path":    ffmpegPath,
				"ffmpeg_version": version,
			},
			Metadata: adapter.Metadata{
				"description": "FFmpeg audio processing (encoding, filtering, mixing)",
			},
		},
		{
			WorkloadID:        "ffmpeg-probe",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "ffmpeg_probe",
			Description:       "FFprobe media inspection",
			EstimatedTasks:    1,
			EstimatedDuration: 30,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             1,
				MemoryBytes:          512 * 1024 * 1024,
				PreferredCPUCores:    1,
				PreferredMemoryBytes: 1 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"ffprobe_path":    ffprobePath,
				"ffprobe_version": ffprobeVersion,
			},
			Metadata: adapter.Metadata{
				"description": "FFprobe media inspection and metadata extraction",
			},
		},
		{
			WorkloadID:        "ffmpeg-concat",
			AdapterID:         a.Manifest().ID,
			WorkloadType:      "ffmpeg_concat",
			Description:       "FFmpeg video concatenation (assemble segments into final video)",
			EstimatedTasks:    1,
			EstimatedDuration: 60,
			ResourceEstimate: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          2 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			},
			Configuration: map[string]any{
				"ffmpeg_path":     ffmpegPath,
				"ffmpeg_version":  version,
				"ffprobe_path":    ffprobePath,
				"ffprobe_version": ffprobeVersion,
			},
			Metadata: adapter.Metadata{
				"description": "FFmpeg video concatenation to assemble distributed segments into final video",
			},
		},
	}, nil
}

// Plan creates an execution plan for FFmpeg workloads.
func (a *FFmpegAdapter) Plan(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	if err := request.Validate(); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("invalid request: %w", err)
	}

	switch request.WorkloadType {
	case "ffmpeg_transcode":
		return a.planTranscode(ctx, request)
	case "ffmpeg_video_segment":
		return a.planVideoSegment(ctx, request)
	case "ffmpeg_audio_process":
		return a.planAudioProcess(ctx, request)
	case "ffmpeg_probe":
		return a.planProbe(ctx, request)
	case "ffmpeg_concat":
		return a.planConcat(ctx, request)
	default:
		return adapter.WorkloadPlan{}, fmt.Errorf("unsupported workload type: %s", request.WorkloadType)
	}
}

// planTranscode creates a plan for video/audio transcoding.
func (a *FFmpegAdapter) planTranscode(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Extract configuration
	ffmpegPath, _ := request.Config["ffmpeg_path"].(string)
	if ffmpegPath == "" {
		ffmpegPath, _ = FindFFmpegExecutable()
		if ffmpegPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("ffmpeg executable not found")
		}
	}

	inputFile, _ := request.Config["input_file"].(string)
	if inputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_file is required")
	}

	outputFile, _ := request.Config["output_file"].(string)
	if outputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("output_file is required")
	}

	// Validate input file exists
	if _, err := os.Stat(inputFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("input file not found: %s", inputFile)
	}

	// Extract encoding parameters
	videoCodec, _ := request.Config["video_codec"].(string)
	if videoCodec == "" {
		videoCodec = "libx264"
	}
	audioCodec, _ := request.Config["audio_codec"].(string)
	if audioCodec == "" {
		audioCodec = "aac"
	}
	resolution, _ := request.Config["resolution"].(string)
	bitrate, _ := request.Config["bitrate"].(string)
	framerate, _ := request.Config["framerate"].(string)
	pixFmt, _ := request.Config["pix_fmt"].(string)
	container, _ := request.Config["container"].(string)
	quality, _ := request.Config["quality"].(string)
	preset, _ := request.Config["preset"].(string)
	tune, _ := request.Config["tune"].(string)
	profile, _ := request.Config["profile"].(string)
	level, _ := request.Config["level"].(string)

	// Create payload for the task - use only filename for input, output will be worker-local
	inputFileName := filepath.Base(inputFile)
	outputFileName := filepath.Base(outputFile)
	payload := FFmpegTranscodePayload{
		InputFile:  inputFileName,  // Just filename, resolved via InputArtifacts
		OutputFile: outputFileName, // Just filename, worker writes to temp dir
		VideoCodec: videoCodec,
		AudioCodec: audioCodec,
		Resolution: resolution,
		Bitrate:    bitrate,
		Framerate:  framerate,
		PixFmt:     pixFmt,
		Container:  container,
		Quality:    quality,
		Preset:     preset,
		Tune:       tune,
		Profile:    profile,
		Level:      level,
	}
	payloadBytes, _ := json.Marshal(payload)

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "ffmpeg_transcode",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"ffmpeg_path": ffmpegPath,
				"input_file":  inputFileName,
				"output_file": outputFileName,
				"video_codec": videoCodec,
				"audio_codec": audioCodec,
				"resolution":  resolution,
				"bitrate":     bitrate,
				"framerate":   framerate,
				"pix_fmt":     pixFmt,
				"container":   container,
				"quality":     quality,
				"preset":      preset,
				"tune":        tune,
				"profile":     profile,
				"level":       level,
			},
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:   fmt.Sprintf("%s-transcode", request.WorkloadID),
				TaskType: "ffmpeg_transcode",
				Payload:  payloadBytes,
				ResourceNeeds: adapter.ResourceRequirements{
					CPUCores:             2,
					MemoryBytes:          2 * 1024 * 1024 * 1024,
					PreferredCPUCores:    4,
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
				Name:      inputFileName,
				Path:      inputFile, // Full path for asset cache resolution
				SHA256:    "",        // Will be computed by asset cache
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"output_file", "duration", "size_bytes"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "single",
				Format: "media",
			},
		},
		AggregationStrategy: "single",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"ffmpeg_transcode"},
			RequiredCapabilities: []string{"ffmpeg_transcode"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planVideoSegment creates a plan for distributed video segment processing.
func (a *FFmpegAdapter) planVideoSegment(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Extract configuration
	ffmpegPath, _ := request.Config["ffmpeg_path"].(string)
	if ffmpegPath == "" {
		ffmpegPath, _ = FindFFmpegExecutable()
		if ffmpegPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("ffmpeg executable not found")
		}
	}

	ffprobePath, _ := request.Config["ffprobe_path"].(string)
	if ffprobePath == "" {
		ffprobePath, _ = FindFFprobeExecutable()
	}

	inputFile, _ := request.Config["input_file"].(string)
	if inputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_file is required")
	}

	// Validate input file exists
	if _, err := os.Stat(inputFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("input file not found: %s", inputFile)
	}

	// Get media info using ffprobe
	mediaInfo, err := probeMediaInfo(ffprobePath, inputFile)
	if err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("failed to probe media: %w", err)
	}

	// Validate media duration
	if mediaInfo.Format.Duration <= 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("could not determine media duration")
	}

	// Extract segment configuration
	segmentDuration := toFloat(request.Config["segment_duration"], 60.0) // seconds
	if segmentDuration <= 0 {
		segmentDuration = 60.0
	}
	segmentOverlap := toFloat(request.Config["segment_overlap"], 0.0)
	if segmentOverlap < 0 {
		segmentOverlap = 0
	}
	videoCodec, _ := request.Config["video_codec"].(string)
	if videoCodec == "" {
		videoCodec = "libx264"
	}
	audioCodec, _ := request.Config["audio_codec"].(string)
	if audioCodec == "" {
		audioCodec = "aac"
	}
	resolution, _ := request.Config["resolution"].(string)
	bitrate, _ := request.Config["bitrate"].(string)
	framerate, _ := request.Config["framerate"].(string)
	pixFmt, _ := request.Config["pix_fmt"].(string)
	container, _ := request.Config["container"].(string)
	quality, _ := request.Config["quality"].(string)
	preset, _ := request.Config["preset"].(string)
	tune, _ := request.Config["tune"].(string)
	profile, _ := request.Config["profile"].(string)
	level, _ := request.Config["level"].(string)

	// Calculate segments - FIXED: use math.Ceil for correct segment count
	duration := mediaInfo.Format.Duration
	numSegments := int(math.Ceil(duration / segmentDuration))
	if numSegments == 0 {
		numSegments = 1
	}

	inputFileName := filepath.Base(inputFile)

	// Create segment tasks
	var tasks []adapter.TaskDefinition
	for i := 0; i < numSegments; i++ {
		startTime := float64(i) * segmentDuration
		endTime := startTime + segmentDuration
		if endTime > duration {
			endTime = duration
		}
		actualDuration := endTime - startTime
		if i > 0 && segmentOverlap > 0 {
			startTime -= segmentOverlap
			if startTime < 0 {
				startTime = 0
			}
			actualDuration = endTime - startTime
		}

		taskID := fmt.Sprintf("%s-segment-%d", request.WorkloadID, i)

		// Output filename - worker will write to temp dir
		outputFileName := fmt.Sprintf("segment_%04d.%s", i, strings.ToLower(container))

		payload := FFmpegSegmentPayload{
			InputFile:    inputFileName,  // Just filename, resolved via InputArtifacts
			OutputFile:   outputFileName, // Just filename, worker writes to temp dir
			SegmentIndex: i,
			StartTime:    startTime,
			EndTime:      endTime,
			Duration:     actualDuration,
			VideoCodec:   videoCodec,
			AudioCodec:   audioCodec,
			Resolution:   resolution,
			Bitrate:      bitrate,
			Framerate:    framerate,
			PixFmt:       pixFmt,
			Container:    container,
			Quality:      quality,
			Preset:       preset,
			Tune:         tune,
			Profile:      profile,
			Level:        level,
		}
		payloadBytes, _ := json.Marshal(payload)

		tasks = append(tasks, adapter.TaskDefinition{
			TaskID:   taskID,
			TaskType: "ffmpeg_video_segment",
			Payload:  payloadBytes,
			ResourceNeeds: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          2 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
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
			Timeout:        30 * time.Minute,
		})
	}

	if len(tasks) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("no segments to process")
	}

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "ffmpeg_video_segment",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"ffmpeg_path":      ffmpegPath,
				"ffprobe_path":     ffprobePath,
				"input_file":       inputFileName,
				"segment_duration": segmentDuration,
				"segment_overlap":  segmentOverlap,
				"video_codec":      videoCodec,
				"audio_codec":      audioCodec,
				"resolution":       resolution,
				"bitrate":          bitrate,
				"framerate":        framerate,
				"pix_fmt":          pixFmt,
				"container":        container,
				"quality":          quality,
				"preset":           preset,
				"tune":             tune,
				"profile":          profile,
				"level":            level,
				"num_segments":     numSegments,
				"total_duration":   duration,
			},
		},
		Tasks: tasks,
		InputDependencies: []adapter.InputDependency{
			{
				Name:      inputFileName,
				Path:      inputFile, // Full path for asset cache resolution
				SHA256:    "",        // Will be computed by asset cache
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    len(tasks),
			RequiredResultFields: []string{"output_file", "segment_index", "duration", "size_bytes", "start_time", "end_time"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "concat",
				Format: "media",
			},
		},
		AggregationStrategy: "concat",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"ffmpeg_video_segment"},
			RequiredCapabilities: []string{"ffmpeg_video_segment"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planAudioProcess creates a plan for audio processing.
func (a *FFmpegAdapter) planAudioProcess(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Extract configuration
	ffmpegPath, _ := request.Config["ffmpeg_path"].(string)
	if ffmpegPath == "" {
		ffmpegPath, _ = FindFFmpegExecutable()
		if ffmpegPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("ffmpeg executable not found")
		}
	}

	inputFile, _ := request.Config["input_file"].(string)
	if inputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_file is required")
	}

	outputFile, _ := request.Config["output_file"].(string)
	if outputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("output_file is required")
	}

	// Validate input file exists
	if _, err := os.Stat(inputFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("input file not found: %s", inputFile)
	}

	// Extract audio processing parameters
	audioCodec, _ := request.Config["audio_codec"].(string)
	if audioCodec == "" {
		audioCodec = "aac"
	}
	bitrate, _ := request.Config["bitrate"].(string)
	sampleRate, _ := request.Config["sample_rate"].(string)
	channels, _ := request.Config["channels"].(string)
	volume, _ := request.Config["volume"].(string)
	filters, _ := request.Config["filters"].(string)
	container, _ := request.Config["container"].(string)

	inputFileName := filepath.Base(inputFile)
	outputFileName := filepath.Base(outputFile)

	// Create payload - use only filenames, resolved via InputArtifacts
	payload := FFmpegAudioPayload{
		InputFile:  inputFileName,
		OutputFile: outputFileName,
		AudioCodec: audioCodec,
		Bitrate:    bitrate,
		SampleRate: sampleRate,
		Channels:   channels,
		Volume:     volume,
		Filters:    filters,
		Container:  container,
	}
	payloadBytes, _ := json.Marshal(payload)

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "ffmpeg_audio_process",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"ffmpeg_path": ffmpegPath,
				"input_file":  inputFileName,
				"output_file": outputFileName,
				"audio_codec": audioCodec,
				"bitrate":     bitrate,
				"sample_rate": sampleRate,
				"channels":    channels,
				"volume":      volume,
				"filters":     filters,
				"container":   container,
			},
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:   fmt.Sprintf("%s-audio", request.WorkloadID),
				TaskType: "ffmpeg_audio_process",
				Payload:  payloadBytes,
				ResourceNeeds: adapter.ResourceRequirements{
					CPUCores:             1,
					MemoryBytes:          1 * 1024 * 1024 * 1024,
					PreferredCPUCores:    2,
					PreferredMemoryBytes: 2 * 1024 * 1024 * 1024,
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
			},
		},
		InputDependencies: []adapter.InputDependency{
			{
				Name:      inputFileName,
				Path:      inputFile, // Full path for asset cache resolution
				SHA256:    "",
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"output_file", "duration", "size_bytes"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "single",
				Format: "media",
			},
		},
		AggregationStrategy: "single",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"ffmpeg_audio_process"},
			RequiredCapabilities: []string{"ffmpeg_audio_process"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planProbe creates a plan for media inspection.
func (a *FFmpegAdapter) planProbe(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	ffprobePath, _ := request.Config["ffprobe_path"].(string)
	if ffprobePath == "" {
		ffprobePath, _ = FindFFprobeExecutable()
		if ffprobePath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("ffprobe executable not found")
		}
	}

	inputFile, _ := request.Config["input_file"].(string)
	if inputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("input_file is required")
	}

	if _, err := os.Stat(inputFile); err != nil {
		return adapter.WorkloadPlan{}, fmt.Errorf("input file not found: %s", inputFile)
	}

	inputFileName := filepath.Base(inputFile)

	payload := FFmpegProbePayload{
		InputFile: inputFileName, // Just filename, resolved via InputArtifacts
	}
	payloadBytes, _ := json.Marshal(payload)

	taskID := fmt.Sprintf("%s-probe", request.WorkloadID)

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "ffmpeg_probe",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"ffprobe_path": ffprobePath,
				"input_file":   inputFileName,
			},
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:   taskID,
				TaskType: "ffmpeg_probe",
				Payload:  payloadBytes,
				ResourceNeeds: adapter.ResourceRequirements{
					CPUCores:             1,
					MemoryBytes:          512 * 1024 * 1024,
					PreferredCPUCores:    1,
					PreferredMemoryBytes: 1 * 1024 * 1024 * 1024,
				},
				Dependencies: nil,
				RetryPolicy: adapter.RetryPolicy{
					MaxRetries:        1,
					BackoffBase:       time.Second,
					BackoffMax:        10 * time.Second,
					BackoffMultiplier: 2.0,
				},
				Checkpointable: false,
				Timeout:        30 * time.Second,
			},
		},
		InputDependencies: []adapter.InputDependency{
			{
				Name:      inputFileName,
				Path:      inputFile, // Full path for asset cache resolution
				SHA256:    "",
				SizeBytes: 0,
				Required:  true,
			},
		},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"media_info"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "single",
				Format: "json",
			},
		},
		AggregationStrategy: "single",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"ffmpeg_probe"},
			RequiredCapabilities: []string{"ffmpeg_probe"},
		},
		CheckpointPolicy: adapter.CheckpointPolicy{
			Enabled: false,
		},
		ExecutionConstraints: request.ExecutionConstraints,
		CreatedAt:            time.Now(),
	}

	return plan, nil
}

// planConcat creates a plan for video concatenation.
func (a *FFmpegAdapter) planConcat(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Extract configuration
	ffmpegPath, _ := request.Config["ffmpeg_path"].(string)
	if ffmpegPath == "" {
		ffmpegPath, _ = FindFFmpegExecutable()
		if ffmpegPath == "" {
			return adapter.WorkloadPlan{}, fmt.Errorf("ffmpeg executable not found")
		}
	}

	// Input segment artifact IDs (from previous segment workload)
	segmentArtifactIDs, _ := request.Config["segment_artifact_ids"].([]any)
	if len(segmentArtifactIDs) == 0 {
		return adapter.WorkloadPlan{}, fmt.Errorf("segment_artifact_ids is required for concat")
	}

	outputFile, _ := request.Config["output_file"].(string)
	if outputFile == "" {
		return adapter.WorkloadPlan{}, fmt.Errorf("output_file is required")
	}

	videoCodec, _ := request.Config["video_codec"].(string)
	if videoCodec == "" {
		videoCodec = "libx264"
	}
	audioCodec, _ := request.Config["audio_codec"].(string)
	if audioCodec == "" {
		audioCodec = "aac"
	}
	container, _ := request.Config["container"].(string)
	preset, _ := request.Config["preset"].(string)

	outputFileName := filepath.Base(outputFile)

	// Create payload for the concat task
	payload := FFmpegConcatPayload{
		SegmentArtifactIDs: make([]string, len(segmentArtifactIDs)),
		OutputFile:         outputFileName,
		VideoCodec:         videoCodec,
		AudioCodec:         audioCodec,
		Container:          container,
		Preset:             preset,
	}
	for i, id := range segmentArtifactIDs {
		if s, ok := id.(string); ok {
			payload.SegmentArtifactIDs[i] = s
		}
	}
	payloadBytes, _ := json.Marshal(payload)

	plan := adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.Manifest().ID,
		AdapterVersion: a.Manifest().Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "ffmpeg_concat",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
			Config: map[string]any{
				"ffmpeg_path":           ffmpegPath,
				"segment_artifact_ids":  segmentArtifactIDs,
				"output_file":           outputFileName,
				"video_codec":           videoCodec,
				"audio_codec":           audioCodec,
				"container":             container,
				"preset":                preset,
			},
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:   fmt.Sprintf("%s-concat", request.WorkloadID),
				TaskType: "ffmpeg_concat",
				Payload:  payloadBytes,
				ResourceNeeds: adapter.ResourceRequirements{
					CPUCores:             2,
					MemoryBytes:          2 * 1024 * 1024 * 1024,
					PreferredCPUCores:    4,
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
				Timeout:        30 * time.Minute,
			},
		},
		// InputDependencies will be populated from segment_artifact_ids by the workload runtime
		InputDependencies: []adapter.InputDependency{},
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"output_file", "duration", "size_bytes"},
			AggregationOutput: adapter.AggregationOutput{
				Type:   "single",
				Format: "media",
			},
		},
		AggregationStrategy: "single",
		CompatibilityRequirements: adapter.CompatibilityRequirements{
			RequiredTaskTypes:    []string{"ffmpeg_concat"},
			RequiredCapabilities: []string{"ffmpeg_concat"},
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
func (a *FFmpegAdapter) Validate(ctx context.Context, plan adapter.WorkloadPlan) error {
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
		validTypes := map[string]bool{
			"ffmpeg_transcode":     true,
			"ffmpeg_video_segment": true,
			"ffmpeg_audio_process": true,
			"ffmpeg_probe":         true,
			"ffmpeg_concat":        true,
		}
		if !validTypes[task.TaskType] {
			return fmt.Errorf("task %d: unsupported task type %s", i, task.TaskType)
		}
	}
	return nil
}

// AggregateResults aggregates task results into a final application result.
func (a *FFmpegAdapter) AggregateResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	switch plan.WorkloadType {
	case "ffmpeg_video_segment":
		return a.aggregateVideoSegments(ctx, plan, results)
	case "ffmpeg_transcode":
		return a.aggregateTranscode(ctx, plan, results)
	case "ffmpeg_audio_process":
		return a.aggregateAudio(ctx, plan, results)
	case "ffmpeg_probe":
		return a.aggregateProbe(ctx, plan, results)
	case "ffmpeg_concat":
		return a.aggregateConcat(ctx, plan, results)
	default:
		return adapter.ApplicationResult{}, fmt.Errorf("unsupported workload type for aggregation: %s", plan.WorkloadType)
	}
}

// aggregateVideoSegments aggregates video segment results into a final video.
func (a *FFmpegAdapter) aggregateVideoSegments(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	var (
		completedSegments []map[string]any
		totalDuration     float64
		totalSize         int64
		completed         int
		failed            int
	)

	for _, result := range results {
		if result.Status != adapter.TaskResultStatusCompleted {
			failed++
			continue
		}

		var segResult FFmpegSegmentResult
		if err := json.Unmarshal(result.Result, &segResult); err != nil {
			continue
		}

		completedSegments = append(completedSegments, map[string]any{
			"segment_index": segResult.SegmentIndex,
			"output_file":   segResult.OutputFile,
			"start_time":    segResult.StartTime,
			"end_time":      segResult.EndTime,
			"duration":      segResult.Duration,
			"size_bytes":    segResult.SizeBytes,
		})
		totalDuration += segResult.Duration
		totalSize += segResult.SizeBytes
		completed++
	}

	status := adapter.ApplicationResultStatusCompleted
	if completed == 0 && failed > 0 {
		status = adapter.ApplicationResultStatusFailed
	} else if failed > 0 {
		status = adapter.ApplicationResultStatusPartial
	}

	aggOutput := FFmpegAggregatedOutput{
		TotalSegments:     len(plan.Tasks),
		CompletedSegments: completed,
		FailedSegments:    failed,
		TotalDuration:     totalDuration,
		TotalSizeBytes:    totalSize,
		Segments:          completedSegments,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "concat",
			Format: "media",
		},
		CompletedAt: time.Now(),
		Statistics: adapter.WorkloadStatistics{
			TotalTasks:       len(plan.Tasks),
			CompletedTasks:   completed,
			FailedTasks:      failed,
			TotalDuration:    0,
			TotalComputeTime: time.Duration(0),
			DataTransferred:  0,
		},
	}, nil
}

// aggregateTranscode aggregates transcode results.
func (a *FFmpegAdapter) aggregateTranscode(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if len(results) == 0 {
		return adapter.ApplicationResult{}, fmt.Errorf("no results to aggregate")
	}

	result := results[0]
	status := adapter.ApplicationResultStatusCompleted
	if result.Status != adapter.TaskResultStatusCompleted {
		status = adapter.ApplicationResultStatusFailed
	}

	var transcodeResult FFmpegTranscodeResult
	if result.Status == adapter.TaskResultStatusCompleted {
		json.Unmarshal(result.Result, &transcodeResult)
	}

	aggOutput := FFmpegTranscodeAggregatedOutput{
		OutputFile:   transcodeResult.OutputFile,
		Duration:     transcodeResult.Duration,
		SizeBytes:    transcodeResult.SizeBytes,
		VideoCodec:   transcodeResult.VideoCodec,
		AudioCodec:   transcodeResult.AudioCodec,
		Resolution:   transcodeResult.Resolution,
		Bitrate:      transcodeResult.Bitrate,
		Framerate:    transcodeResult.Framerate,
		Container:    transcodeResult.Container,
		RenderTimeMs: result.ExecutionTimeMs,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "single",
			Format: "media",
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

// aggregateAudio aggregates audio processing results.
func (a *FFmpegAdapter) aggregateAudio(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if len(results) == 0 {
		return adapter.ApplicationResult{}, fmt.Errorf("no results to aggregate")
	}

	result := results[0]
	status := adapter.ApplicationResultStatusCompleted
	if result.Status != adapter.TaskResultStatusCompleted {
		status = adapter.ApplicationResultStatusFailed
	}

	var audioResult FFmpegAudioResult
	if result.Status == adapter.TaskResultStatusCompleted {
		json.Unmarshal(result.Result, &audioResult)
	}

	aggOutput := FFmpegAudioAggregatedOutput{
		OutputFile:   audioResult.OutputFile,
		Duration:     audioResult.Duration,
		SizeBytes:    audioResult.SizeBytes,
		AudioCodec:   audioResult.AudioCodec,
		Bitrate:      audioResult.Bitrate,
		SampleRate:   audioResult.SampleRate,
		Channels:     audioResult.Channels,
		RenderTimeMs: result.ExecutionTimeMs,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "single",
			Format: "media",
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

// aggregateProbe aggregates probe results.
func (a *FFmpegAdapter) aggregateProbe(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if len(results) == 0 {
		return adapter.ApplicationResult{}, fmt.Errorf("no results to aggregate")
	}

	result := results[0]
	status := adapter.ApplicationResultStatusCompleted
	if result.Status != adapter.TaskResultStatusCompleted {
		status = adapter.ApplicationResultStatusFailed
	}

	var probeResult FFmpegProbeResult
	if result.Status == adapter.TaskResultStatusCompleted {
		json.Unmarshal(result.Result, &probeResult)
	}

	aggOutput := FFmpegProbeAggregatedOutput{
		MediaInfo: probeResult,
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
			TotalComputeTime: time.Duration(results[0].ExecutionTimeMs) * time.Millisecond,
			DataTransferred:  0,
		},
	}, nil
}

// aggregateConcat aggregates concatenation results.
func (a *FFmpegAdapter) aggregateConcat(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if len(results) == 0 {
		return adapter.ApplicationResult{}, fmt.Errorf("no results to aggregate")
	}

	result := results[0]
	status := adapter.ApplicationResultStatusCompleted
	if result.Status != adapter.TaskResultStatusCompleted {
		status = adapter.ApplicationResultStatusFailed
	}

	var concatResult FFmpegConcatResult
	if result.Status == adapter.TaskResultStatusCompleted {
		json.Unmarshal(result.Result, &concatResult)
	}

	aggOutput := FFmpegConcatAggregatedOutput{
		OutputFile:   concatResult.OutputFile,
		Duration:     concatResult.Duration,
		SizeBytes:    concatResult.SizeBytes,
		VideoCodec:   concatResult.VideoCodec,
		AudioCodec:   concatResult.AudioCodec,
		Container:    concatResult.Container,
		RenderTimeMs: result.ExecutionTimeMs,
	}

	aggBytes, _ := json.Marshal(aggOutput)

	return adapter.ApplicationResult{
		WorkloadID:       plan.WorkloadID,
		Status:           status,
		Results:          results,
		AggregatedOutput: aggBytes,
		AggregationOutput: adapter.AggregationOutput{
			Type:   "single",
			Format: "media",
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

// OnWorkloadStateChange handles workload state changes.
func (a *FFmpegAdapter) OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState adapter.WorkloadState) error {
	return nil
}

// --- Payload and Result Types ---

// FFmpegTranscodePayload represents the payload for a transcoding task.
type FFmpegTranscodePayload struct {
	InputFile  string `json:"input_file"`
	OutputFile string `json:"output_file"`
	VideoCodec string `json:"video_codec"`
	AudioCodec string `json:"audio_codec"`
	Resolution string `json:"resolution"`
	Bitrate    string `json:"bitrate"`
	Framerate  string `json:"framerate"`
	PixFmt     string `json:"pix_fmt"`
	Container  string `json:"container"`
	Quality    string `json:"quality"`
	Preset     string `json:"preset"`
	Tune       string `json:"tune"`
	Profile    string `json:"profile"`
	Level      string `json:"level"`
}

// FFmpegTranscodeResult represents the result of a transcoding task.
type FFmpegTranscodeResult struct {
	OutputFile string  `json:"output_file"`
	Duration   float64 `json:"duration"`
	SizeBytes  int64   `json:"size_bytes"`
	VideoCodec string  `json:"video_codec"`
	AudioCodec string  `json:"audio_codec"`
	Resolution string  `json:"resolution"`
	Bitrate    string  `json:"bitrate"`
	Framerate  string  `json:"framerate"`
	Container  string  `json:"container"`
}

// FFmpegTranscodeAggregatedOutput represents aggregated transcode output.
type FFmpegTranscodeAggregatedOutput struct {
	OutputFile   string  `json:"output_file"`
	Duration     float64 `json:"duration"`
	SizeBytes    int64   `json:"size_bytes"`
	VideoCodec   string  `json:"video_codec"`
	AudioCodec   string  `json:"audio_codec"`
	Resolution   string  `json:"resolution"`
	Bitrate      string  `json:"bitrate"`
	Framerate    string  `json:"framerate"`
	Container    string  `json:"container"`
	RenderTimeMs int64   `json:"render_time_ms"`
}

// FFmpegSegmentPayload represents the payload for a video segment task.
type FFmpegSegmentPayload struct {
	InputFile    string  `json:"input_file"`
	OutputFile   string  `json:"output_file"`
	SegmentIndex int     `json:"segment_index"`
	StartTime    float64 `json:"start_time"`
	EndTime      float64 `json:"end_time"`
	Duration     float64 `json:"duration"`
	VideoCodec   string  `json:"video_codec"`
	AudioCodec   string  `json:"audio_codec"`
	Resolution   string  `json:"resolution"`
	Bitrate      string  `json:"bitrate"`
	Framerate    string  `json:"framerate"`
	PixFmt       string  `json:"pix_fmt"`
	Container    string  `json:"container"`
	Quality      string  `json:"quality"`
	Preset       string  `json:"preset"`
	Tune         string  `json:"tune"`
	Profile      string  `json:"profile"`
	Level        string  `json:"level"`
}

// FFmpegSegmentResult represents the result of a segment task.
type FFmpegSegmentResult struct {
	SegmentIndex int     `json:"segment_index"`
	OutputFile   string  `json:"output_file"`
	StartTime    float64 `json:"start_time"`
	EndTime      float64 `json:"end_time"`
	Duration     float64 `json:"duration"`
	SizeBytes    int64   `json:"size_bytes"`
}

// FFmpegAggregatedOutput represents aggregated video segment output.
type FFmpegAggregatedOutput struct {
	TotalSegments     int              `json:"total_segments"`
	CompletedSegments int              `json:"completed_segments"`
	FailedSegments    int              `json:"failed_segments"`
	TotalDuration     float64          `json:"total_duration"`
	TotalSizeBytes    int64            `json:"total_size_bytes"`
	Segments          []map[string]any `json:"segments"`
}

// FFmpegAudioPayload represents the payload for an audio processing task.
type FFmpegAudioPayload struct {
	InputFile  string `json:"input_file"`
	OutputFile string `json:"output_file"`
	AudioCodec string `json:"audio_codec"`
	Bitrate    string `json:"bitrate"`
	SampleRate string `json:"sample_rate"`
	Channels   string `json:"channels"`
	Volume     string `json:"volume"`
	Filters    string `json:"filters"`
	Container  string `json:"container"`
}

// FFmpegAudioResult represents the result of an audio processing task.
type FFmpegAudioResult struct {
	OutputFile string  `json:"output_file"`
	Duration   float64 `json:"duration"`
	SizeBytes  int64   `json:"size_bytes"`
	AudioCodec string  `json:"audio_codec"`
	Bitrate    string  `json:"bitrate"`
	SampleRate string  `json:"sample_rate"`
	Channels   string  `json:"channels"`
}

// FFmpegAudioAggregatedOutput represents aggregated audio output.
type FFmpegAudioAggregatedOutput struct {
	OutputFile   string  `json:"output_file"`
	Duration     float64 `json:"duration"`
	SizeBytes    int64   `json:"size_bytes"`
	AudioCodec   string  `json:"audio_codec"`
	Bitrate      string  `json:"bitrate"`
	SampleRate   string  `json:"sample_rate"`
	Channels     string  `json:"channels"`
	RenderTimeMs int64   `json:"render_time_ms"`
}

// FFmpegProbePayload represents the payload for a probe task.
type FFmpegProbePayload struct {
	InputFile string `json:"input_file"`
}

// FFmpegProbeResult represents the result of a probe task.
type FFmpegProbeResult struct {
	Format  FFmpegFormatInfo   `json:"format"`
	Streams []FFmpegStreamInfo `json:"streams"`
}

// FFmpegConcatPayload represents the payload for a video concatenation task.
type FFmpegConcatPayload struct {
	SegmentArtifactIDs []string `json:"segment_artifact_ids"`
	OutputFile         string   `json:"output_file"`
	VideoCodec         string   `json:"video_codec"`
	AudioCodec         string   `json:"audio_codec"`
	Container          string   `json:"container"`
	Preset             string   `json:"preset"`
}

// FFmpegConcatResult represents the result of a concatenation task.
type FFmpegConcatResult struct {
	OutputFile string  `json:"output_file"`
	Duration   float64 `json:"duration"`
	SizeBytes  int64   `json:"size_bytes"`
	VideoCodec string  `json:"video_codec"`
	AudioCodec string  `json:"audio_codec"`
	Container  string  `json:"container"`
}

// FFmpegConcatAggregatedOutput represents aggregated concatenation output.
type FFmpegConcatAggregatedOutput struct {
	OutputFile   string  `json:"output_file"`
	Duration     float64 `json:"duration"`
	SizeBytes    int64   `json:"size_bytes"`
	VideoCodec   string  `json:"video_codec"`
	AudioCodec   string  `json:"audio_codec"`
	Container    string  `json:"container"`
	RenderTimeMs int64   `json:"render_time_ms"`
}

// FFmpegProbeAggregatedOutput represents aggregated probe output.
type FFmpegProbeAggregatedOutput struct {
	MediaInfo FFmpegProbeResult `json:"media_info"`
}

// FFmpegFormatInfo contains format-level information from FFprobe.
type FFmpegFormatInfo struct {
	Filename       string  `json:"filename"`
	FormatName     string  `json:"format_name"`
	FormatLongName string  `json:"format_long_name"`
	Duration       float64 `json:"duration"`
	Size           int64   `json:"size"`
	Bitrate        int64   `json:"bitrate"`
	ProbeScore     int     `json:"probe_score"`
}

// FFmpegStreamInfo contains stream-level information from FFprobe.
type FFmpegStreamInfo struct {
	Index         int               `json:"index"`
	CodecName     string            `json:"codec_name"`
	CodecLongName string            `json:"codec_long_name"`
	CodecType     string            `json:"codec_type"`
	Width         int               `json:"width,omitempty"`
	Height        int               `json:"height,omitempty"`
	PixFmt        string            `json:"pix_fmt,omitempty"`
	FieldOrder    string            `json:"field_order,omitempty"`
	SampleRate    int               `json:"sample_rate,omitempty"`
	Channels      int               `json:"channels,omitempty"`
	ChannelLayout string            `json:"channel_layout,omitempty"`
	BitsPerSample int               `json:"bits_per_sample,omitempty"`
	Bitrate       int64             `json:"bitrate,omitempty"`
	Duration      float64           `json:"duration,omitempty"`
	StartTime     float64           `json:"start_time,omitempty"`
	AvgFrameRate  string            `json:"avg_frame_rate,omitempty"`
	RFrameRate    string            `json:"r_frame_rate,omitempty"`
	TimeBase      string            `json:"time_base,omitempty"`
	StartPts      int64             `json:"start_pts,omitempty"`
	Disposition   map[string]int    `json:"disposition,omitempty"`
	Tags          map[string]string `json:"tags,omitempty"`
}

// --- Utility Functions ---

// FindFFmpegExecutable attempts to find the FFmpeg executable on the system.
func FindFFmpegExecutable() (string, error) {
	var paths []string

	switch runtime.GOOS {
	case "windows":
		paths = []string{
			`C:\Program Files\FFmpeg\bin\ffmpeg.exe`,
			`C:\ffmpeg\bin\ffmpeg.exe`,
			`C:\ffmpeg\ffmpeg.exe`,
			`C:\ffmpeg-6.0-full_build\bin\ffmpeg.exe`,
			`C:\ffmpeg-6.0-essentials_build\bin\ffmpeg.exe`,
			`C:\ffmpeg-5.1-full_build\bin\ffmpeg.exe`,
		}
	case "darwin":
		paths = []string{
			"/usr/local/bin/ffmpeg",
			"/opt/homebrew/bin/ffmpeg",
			"/usr/bin/ffmpeg",
		}
	default: // Linux
		paths = []string{
			"/usr/bin/ffmpeg",
			"/usr/local/bin/ffmpeg",
			"/snap/bin/ffmpeg",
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
	names := []string{"ffmpeg"}
	if runtime.GOOS == "windows" {
		names = append(names, "ffmpeg.exe")
	}
	for _, name := range names {
		if path, err := findInPath(name); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("FFmpeg executable not found")
}

// FindFFprobeExecutable attempts to find the FFprobe executable on the system.
func FindFFprobeExecutable() (string, error) {
	var paths []string

	switch runtime.GOOS {
	case "windows":
		paths = []string{
			`C:\Program Files\FFmpeg\bin\ffprobe.exe`,
			`C:\ffmpeg\bin\ffprobe.exe`,
			`C:\ffmpeg\ffprobe.exe`,
			`C:\ffmpeg-6.0-full_build\bin\ffprobe.exe`,
			`C:\ffmpeg-6.0-essentials_build\bin\ffprobe.exe`,
			`C:\ffmpeg-5.1-full_build\bin\ffprobe.exe`,
		}
	case "darwin":
		paths = []string{
			"/usr/local/bin/ffprobe",
			"/opt/homebrew/bin/ffprobe",
			"/usr/bin/ffprobe",
		}
	default: // Linux
		paths = []string{
			"/usr/bin/ffprobe",
			"/usr/local/bin/ffprobe",
			"/snap/bin/ffprobe",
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
	names := []string{"ffprobe"}
	if runtime.GOOS == "windows" {
		names = append(names, "ffprobe.exe")
	}
	for _, name := range names {
		if path, err := findInPath(name); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("FFprobe executable not found")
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

// GetFFmpegVersion returns the FFmpeg version string.
func GetFFmpegVersion(ffmpegPath string) (string, error) {
	cmd := exec.Command(ffmpegPath, "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// ffmpeg -version often exits with non-zero, parse output anyway
	}

	outputStr := string(output)
	// Parse version from output like "ffmpeg version 6.0 ..."
	re := regexp.MustCompile(`ffmpeg version (\d+\.\d+\.\d+)`)
	matches := re.FindStringSubmatch(outputStr)
	if len(matches) >= 2 {
		return matches[1], nil
	}

	// Fallback: try alternative pattern
	re2 := regexp.MustCompile(`ffmpeg version (\d+\.\d+)`)
	matches2 := re2.FindStringSubmatch(outputStr)
	if len(matches2) >= 2 {
		return matches2[1], nil
	}

	return "unknown", nil
}

// GetFFprobeVersion returns the FFprobe version string.
func GetFFprobeVersion(ffprobePath string) (string, error) {
	cmd := exec.Command(ffprobePath, "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// ffprobe -version often exits with non-zero
	}

	outputStr := string(output)
	re := regexp.MustCompile(`ffprobe version (\d+\.\d+\.\d+)`)
	matches := re.FindStringSubmatch(outputStr)
	if len(matches) >= 2 {
		return matches[1], nil
	}

	re2 := regexp.MustCompile(`ffprobe version (\d+\.\d+)`)
	matches2 := re2.FindStringSubmatch(outputStr)
	if len(matches2) >= 2 {
		return matches2[1], nil
	}

	return "unknown", nil
}

// GetAvailableEncoders returns available FFmpeg encoders.
func GetAvailableEncoders(ffmpegPath string) ([]string, error) {
	cmd := exec.Command(ffmpegPath, "-encoders")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get encoders: %w", err)
	}

	outputStr := string(output)
	var encoders []string
	// Parse encoder list (lines starting with " V" or " A" for video/audio)
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		// Don't trim leading spaces - encoder lines start with " V..." or " A..."
		if strings.HasPrefix(line, " V") || strings.HasPrefix(line, " A") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				encoders = append(encoders, parts[1])
			}
		}
	}
	return encoders, nil
}

// GetAvailableDecoders returns available FFmpeg decoders.
func GetAvailableDecoders(ffmpegPath string) ([]string, error) {
	cmd := exec.Command(ffmpegPath, "-decoders")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get decoders: %w", err)
	}

	outputStr := string(output)
	var decoders []string
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		// Don't trim leading spaces - decoder lines start with " V..." or " A..."
		if strings.HasPrefix(line, " V") || strings.HasPrefix(line, " A") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				decoders = append(decoders, parts[1])
			}
		}
	}
	return decoders, nil
}

// GetAvailableFilters returns available FFmpeg filters.
func GetAvailableFilters(ffmpegPath string) ([]string, error) {
	cmd := exec.Command(ffmpegPath, "-filters")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get filters: %w", err)
	}

	outputStr := string(output)
	var filters []string
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		// Filter lines start with " ..." (two spaces) in the full output
		// Don't trim - check for the prefix first
		if strings.HasPrefix(line, "  ") && len(line) > 2 {
			parts := strings.Fields(line)
			if len(parts) >= 1 {
				filters = append(filters, parts[0])
			}
		}
	}
	return filters, nil
}

// GetHardwareAcceleration returns available FFmpeg hardware acceleration methods.
func GetHardwareAcceleration(ffmpegPath string) ([]string, error) {
	cmd := exec.Command(ffmpegPath, "-hwaccels")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get hwaccels: %w", err)
	}

	outputStr := string(output)
	var hwAccels []string
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "Hardware") {
			hwAccels = append(hwAccels, line)
		}
	}
	return hwAccels, nil
}

// probeMediaInfo uses ffprobe to get media information.
func probeMediaInfo(ffprobePath, inputFile string) (*FFmpegProbeResult, error) {
	cmd := exec.Command(ffprobePath, "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", inputFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	var result FFmpegProbeResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	return &result, nil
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

