package execution

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	ffmpegadapter "github.com/VivekRay19/NEURON/examples/adapters/ffmpeg"
)

// FFmpegExecutor implements TaskExecutor for FFmpeg media processing tasks.
type FFmpegExecutor struct {
	mu      sync.RWMutex
	running map[string]context.CancelFunc
}

// NewFFmpegExecutor creates a new FFmpeg executor.
func NewFFmpegExecutor() *FFmpegExecutor {
	return &FFmpegExecutor{
		running: make(map[string]context.CancelFunc),
	}
}

// RuntimeID returns the unique identifier for this executor's runtime.
func (e *FFmpegExecutor) RuntimeID() string {
	return "ffmpeg"
}

// RuntimeVersion returns the version of this executor's runtime.
func (e *FFmpegExecutor) RuntimeVersion() string {
	return "1.0"
}

// Cancel signals the executor to cancel any ongoing execution for the given task.
func (e *FFmpegExecutor) Cancel(taskID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cancel, ok := e.running[taskID]; ok {
		cancel()
		return nil
	}
	return fmt.Errorf("task %s not running", taskID)
}

// SupportedTaskTypes returns the task types this executor can handle.
func (e *FFmpegExecutor) SupportedTaskTypes() []string {
	return []string{
		"ffmpeg_transcode",
		"ffmpeg_video_segment",
		"ffmpeg_audio_process",
		"ffmpeg_probe",
		"ffmpeg_concat",
	}
}

// Execute runs an FFmpeg task and returns the result.
func (e *FFmpegExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var result *TaskExecutionResult
	var err error

	// Determine task type and execute appropriate handler
	switch req.TaskType {
	case "ffmpeg_transcode":
		result, err = e.executeTranscode(ctx, req)
	case "ffmpeg_video_segment":
		result, err = e.executeVideoSegment(ctx, req)
	case "ffmpeg_audio_process":
		result, err = e.executeAudioProcess(ctx, req)
	case "ffmpeg_probe":
		result, err = e.executeProbe(ctx, req)
	case "ffmpeg_concat":
		result, err = e.executeConcat(ctx, req)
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

func (e *FFmpegExecutor) executeTranscode(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload FFmpegTranscodePayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve input file from InputArtifacts (downloaded by worker asset manager)
	inputFile := e.resolveInputFile(req.InputArtifacts, payload.InputFile)
	if inputFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found in artifacts: %s", payload.InputFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve FFmpeg executable
	ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Create temporary output directory for this task
	outputDir, err := os.MkdirTemp("", "ffmpeg-output-*")
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create output directory: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}
	defer os.RemoveAll(outputDir) // Cleanup on completion

	outputFile := filepath.Join(outputDir, payload.OutputFile)

	// Build FFmpeg command
	args := []string{
		"-y", // overwrite output
		"-i", inputFile,
	}

	if payload.VideoCodec != "" {
		args = append(args, "-c:v", payload.VideoCodec)
	}
	if payload.AudioCodec != "" {
		args = append(args, "-c:a", payload.AudioCodec)
	}
	if payload.Resolution != "" {
		args = append(args, "-s", payload.Resolution)
	}
	if payload.Bitrate != "" {
		args = append(args, "-b:v", payload.Bitrate)
	}
	if payload.Framerate != "" {
		args = append(args, "-r", payload.Framerate)
	}
	if payload.PixFmt != "" {
		args = append(args, "-pix_fmt", payload.PixFmt)
	}
	if payload.Preset != "" {
		args = append(args, "-preset", payload.Preset)
	}
	if payload.Tune != "" {
		args = append(args, "-tune", payload.Tune)
	}
	if payload.Profile != "" {
		args = append(args, "-profile:v", payload.Profile)
	}
	if payload.Level != "" {
		args = append(args, "-level", payload.Level)
	}

	args = append(args, outputFile)

	// Execute FFmpeg
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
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

	// Get output file info
	info, _ := os.Stat(outputFile)

	// Get actual duration using ffprobe
	duration := e.getMediaDuration(ffmpegPath, outputFile)

	result := FFmpegTranscodeResult{
		OutputFile: outputFile, // Worker-local path, will be uploaded via asset manager
		Duration:   duration,
		SizeBytes:  info.Size(),
		VideoCodec: payload.VideoCodec,
		AudioCodec: payload.AudioCodec,
		Resolution: payload.Resolution,
		Bitrate:    payload.Bitrate,
		Framerate:  payload.Framerate,
		Container:  filepath.Ext(payload.OutputFile)[1:], // remove leading dot
	}
	resultBytes, _ := json.Marshal(result)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": outputFile},
	}, nil
}

