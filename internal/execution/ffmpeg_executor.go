package execution

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	ffmpegadapter "github.com/nexus/examples/adapters/ffmpeg"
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
	}
}

// Execute runs an FFmpeg task and returns the result.
func (e *FFmpegExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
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
	default:
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusUnsupported,
			Error:           fmt.Sprintf("unsupported task type: %s", req.TaskType),
			ExecutionTimeMs: 0,
		}, nil
	}

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           err.Error(),
			ExecutionTimeMs: 0,
		}, nil
	}

	return result, nil
}

func (e *FFmpegExecutor) executeTranscode(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	var payload FFmpegTranscodePayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Validate input file exists
	if _, err := os.Stat(payload.InputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found: %s", payload.InputFile),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Resolve FFmpeg executable
	ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg executable not found: %v", err),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Create output directory
	outputDir := filepath.Dir(payload.OutputFile)
	if outputDir != "" {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusFailed,
				Error:           fmt.Sprintf("failed to create output directory: %v", err),
				ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
			}, nil
		}
	}

	// Build FFmpeg command
	args := []string{
		"-y", // overwrite output
		"-i", payload.InputFile,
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

	args = append(args, payload.OutputFile)

	// Execute FFmpeg
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(time.Now()).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Verify output file exists
	if _, err := os.Stat(payload.OutputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("output file not created: %s", payload.OutputFile),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Get output file info
	info, _ := os.Stat(payload.OutputFile)

	result := FFmpegTranscodeResult{
		OutputFile: payload.OutputFile,
		Duration:   0, // Would need ffprobe to get actual duration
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
		TaskID:            req.TaskID,
		Status:            ExecutionStatusSuccess,
		Result:            resultBytes,
		ExecutionTimeMs:   time.Since(time.Now()).Milliseconds(),
		OutputArtifacts:   map[string]string{"output_file": payload.OutputFile},
	}, nil
}

func (e *FFmpegExecutor) executeVideoSegment(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	var payload FFmpegSegmentPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Validate input file exists
	if _, err := os.Stat(payload.InputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found: %s", payload.InputFile),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Resolve FFmpeg executable
	ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg executable not found: %v", err),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Create output directory
	if err := os.MkdirAll(payload.OutputDir, 0755); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create output directory: %v", err),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Build output filename
	outputFile := filepath.Join(payload.OutputDir, fmt.Sprintf("segment_%04d.%s", payload.SegmentIndex, strings.ToLower(payload.Container)))

	// Build FFmpeg command for segment extraction
	args := []string{
		"-y",
		"-ss", fmt.Sprintf("%.3f", payload.StartTime),
		"-t", fmt.Sprintf("%.3f", payload.Duration),
		"-i", payload.InputFile,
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
	executionTimeMs := time.Since(time.Now()).Milliseconds()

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
		OutputFile:   outputFile,
		StartTime:    payload.StartTime,
		EndTime:      payload.EndTime,
		Duration:     payload.Duration,
		SizeBytes:    info.Size(),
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

func (e *FFmpegExecutor) executeAudioProcess(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	var payload FFmpegAudioPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Validate input file exists
	if _, err := os.Stat(payload.InputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found: %s", payload.InputFile),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Resolve FFmpeg executable
	ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg executable not found: %v", err),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Create output directory
	outputDir := filepath.Dir(payload.OutputFile)
	if outputDir != "" {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusFailed,
				Error:           fmt.Sprintf("failed to create output directory: %v", err),
				ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
			}, nil
		}
	}

	// Build FFmpeg command
	args := []string{
		"-y",
		"-i", payload.InputFile,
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

	args = append(args, payload.OutputFile)

	// Execute FFmpeg
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(time.Now()).Milliseconds()

	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffmpeg failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Verify output file exists
	if _, err := os.Stat(payload.OutputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("output file not created: %s", payload.OutputFile),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	info, _ := os.Stat(payload.OutputFile)

	result := FFmpegAudioResult{
		OutputFile:  payload.OutputFile,
		Duration:    0,
		SizeBytes:   info.Size(),
		AudioCodec:  payload.AudioCodec,
		Bitrate:     payload.Bitrate,
		SampleRate:  payload.SampleRate,
		Channels:    payload.Channels,
	}
	resultBytes, _ := json.Marshal(result)

	return &TaskExecutionResult{
		TaskID:            req.TaskID,
		Status:            ExecutionStatusSuccess,
		Result:            resultBytes,
		ExecutionTimeMs:   executionTimeMs,
		OutputArtifacts:   map[string]string{"output_file": payload.OutputFile},
	}, nil
}

func (e *FFmpegExecutor) executeProbe(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	var payload FFmpegProbePayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse payload: %v", err),
			ExecutionTimeMs: 0,
		}, nil
	}

	// Validate input file exists
	if _, err := os.Stat(payload.InputFile); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("input file not found: %s", payload.InputFile),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Resolve FFprobe executable
	ffprobePath, err := ffmpegadapter.FindFFprobeExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("ffprobe executable not found: %v", err),
			ExecutionTimeMs: time.Since(time.Now()).Milliseconds(),
		}, nil
	}

	// Run ffprobe
	cmd := exec.CommandContext(ctx, ffprobePath, "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", payload.InputFile)
	stdout, stderr, err := runCommandWithOutput(cmd)
	executionTimeMs := time.Since(time.Now()).Milliseconds()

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
		TaskID:            req.TaskID,
		Status:            ExecutionStatusSuccess,
		Result:            resultBytes,
		ExecutionTimeMs:   executionTimeMs,
		OutputArtifacts:   map[string]string{},
	}, nil
}

