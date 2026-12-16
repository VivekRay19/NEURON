package benchmarks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nexus/api/nexus/v1"
	blender "github.com/nexus/examples/adapters/blender"
	ffmpeg "github.com/nexus/examples/adapters/ffmpeg"
	python "github.com/nexus/examples/adapters/python"
	"github.com/nexus/internal/coordinator"
	"github.com/nexus/pkg/adapter"
)

// skipIfExecutableNotFoundB skips the benchmark if the error indicates the executable is not found.
func skipIfExecutableNotFoundB(b *testing.B, err error) {
	if err != nil && (contains(err.Error(), "executable not found") || contains(err.Error(), "not found")) {
		b.Skipf("Skipping benchmark: %v", err)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || indexOf(s, substr) >= 0))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// BenchmarkBlenderAdapterPlan measures Blender adapter planning throughput
func BenchmarkBlenderAdapterPlan(b *testing.B) {
	blenderAdapter := blender.NewAdapter()
	ctx := context.Background()

	sceneFile := filepath.Join(b.TempDir(), "scene.blend")
	_ = os.WriteFile(sceneFile, []byte("mock blender scene"), 0o600)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-blender",
		AdapterID:    blenderAdapter.Manifest().ID,
		WorkloadType: "blender_render",
		Config: map[string]any{
			"scene_file":            sceneFile,
			"frame_start":           1,
			"frame_end":             100,
			"frame_step":            1,
			"render_engine":         "CYCLES",
			"device_type":           "CPU",
			"resolution_x":          1920,
			"resolution_y":          1080,
			"resolution_percentage": 100,
			"output_format":         "PNG",
			"color_mode":            "RGBA",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-blender-%d-%d", time.Now().UnixNano(), i)
		plan, err := blenderAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 100 {
			b.Fatalf("Expected 100 tasks, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkBlenderAdapterValidate measures Blender adapter validation throughput
func BenchmarkBlenderAdapterValidate(b *testing.B) {
	blenderAdapter := blender.NewAdapter()
	ctx := context.Background()

	sceneFile := filepath.Join(b.TempDir(), "scene.blend")
	_ = os.WriteFile(sceneFile, []byte("mock blender scene"), 0o600)

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-blender",
		AdapterID:    blenderAdapter.Manifest().ID,
		WorkloadType: "blender_render",
		Config: map[string]any{
			"scene_file":            sceneFile,
			"frame_start":           1,
			"frame_end":             100,
			"frame_step":            1,
			"render_engine":         "CYCLES",
			"device_type":           "CPU",
			"resolution_x":          1920,
			"resolution_y":          1080,
			"resolution_percentage": 100,
			"output_format":         "PNG",
			"color_mode":            "RGBA",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := blenderAdapter.Plan(ctx, request)
	if err != nil {
		skipIfExecutableNotFoundB(b, err)
		b.Fatalf("Plan failed: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := blenderAdapter.Validate(ctx, plan)
		if err != nil {
			b.Fatalf("Validate failed: %v", err)
		}
	}
}

// BenchmarkBlenderAdapterAggregate measures Blender adapter aggregation throughput
func BenchmarkBlenderAdapterAggregate(b *testing.B) {
	blenderAdapter := blender.NewAdapter()
	ctx := context.Background()

	sceneFile := filepath.Join(b.TempDir(), "scene.blend")
	_ = os.WriteFile(sceneFile, []byte("mock blender scene"), 0o600)

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-blender",
		AdapterID:    blenderAdapter.Manifest().ID,
		WorkloadType: "blender_render",
		Config: map[string]any{
			"scene_file":            sceneFile,
			"frame_start":           1,
			"frame_end":             10,
			"frame_step":            1,
			"render_engine":         "CYCLES",
			"device_type":           "CPU",
			"resolution_x":          1920,
			"resolution_y":          1080,
			"resolution_percentage": 100,
			"output_format":         "PNG",
			"color_mode":            "RGBA",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := blenderAdapter.Plan(ctx, request)
	if err != nil {
		skipIfExecutableNotFoundB(b, err)
		b.Fatalf("Plan failed: %v", err)
	}

	results := make([]adapter.TaskResult, len(plan.Tasks))
	for i, task := range plan.Tasks {
		results[i] = adapter.TaskResult{
			TaskID:   task.TaskID,
			TaskType: "blender_render_frame",
			Status:   adapter.TaskResultStatusCompleted,
			Result:   []byte(fmt.Sprintf(`{"frame":%d,"output_file":"/tmp/frame_%04d.png","render_time_ms":5000}`, i+1, i+1)),
		}
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := blenderAdapter.AggregateResults(ctx, plan, results)
		if err != nil {
			b.Fatalf("AggregateResults failed: %v", err)
		}
	}
}

// BenchmarkFFmpegAdapterPlanTranscode measures FFmpeg transcode planning throughput
func BenchmarkFFmpegAdapterPlanTranscode(b *testing.B) {
	ffmpegAdapter := ffmpeg.NewAdapter()
	ctx := context.Background()

	inputFile := filepath.Join(b.TempDir(), "input.mp4")
	outputFile := filepath.Join(b.TempDir(), "output.mp4")
	_ = os.WriteFile(inputFile, []byte("mock video"), 0o600)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-ffmpeg-transcode",
		AdapterID:    ffmpegAdapter.Manifest().ID,
		WorkloadType: "ffmpeg_transcode",
		Config: map[string]any{
			"input_file":    inputFile,
			"output_file":   outputFile,
			"video_codec":   "libx264",
			"audio_codec":   "aac",
			"resolution":    "1920x1080",
			"bitrate":       "5M",
			"framerate":     "30",
			"preset":        "medium",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-ffmpeg-transcode-%d-%d", time.Now().UnixNano(), i)
		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 1 {
			b.Fatalf("Expected 1 task, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkFFmpegAdapterPlanVideoSegment measures FFmpeg video segment planning throughput
func BenchmarkFFmpegAdapterPlanVideoSegment(b *testing.B) {
	ffmpegAdapter := ffmpeg.NewAdapter()
	ctx := context.Background()

	inputFile := filepath.Join(b.TempDir(), "input.mp4")
	outputDir := filepath.Join(b.TempDir(), "segments")
	_ = os.WriteFile(inputFile, []byte("mock video"), 0o600)
	_ = os.MkdirAll(outputDir, 0o755)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-ffmpeg-segment",
		AdapterID:    ffmpegAdapter.Manifest().ID,
		WorkloadType: "ffmpeg_video_segment",
		Config: map[string]any{
			"input_file":       inputFile,
			"output_dir":       outputDir,
			"segment_duration": 60.0,
			"video_codec":      "libx264",
			"audio_codec":      "aac",
			"preset":           "medium",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-ffmpeg-segment-%d-%d", time.Now().UnixNano(), i)
		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) == 0 {
			b.Fatalf("Expected at least 1 task, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkFFmpegAdapterPlanAudioProcess measures FFmpeg audio process planning throughput
func BenchmarkFFmpegAdapterPlanAudioProcess(b *testing.B) {
	ffmpegAdapter := ffmpeg.NewAdapter()
	ctx := context.Background()

	inputFile := filepath.Join(b.TempDir(), "input.wav")
	outputFile := filepath.Join(b.TempDir(), "output.mp3")
	_ = os.WriteFile(inputFile, []byte("mock audio"), 0o600)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-ffmpeg-audio",
		AdapterID:    ffmpegAdapter.Manifest().ID,
		WorkloadType: "ffmpeg_audio_process",
		Config: map[string]any{
			"input_file":  inputFile,
			"output_file": outputFile,
			"audio_codec": "mp3",
			"bitrate":     "192k",
			"sample_rate": "44100",
			"channels":    "2",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-ffmpeg-audio-%d-%d", time.Now().UnixNano(), i)
		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 1 {
			b.Fatalf("Expected 1 task, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkFFmpegAdapterPlanProbe measures FFmpeg probe planning throughput
func BenchmarkFFmpegAdapterPlanProbe(b *testing.B) {
	ffmpegAdapter := ffmpeg.NewAdapter()
	ctx := context.Background()

	inputFile := filepath.Join(b.TempDir(), "input.mp4")
	_ = os.WriteFile(inputFile, []byte("mock video"), 0o600)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-ffmpeg-probe",
		AdapterID:    ffmpegAdapter.Manifest().ID,
		WorkloadType: "ffmpeg_probe",
		Config: map[string]any{
			"input_file": inputFile,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-ffmpeg-probe-%d-%d", time.Now().UnixNano(), i)
		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 1 {
			b.Fatalf("Expected 1 task, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkPythonAdapterPlanScript measures Python script planning throughput
func BenchmarkPythonAdapterPlanScript(b *testing.B) {
	pythonAdapter := python.NewAdapter()
	ctx := context.Background()

	scriptFile := filepath.Join(b.TempDir(), "script.py")
	_ = os.WriteFile(scriptFile, []byte("print('hello')"), 0o600)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-python-script",
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_script",
		Config: map[string]any{
			"script_file":         scriptFile,
			"args":                []string{},
			"virtual_env":         false,
			"min_python_version":  "3.8",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-python-script-%d-%d", time.Now().UnixNano(), i)
		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 1 {
			b.Fatalf("Expected 1 task, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkPythonAdapterPlanBatch measures Python batch planning throughput
func BenchmarkPythonAdapterPlanBatch(b *testing.B) {
	pythonAdapter := python.NewAdapter()
	ctx := context.Background()

	scriptFile := filepath.Join(b.TempDir(), "script.py")
	_ = os.WriteFile(scriptFile, []byte("print('batch')"), 0o600)

	inputFiles := make([]any, 10)
	for i := 0; i < 10; i++ {
		inputFile := filepath.Join(b.TempDir(), fmt.Sprintf("input%d.txt", i))
		_ = os.WriteFile(inputFile, []byte("test"), 0o600)
		inputFiles[i] = inputFile
	}

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-python-batch",
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_batch",
		Config: map[string]any{
			"script_file":        scriptFile,
			"input_files":        inputFiles,
			"arg_template":       "--input {input}",
			"virtual_env":        false,
			"min_python_version": "3.8",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-python-batch-%d-%d", time.Now().UnixNano(), i)
		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 10 {
			b.Fatalf("Expected 10 tasks, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkPythonAdapterPlanAIInference measures Python AI inference planning throughput
func BenchmarkPythonAdapterPlanAIInference(b *testing.B) {
	pythonAdapter := python.NewAdapter()
	ctx := context.Background()

	modelFile := filepath.Join(b.TempDir(), "model.onnx")
	inputFile := filepath.Join(b.TempDir(), "input.npy")
	_ = os.WriteFile(modelFile, []byte("mock model"), 0o600)
	_ = os.WriteFile(inputFile, []byte("mock input"), 0o600)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-python-ai",
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference",
		Config: map[string]any{
			"model_file":         modelFile,
			"input_file":         inputFile,
			"output_file":        filepath.Join(b.TempDir(), "output.npy"),
			"framework":          "onnxruntime",
			"device":             "cpu",
			"batch_size":         1,
			"virtual_env":        false,
			"min_python_version": "3.8",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-python-ai-%d-%d", time.Now().UnixNano(), i)
		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 1 {
			b.Fatalf("Expected 1 task, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkPythonAdapterPlanMLTrain measures Python ML train planning throughput
func BenchmarkPythonAdapterPlanMLTrain(b *testing.B) {
	pythonAdapter := python.NewAdapter()
	ctx := context.Background()

	scriptFile := filepath.Join(b.TempDir(), "train.py")
	trainDataFile := filepath.Join(b.TempDir(), "train.csv")
	_ = os.WriteFile(scriptFile, []byte("print('train')"), 0o600)
	_ = os.WriteFile(trainDataFile, []byte("x,y\n1,2"), 0o600)

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-python-train",
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_ml_train",
		Config: map[string]any{
			"script_file":         scriptFile,
			"train_data_file":     trainDataFile,
			"model_output_file":   filepath.Join(b.TempDir(), "model.pth"),
			"framework":           "pytorch",
			"device":              "cpu",
			"epochs":              10,
			"batch_size":          32,
			"learning_rate":       0.001,
			"virtual_env":         false,
			"min_python_version":  "3.8",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-python-train-%d-%d", time.Now().UnixNano(), i)
		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 1 {
			b.Fatalf("Expected 1 task, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkPythonAdapterPlanDataProcessing measures Python data processing planning throughput
func BenchmarkPythonAdapterPlanDataProcessing(b *testing.B) {
	pythonAdapter := python.NewAdapter()
	ctx := context.Background()

	scriptFile := filepath.Join(b.TempDir(), "process.py")
	_ = os.WriteFile(scriptFile, []byte("import pandas as pd; print('processing')"), 0o600)

	inputFiles := make([]any, 5)
	for i := 0; i < 5; i++ {
		inputFile := filepath.Join(b.TempDir(), fmt.Sprintf("data%d.csv", i))
		_ = os.WriteFile(inputFile, []byte("a,b\n1,2"), 0o600)
		inputFiles[i] = inputFile
	}

	b.ResetTimer()
	b.ReportAllocs()

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-python-data",
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_data_processing",
		Config: map[string]any{
			"script_file":        scriptFile,
			"input_files":        inputFiles,
			"output_file":        filepath.Join(b.TempDir(), "output.csv"),
			"virtual_env":        false,
			"min_python_version": "3.8",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	for i := 0; i < b.N; i++ {
		request.WorkloadID = fmt.Sprintf("bench-python-data-%d-%d", time.Now().UnixNano(), i)
		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}
		if len(plan.Tasks) != 5 {
			b.Fatalf("Expected 5 tasks, got %d", len(plan.Tasks))
		}
	}
}

// BenchmarkCoordinatorWithM19Adapters measures coordinator performance with M19 adapters
func BenchmarkCoordinatorWithM19Adapters(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		db, _ := openBenchDB(b)
		coord := coordinator.NewServer(makeBenchConfig(), db)
		if err := coord.Start(); err != nil {
			b.Fatalf("Start failed: %v", err)
		}

		// Register M19 adapters
		blenderAdapter := blender.NewAdapter()
		ffmpegAdapter := ffmpeg.NewAdapter()
		pythonAdapter := python.NewAdapter()

		for _, a := range []adapter.ApplicationAdapter{blenderAdapter, ffmpegAdapter, pythonAdapter} {
			if err := coord.RegisterAdapter(a); err != nil {
				b.Fatalf("RegisterAdapter failed: %v", err)
			}
		}

		// Register worker with M19 capabilities
		workerID := fmt.Sprintf("bench-m19-worker-%d", i)
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           workerID,
			Hostname:           "bench-host",
			CpuCores:           8,
			MaxConcurrentTasks: 4,
			AuthToken:          "bench-token",
		})
		if err != nil {
			b.Fatalf("RegisterWorker failed: %v", err)
		}

		// Create mock scene file
		sceneFile := filepath.Join(b.TempDir(), "scene.blend")
		_ = os.WriteFile(sceneFile, []byte("mock blender scene"), 0o600)

		// Create a Blender workload
		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("bench-blender-%d", i),
			AdapterID:    blenderAdapter.Manifest().ID,
			WorkloadType: "blender_render",
			Config: map[string]any{
				"scene_file":           sceneFile,
				"frame_start":          1,
				"frame_end":            10,
				"frame_step":           1,
				"render_engine":        "CYCLES",
				"device_type":          "CPU",
				"resolution_x":         640,
				"resolution_y":         480,
				"output_format":        "PNG",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := blenderAdapter.Plan(context.Background(), request)
		if err != nil {
			skipIfExecutableNotFoundB(b, err)
			b.Fatalf("Plan failed: %v", err)
		}

		// Create job in coordinator
		jobID := fmt.Sprintf("bench-job-%d", i)
		config := map[string]any{
			"priority":              5,
			"share_weight":          2,
			"execution_constraints": map[string]any{},
			"metadata":              map[string]string{},
		}
		err = coord.Scheduler().CreateJob(context.Background(), jobID, "blender_render", config, 1)
		if err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}

		// Lease and complete all tasks
		for range plan.Tasks {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           workerID,
				AvailableSlots:     4,
				SupportedTaskTypes: []string{"blender_render_frame"},
			})
			if err != nil || !resp.HasTask {
				break
			}

			result := fmt.Sprintf(`{"frame":%d,"output_file":"/tmp/frame_%04d.png","render_time_ms":1000}`, 1, 1)
			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        workerID,
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          []byte(result),
				ExecutionTimeMs: 1000,
			})
			if err != nil {
				b.Fatalf("SubmitResult failed: %v", err)
			}
		}

		coord.Shutdown()
		db.Close()
	}
}

// BenchmarkRuntimeDiscovery measures adapter discovery performance
func BenchmarkRuntimeDiscovery(b *testing.B) {
	blenderAdapter := blender.NewAdapter()
	ffmpegAdapter := ffmpeg.NewAdapter()
	pythonAdapter := python.NewAdapter()

	adapters := []adapter.ApplicationAdapter{blenderAdapter, ffmpegAdapter, pythonAdapter}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, a := range adapters {
			scope := adapter.ApplicationScope{
				ApplicationID:   "",
				IncludeRunning:  true,
				IncludeInstalled: true,
			}
			_, err := a.Discover(context.Background(), scope)
			if err != nil {
				b.Fatalf("Discover failed for %s: %v", a.Manifest().ID, err)
			}
		}
	}
}

// BenchmarkAdapterValidation measures validation performance for invalid plans
func BenchmarkAdapterValidation(b *testing.B) {
	blenderAdapter := blender.NewAdapter()
	ctx := context.Background()

	// Create an invalid plan (missing required fields)
	invalidPlan := adapter.WorkloadPlan{
		WorkloadID:     "",
		AdapterID:      blenderAdapter.Manifest().ID,
		AdapterVersion: "1.0.0",
		WorkloadType:   "blender_render",
		JobConfig: adapter.JobConfig{
			JobType:       "blender_render",
			Priority:      5,
			ShareWeight:   2,
			TaskBatchSize: 1,
		},
		Tasks: []adapter.TaskDefinition{},
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := blenderAdapter.Validate(ctx, invalidPlan)
		if err == nil {
			b.Fatal("Expected validation error")
		}
		_ = err
	}
}

// BenchmarkManifestValidation measures manifest validation performance
func BenchmarkManifestValidation(b *testing.B) {
	manifests := []adapter.AdapterManifest{
		blender.NewAdapter().Manifest(),
		ffmpeg.NewAdapter().Manifest(),
		python.NewAdapter().Manifest(),
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, m := range manifests {
			err := m.Validate()
			if err != nil {
				b.Fatalf("Manifest validation failed: %v", err)
			}
		}
	}
}

// BenchmarkAdapterManifestSerialization measures manifest JSON serialization
func BenchmarkAdapterManifestSerialization(b *testing.B) {
	manifests := []adapter.AdapterManifest{
		blender.NewAdapter().Manifest(),
		ffmpeg.NewAdapter().Manifest(),
		python.NewAdapter().Manifest(),
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, m := range manifests {
			_, err := json.Marshal(m)
			if err != nil {
				b.Fatalf("Marshal failed: %v", err)
			}
		}
	}
}

// BenchmarkWorkloadRequestValidation measures WorkloadRequest validation
func BenchmarkWorkloadRequestValidation(b *testing.B) {
	requests := []adapter.WorkloadRequest{
		{
			WorkloadID:   "bench-blender",
			AdapterID:    "com.nexus.blender",
			WorkloadType: "blender_render",
			Config: map[string]any{
				"scene_file":  "/tmp/scene.blend",
				"frame_start": 1,
				"frame_end":   100,
			},
			Priority:    5,
			ShareWeight: 2,
		},
		{
			WorkloadID:   "bench-ffmpeg",
			AdapterID:    "com.nexus.ffmpeg",
			WorkloadType: "ffmpeg_transcode",
			Config: map[string]any{
				"input_file":  "/tmp/input.mp4",
				"output_file": "/tmp/output.mp4",
				"video_codec": "libx264",
			},
			Priority:    5,
			ShareWeight: 2,
		},
		{
			WorkloadID:   "bench-python",
			AdapterID:    "com.nexus.python",
			WorkloadType: "python_script",
			Config: map[string]any{
				"script_file": "/tmp/script.py",
				"args":        []string{},
			},
			Priority:    5,
			ShareWeight: 2,
		},
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, req := range requests {
			err := req.Validate()
			if err != nil {
				b.Fatalf("Validate failed: %v", err)
			}
		}
	}
}

// BenchmarkTaskDefinitionValidation measures TaskDefinition validation
func BenchmarkTaskDefinitionValidation(b *testing.B) {
	tasks := []adapter.TaskDefinition{
		{
			TaskID:   "bench-task-1",
			TaskType: "blender_render_frame",
			Payload:  []byte(`{"frame":1}`),
			ResourceNeeds: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          4 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
			},
			RetryPolicy: adapter.RetryPolicy{
				MaxRetries:        3,
				BackoffBase:       time.Second,
				BackoffMax:        30 * time.Second,
				BackoffMultiplier: 2.0,
			},
			Checkpointable: false,
			Timeout:        30 * time.Minute,
		},
		{
			TaskID:   "bench-task-2",
			TaskType: "ffmpeg_transcode",
			Payload:  []byte(`{"input":"/tmp/in.mp4"}`),
			ResourceNeeds: adapter.ResourceRequirements{
				CPUCores:             2,
				MemoryBytes:          2 * 1024 * 1024 * 1024,
				PreferredCPUCores:    4,
				PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			},
			RetryPolicy: adapter.RetryPolicy{
				MaxRetries:        3,
				BackoffBase:       time.Second,
				BackoffMax:        30 * time.Second,
				BackoffMultiplier: 2.0,
			},
			Checkpointable: false,
			Timeout:        60 * time.Minute,
		},
		{
			TaskID:   "bench-task-3",
			TaskType: "python_script",
			Payload:  []byte(`{"script":"/tmp/script.py"}`),
			ResourceNeeds: adapter.ResourceRequirements{
				CPUCores:             1,
				MemoryBytes:          1 * 1024 * 1024 * 1024,
				PreferredCPUCores:    2,
				PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			},
			RetryPolicy: adapter.RetryPolicy{
				MaxRetries:        3,
				BackoffBase:       time.Second,
				BackoffMax:        30 * time.Second,
				BackoffMultiplier: 2.0,
			},
			Checkpointable: false,
			Timeout:        60 * time.Minute,
		},
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, task := range tasks {
			err := task.Validate()
			if err != nil {
				b.Fatalf("Validate failed: %v", err)
			}
		}
	}
}

// BenchmarkWorkloadPlanValidation measures WorkloadPlan validation
func BenchmarkWorkloadPlanValidation(b *testing.B) {
	blenderAdapter := blender.NewAdapter()
	ctx := context.Background()

	sceneFile := filepath.Join(b.TempDir(), "scene.blend")
	_ = os.WriteFile(sceneFile, []byte("mock blender scene"), 0o600)

	request := adapter.WorkloadRequest{
		WorkloadID:   "bench-blender",
		AdapterID:    blenderAdapter.Manifest().ID,
		WorkloadType: "blender_render",
		Config: map[string]any{
			"scene_file":  sceneFile,
			"frame_start": 1,
			"frame_end":   100,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := blenderAdapter.Plan(ctx, request)
	if err != nil {
		skipIfExecutableNotFoundB(b, err)
		b.Fatalf("Plan failed: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := plan.Validate()
		if err != nil {
			b.Fatalf("Validate failed: %v", err)
		}
	}
}

// BenchmarkConcurrentM19Adapters measures concurrent adapter planning
func BenchmarkConcurrentM19Adapters(b *testing.B) {
	blenderAdapter := blender.NewAdapter()
	ffmpegAdapter := ffmpeg.NewAdapter()
	pythonAdapter := python.NewAdapter()

	// Create mock files
	sceneFile := filepath.Join(b.TempDir(), "scene.blend")
	_ = os.WriteFile(sceneFile, []byte("mock blender scene"), 0o600)

	inputFile := filepath.Join(b.TempDir(), "input.mp4")
	_ = os.WriteFile(inputFile, []byte("mock video"), 0o600)

	scriptFile := filepath.Join(b.TempDir(), "script.py")
	_ = os.WriteFile(scriptFile, []byte("print('hello')"), 0o600)

	blenderRequest := adapter.WorkloadRequest{
		WorkloadID:   "bench-blender",
		AdapterID:    blenderAdapter.Manifest().ID,
		WorkloadType: "blender_render",
		Config: map[string]any{
			"scene_file":  sceneFile,
			"frame_start": 1,
			"frame_end":   100,
		},
		Priority:    5,
		ShareWeight: 2,
	}

	ffmpegRequest := adapter.WorkloadRequest{
		WorkloadID:   "bench-ffmpeg",
		AdapterID:    ffmpegAdapter.Manifest().ID,
		WorkloadType: "ffmpeg_transcode",
		Config: map[string]any{
			"input_file":  inputFile,
			"output_file": filepath.Join(b.TempDir(), "output.mp4"),
			"video_codec": "libx264",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	pythonRequest := adapter.WorkloadRequest{
		WorkloadID:   "bench-python",
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_script",
		Config: map[string]any{
			"script_file": scriptFile,
			"args":        []string{},
		},
		Priority:    5,
		ShareWeight: 2,
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// Randomly select an adapter to test
			switch time.Now().UnixNano() % 3 {
			case 0:
				blenderAdapter.Plan(context.Background(), blenderRequest)
			case 1:
				ffmpegAdapter.Plan(context.Background(), ffmpegRequest)
			case 2:
				pythonAdapter.Plan(context.Background(), pythonRequest)
			}
		}
	})
}

// BenchmarkAdapterRegistration measures adapter registration performance
func BenchmarkAdapterRegistration(b *testing.B) {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Start failed: %v", err)
	}
	defer coord.Shutdown()

	adapters := []adapter.ApplicationAdapter{
		blender.NewAdapter(),
		ffmpeg.NewAdapter(),
		python.NewAdapter(),
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, a := range adapters {
			err := coord.RegisterAdapter(a)
			if err != nil {
				// Ignore duplicate registration errors
				if !strings.Contains(err.Error(), "already registered") {
					b.Fatalf("RegisterAdapter failed: %v", err)
				}
			}
		}
	}
}

// BenchmarkResourceRequirementsValidation measures ResourceRequirements validation
func BenchmarkResourceRequirementsValidation(b *testing.B) {
	requirements := []adapter.ResourceRequirements{
		{
			CPUCores:             2,
			MemoryBytes:          4 * 1024 * 1024 * 1024,
			DiskBytes:            10 * 1024 * 1024 * 1024,
			GPUCount:             1,
			PreferredCPUCores:    4,
			PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,
			PreferredDiskBytes:   50 * 1024 * 1024 * 1024,
			OS:                   "",
			Arch:                 "amd64",
		},
		{
			CPUCores:             2,
			MemoryBytes:          2 * 1024 * 1024 * 1024,
			DiskBytes:            5 * 1024 * 1024 * 1024,
			GPUCount:             0,
			PreferredCPUCores:    4,
			PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			PreferredDiskBytes:   20 * 1024 * 1024 * 1024,
			OS:                   "",
			Arch:                 "amd64",
		},
		{
			CPUCores:             1,
			MemoryBytes:          1 * 1024 * 1024 * 1024,
			DiskBytes:            2 * 1024 * 1024 * 1024,
			GPUCount:             0,
			PreferredCPUCores:    2,
			PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,
			PreferredDiskBytes:   10 * 1024 * 1024 * 1024,
			OS:                   "",
			Arch:                 "amd64",
		},
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, r := range requirements {
			err := r.Validate()
			if err != nil {
				b.Fatalf("Validate failed: %v", err)
			}
		}
	}
}

// BenchmarkCompatibilityRequirementsValidation measures CompatibilityRequirements field access
func BenchmarkCompatibilityRequirementsValidation(b *testing.B) {
	compatReqs := []adapter.CompatibilityRequirements{
		{
			RequiredTaskTypes:    []string{"blender_render_frame"},
			RequiredCapabilities: []string{"blender_render"},
			RequiredOS:           []string{"windows", "linux"},
			RequiredArch:         []string{"amd64"},
		},
		{
			RequiredTaskTypes:    []string{"ffmpeg_transcode", "ffmpeg_video_segment"},
			RequiredCapabilities: []string{"ffmpeg_transcode", "ffmpeg_video_segment"},
			RequiredOS:           []string{"windows", "linux", "darwin"},
			RequiredArch:         []string{"amd64", "arm64"},
		},
		{
			RequiredTaskTypes:    []string{"python_script", "python_batch"},
			RequiredCapabilities: []string{"python_script", "python_batch"},
			RequiredOS:           []string{"windows", "linux", "darwin"},
			RequiredArch:         []string{"amd64", "arm64"},
		},
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, cr := range compatReqs {
			// CompatibilityRequirements doesn't have a Validate method
			// Just test field access
			_ = cr.RequiredTaskTypes
			_ = cr.RequiredCapabilities
			_ = cr.RequiredOS
			_ = cr.RequiredArch
		}
	}
}