func (e *FFmpegExecutor) executeVideoSegment(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload FFmpegSegmentPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve input file from InputArtifacts
	inputFile := e.resolveInputFile(req.InputArtifacts, payload.InputFile)
	if inputFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found in artifacts: %s", payload.InputFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve FFmpeg executable
	ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Create temporary output directory for this task
	outputDir, err := os.MkdirTemp("", "ffmpeg-segment-*")
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create output directory: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}
	defer os.RemoveAll(outputDir) // Cleanup on completion

	outputFile := filepath.Join(outputDir, payload.OutputFile)

	// Build FFmpeg command for segment extraction
	args := []string{
		"-y",
		"-ss", fmt.Sprintf("%.3f", payload.StartTime),
		"-t", fmt.Sprintf("%.3f", payload.Duration),
		"-i", inputFile,
		"-c:v", payload.VideoCodec,
		"-c:a", payload.AudioCodec,
	}

	if payload.Resolution != "" {
		args = append(args, "-s", payload.Resolution)
	}
	if payload.Bitrate != "" {
		args = append(args, "-b:v", payload.Bitrate)
	}
	if payload.Framerate != "" {
		args = append(args, "-r", payload.Framerate)
	}
	if payload.PixFmt != "" {
		args = append(args, "-pix_fmt", payload.PixFmt)
	}
	if payload.Preset != "" {
		args = append(args, "-preset", payload.Preset)
	}

	args = append(args, outputFile)

	// Execute FFmpeg
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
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

	info, _ := os.Stat(outputFile)

	result := FFmpegSegmentResult{
		SegmentIndex: payload.SegmentIndex,
		OutputFile:   outputFile, // Worker-local path, will be uploaded via asset manager
		StartTime:    payload.StartTime,
		EndTime:      payload.EndTime,
		Duration:     payload.Duration,
		SizeBytes:    info.Size(),
	}
	resultBytes, _ := json.Marshal(result)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": outputFile},
	}, nil
}

func (e *FFmpegExecutor) executeAudioProcess(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload FFmpegAudioPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve input file from InputArtifacts
	inputFile := e.resolveInputFile(req.InputArtifacts, payload.InputFile)
	if inputFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found in artifacts: %s", payload.InputFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve FFmpeg executable
	ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Create temporary output directory for this task
	outputDir, err := os.MkdirTemp("", "ffmpeg-audio-*")
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create output directory: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}
	defer os.RemoveAll(outputDir) // Cleanup on completion

	outputFile := filepath.Join(outputDir, payload.OutputFile)

	// Build FFmpeg command
	args := []string{
		"-y",
		"-i", inputFile,
		"-c:a", payload.AudioCodec,
	}

	if payload.Bitrate != "" {
		args = append(args, "-b:a", payload.Bitrate)
	}
	if payload.SampleRate != "" {
		args = append(args, "-ar", payload.SampleRate)
	}
	if payload.Channels != "" {
		args = append(args, "-ac", payload.Channels)
	}
	if payload.Volume != "" {
		args = append(args, "-filter:a", "volume="+payload.Volume)
	}
	if payload.Filters != "" {
		args = append(args, "-af", payload.Filters)
	}

	args = append(args, outputFile)

	// Execute FFmpeg
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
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

	info, _ := os.Stat(outputFile)

	result := FFmpegAudioResult{
		OutputFile: outputFile, // Worker-local path, will be uploaded via asset manager
		Duration:   0,
		SizeBytes:  info.Size(),
		AudioCodec: payload.AudioCodec,
		Bitrate:    payload.Bitrate,
		SampleRate: payload.SampleRate,
		Channels:   payload.Channels,
	}
	resultBytes, _ := json.Marshal(result)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": outputFile},
	}, nil
}

func (e *FFmpegExecutor) executeProbe(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload FFmpegProbePayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve input file from InputArtifacts
	inputFile := e.resolveInputFile(req.InputArtifacts, payload.InputFile)
	if inputFile == "" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found in artifacts: %s", payload.InputFile),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve FFprobe executable
	ffprobePath, err := ffmpegadapter.FindFFprobeExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffprobe executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Run ffprobe
	cmd := exec.CommandContext(ctx, ffprobePath, "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", inputFile)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffprobe failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	var probeResult FFmpegProbeResult
	if err := json.Unmarshal([]byte(stdout), &probeResult); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse ffprobe output: %v", err),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	resultBytes, _ := json.Marshal(probeResult)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{},
	}, nil
}