// Payload and Result Types

// FFmpegTranscodePayload represents the payload for a transcoding task.
type FFmpegTranscodePayload struct {
	InputFile   string `json:"input_file"`
	OutputFile  string `json:"output_file"`
	VideoCodec  string `json:"video_codec"`
	AudioCodec  string `json:"audio_codec"`
	Resolution  string `json:"resolution"`
	Bitrate     string `json:"bitrate"`
	Framerate   string `json:"framerate"`
	PixFmt      string `json:"pix_fmt"`
	Container   string `json:"container"`
	Quality     string `json:"quality"`
	Preset      string `json:"preset"`
	Tune        string `json:"tune"`
	Profile     string `json:"profile"`
	Level       string `json:"level"`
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
	InputFile     string  `json:"input_file"`
	OutputDir     string  `json:"output_dir"`
	SegmentIndex  int     `json:"segment_index"`
	StartTime     float64 `json:"start_time"`
	EndTime       float64 `json:"end_time"`
	Duration      float64 `json:"duration"`
	VideoCodec    string  `json:"video_codec"`
	AudioCodec    string  `json:"audio_codec"`
	Resolution    string  `json:"resolution"`
	Bitrate       string  `json:"bitrate"`
	Framerate     string  `json:"framerate"`
	PixFmt        string  `json:"pix_fmt"`
	Container     string  `json:"container"`
	Quality       string  `json:"quality"`
	Preset        string  `json:"preset"`
	Tune          string  `json:"tune"`
	Profile       string  `json:"profile"`
	Level         string  `json:"level"`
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
	OutputFile string `json:"output_file"`
	Duration   float64 `json:"duration"`
	SizeBytes  int64   `json:"size_bytes"`
	AudioCodec string `json:"audio_codec"`
	Bitrate    string `json:"bitrate"`
	SampleRate string `json:"sample_rate"`
	Channels   string `json:"channels"`
}

// FFmpegProbePayload represents the payload for a probe task.
type FFmpegProbePayload struct {
	InputFile string `json:"input_file"`
}

// FFmpegProbeResult represents the result of a probe task.
type FFmpegProbeResult struct {
	Format FFmpegFormatInfo   `json:"format"`
	Streams []FFmpegStreamInfo `json:"streams"`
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
	Index           int     `json:"index"`
	CodecName       string  `json:"codec_name"`
	CodecLongName   string  `json:"codec_long_name"`
	CodecType       string  `json:"codec_type"`
	Width           int     `json:"width,omitempty"`
	Height          int     `json:"height,omitempty"`
	PixFmt          string  `json:"pix_fmt,omitempty"`
	FieldOrder      string  `json:"field_order,omitempty"`
	SampleRate      int     `json:"sample_rate,omitempty"`
	Channels        int     `json:"channels,omitempty"`
	ChannelLayout   string  `json:"channel_layout,omitempty"`
	BitsPerSample   int     `json:"bits_per_sample,omitempty"`
	Bitrate         int64   `json:"bitrate,omitempty"`
	Duration        float64 `json:"duration,omitempty"`
	StartTime       float64 `json:"start_time,omitempty"`
	AvgFrameRate    string  `json:"avg_frame_rate,omitempty"`
	RFrameRate      string  `json:"r_frame_rate,omitempty"`
	TimeBase        string  `json:"time_base,omitempty"`
	StartPts        int64   `json:"start_pts,omitempty"`
	Disposition     map[string]int `json:"disposition,omitempty"`
	Tags            map[string]string `json:"tags,omitempty"`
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