func (e *FFmpegExecutor) executeConcat(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	var payload FFmpegConcatPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Resolve FFmpeg executable
	ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg executable not found: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Create temporary directory for this task
	tempDir, err := os.MkdirTemp("", "ffmpeg-concat-*")
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create temp directory: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}
	defer os.RemoveAll(tempDir)

	// Download all segment artifacts
	segmentFiles := make([]string, len(payload.SegmentArtifactIDs))
	for i, artifactID := range payload.SegmentArtifactIDs {
		// Find the artifact in InputArtifacts
		var found bool
		for name, path := range req.InputArtifacts {
			// Match by artifact ID or name
			if name == artifactID || strings.HasSuffix(name, artifactID) || filepath.Base(path) == artifactID {
				segmentFiles[i] = path
				found = true
				break
			}
		}
		if !found {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusFailed,
				Error:           fmt.Sprintf("segment artifact not found: %s", artifactID),
				ExecutionTimeMs: 0,
			}, nil
		}
	}

	// Create concat file list for FFmpeg
	concatFile := filepath.Join(tempDir, "concat_list.txt")
	concatContent := ""
	for _, segFile := range segmentFiles {
		concatContent += fmt.Sprintf("file '%s'\n", segFile)
	}
	if err := os.WriteFile(concatFile, []byte(concatContent), 0644); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to write concat file: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	outputFile := filepath.Join(tempDir, payload.OutputFile)

	// Build FFmpeg concat command
	args := []string{
		"-y",
		"-f", "concat",
		"-safe", "0",
		"-i", concatFile,
		"-c:v", payload.VideoCodec,
		"-c:a", payload.AudioCodec,
	}

	if payload.Preset != "" {
		args = append(args, "-preset", payload.Preset)
	}

	args = append(args, outputFile)

	// Execute FFmpeg
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg concat failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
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

	// Get output file info
	info, _ := os.Stat(outputFile)

	// Get actual duration using ffprobe
	duration := e.getMediaDuration(ffmpegPath, outputFile)

	result := FFmpegConcatResult{
		OutputFile: outputFile,
		Duration:   duration,
		SizeBytes:  info.Size(),
		VideoCodec: payload.VideoCodec,
		AudioCodec: payload.AudioCodec,
		Container:  payload.Container,
	}
	resultBytes, _ := json.Marshal(result)

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
		OutputArtifacts: map[string]string{"output_file": outputFile},
	}, nil
}

// Payload and Result Types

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

// runCommandWithOutput executes a command and returns stdout, stderr, and error.
func runCommandWithOutput(cmd *exec.Cmd) (string, string, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", "", fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", "", fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", "", fmt.Errorf("start: %w", err)
	}

	stdoutBytes, _ := io.ReadAll(stdout)
	stderrBytes, _ := io.ReadAll(stderr)

	err = cmd.Wait()

	return string(stdoutBytes), string(stderrBytes), err
}

// resolveInputFile finds the input file from the downloaded artifacts.
func (e *FFmpegExecutor) resolveInputFile(inputArtifacts map[string]string, filename string) string {
	if inputArtifacts == nil {
		return ""
	}
	// Try exact filename match first
	if path, ok := inputArtifacts[filename]; ok {
		return path
	}
	// Try basename match
	base := filepath.Base(filename)
	if path, ok := inputArtifacts[base]; ok {
		return path
	}
	// Try any artifact that ends with the filename
	for name, path := range inputArtifacts {
		if strings.HasSuffix(name, filename) || strings.HasSuffix(name, base) {
			return path
		}
	}
	// Return first artifact if only one
	if len(inputArtifacts) == 1 {
		for _, path := range inputArtifacts {
			return path
		}
	}
	return ""
}

// getMediaDuration uses ffprobe to get the duration of a media file.
func (e *FFmpegExecutor) getMediaDuration(ffmpegPath, mediaFile string) float64 {
	// Try to find ffprobe in the same directory as ffmpeg
	ffprobePath := strings.Replace(ffmpegPath, "ffmpeg", "ffprobe", 1)
	if runtime.GOOS == "windows" {
		ffprobePath = strings.Replace(ffprobePath, ".exe", ".exe", 1)
	}

	cmd := exec.Command(ffprobePath, "-v", "quiet", "-print_format", "json", "-show_format", mediaFile)
	stdout, _, err := runCommandWithOutput(cmd)
	if err != nil {
		// Try with ffprobe in PATH
		cmd = exec.Command("ffprobe", "-v", "quiet", "-print_format", "json", "-show_format", mediaFile)
		stdout, _, err = runCommandWithOutput(cmd)
		if err != nil {
			return 0
		}
	}

	var probeResult FFmpegProbeResult
	if err := json.Unmarshal([]byte(stdout), &probeResult); err != nil {
		return 0
	}

	return probeResult.Format.Duration
}

