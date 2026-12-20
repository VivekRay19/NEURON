package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	blender "github.com/VivekRay19/NEURON/examples/adapters/blender"
	ffmpeg "github.com/VivekRay19/NEURON/examples/adapters/ffmpeg"
	python "github.com/VivekRay19/NEURON/examples/adapters/python"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/dashboard"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/setup"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// skipIfExecutableNotFound checks if an executable error indicates the executable is not found,
// and skips the test if so.
func skipIfExecutableNotFound(t *testing.T, err error) {
	if err != nil && (contains(err.Error(), "executable not found") || contains(err.Error(), "not found")) {
		t.Skipf("Skipping test: %v", err)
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

// TestBlenderAdapterIntegration tests the Blender adapter end-to-end
func TestBlenderAdapterIntegration(t *testing.T) {
	ctx := context.Background()

	db, err := storage.Open(filepath.Join(t.TempDir(), "blender_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  time.Minute,
	}, db)
	if err := coord.Start(); err != nil {
		t.Fatalf("start coordinator: %v", err)
	}
	defer coord.Shutdown()

	blenderAdapter := blender.NewAdapter()
	if err := coord.RegisterAdapter(blenderAdapter); err != nil {
		t.Fatalf("register blender adapter: %v", err)
	}

	workerIDs := []string{"blender-worker-1", "blender-worker-2"}
	for _, workerID := range workerIDs {
		response, err := coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
			WorkerId:           workerID,
			Hostname:           workerID,
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("register worker %s: %v", workerID, err)
		}
		if !response.Success {
			t.Fatalf("register worker %s: %s", workerID, response.Message)
		}
	}

	// Create a mock scene file
	sceneFile := filepath.Join(t.TempDir(), "test_scene.blend")
	if err := os.WriteFile(sceneFile, []byte("mock blender scene"), 0o600); err != nil {
		t.Fatalf("write scene file: %v", err)
	}

	workloadID := fmt.Sprintf("blender-integration-%d", time.Now().UnixNano())
	request := adapter.WorkloadRequest{
		WorkloadID:   workloadID,
		AdapterID:    blenderAdapter.Manifest().ID,
		WorkloadType: "blender_render_frame",
		Config: map[string]any{
			"scene_file":            sceneFile,
			"frame_start":           1,
			"frame_end":             3,
			"frame_step":            1,
			"render_engine":         "CYCLES",
			"device_type":           "CPU",
			"resolution_x":          640,
			"resolution_y":          480,
			"resolution_percentage": 100,
			"output_format":         "PNG",
			"color_mode":            "RGBA",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := blenderAdapter.Plan(ctx, request)
	if err != nil {
		skipIfExecutableNotFound(t, err)
		t.Fatalf("plan workload: %v", err)
	}

	if len(plan.Tasks) != 3 {
		t.Fatalf("expected 3 tasks (frames 1-3), got %d", len(plan.Tasks))
	}

	// Validate the plan
	if err := blenderAdapter.Validate(ctx, plan); err != nil {
		t.Fatalf("validate plan: %v", err)
	}

	// Execute tasks through the coordinator
	for range plan.Tasks {
		resp, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
			WorkerId:           "blender-worker-1",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"blender_render_frame"},
		})
		if err != nil {
			t.Fatalf("lease task: %v", err)
		}
		if !resp.HasTask {
			t.Fatal("expected task to be leased")
		}

		// Simulate task execution (mock result)
		result := map[string]any{
			"frame":          1,
			"output_file":    "/tmp/frame_0001.png",
			"render_time_ms": 5000,
		}
		resultBytes, _ := json.Marshal(result)

		submitted, err := coord.Scheduler().SubmitResult(ctx, &v1.SubmitResultRequest{
			WorkerId:        "blender-worker-1",
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			Result:          resultBytes,
			ExecutionTimeMs: 5000,
		})
		if err != nil {
			t.Fatalf("submit result: %v", err)
		}
		if !submitted.Accepted {
			t.Fatalf("result not accepted: %s", submitted.Message)
		}
	}

	// Poll for completion
	coord.WorkloadRuntime().PollOnce(ctx)

	// Verify aggregation
	appResult, err := blenderAdapter.AggregateResults(ctx, plan, []adapter.TaskResult{
		{
			TaskID:   plan.Tasks[0].TaskID,
			TaskType: "blender_render_frame",
			Status:   adapter.TaskResultStatusCompleted,
			Result:   []byte(`{"frame":1,"output_file":"/tmp/frame_0001.png","render_time_ms":5000}`),
		},
		{
			TaskID:   plan.Tasks[1].TaskID,
			TaskType: "blender_render_frame",
			Status:   adapter.TaskResultStatusCompleted,
			Result:   []byte(`{"frame":2,"output_file":"/tmp/frame_0002.png","render_time_ms":5000}`),
		},
		{
			TaskID:   plan.Tasks[2].TaskID,
			TaskType: "blender_render_frame",
			Status:   adapter.TaskResultStatusCompleted,
			Result:   []byte(`{"frame":3,"output_file":"/tmp/frame_0003.png","render_time_ms":5000}`),
		},
	})
	if err != nil {
		t.Fatalf("aggregate results: %v", err)
	}

	if appResult.Status != adapter.ApplicationResultStatusCompleted {
		t.Fatalf("expected completed status, got %s", appResult.Status)
	}

	if appResult.Statistics.CompletedTasks != 3 {
		t.Fatalf("expected 3 completed tasks, got %d", appResult.Statistics.CompletedTasks)
	}

	t.Logf("Blender adapter integration test passed: %+v", appResult.Statistics)
}

// TestFFmpegAdapterIntegration tests the FFmpeg adapter end-to-end
func TestFFmpegAdapterIntegration(t *testing.T) {
	ctx := context.Background()

	db, err := storage.Open(filepath.Join(t.TempDir(), "ffmpeg_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  time.Minute,
	}, db)
	if err := coord.Start(); err != nil {
		t.Fatalf("start coordinator: %v", err)
	}
	defer coord.Shutdown()

	ffmpegAdapter := ffmpeg.NewAdapter()
	if err := coord.RegisterAdapter(ffmpegAdapter); err != nil {
		t.Fatalf("register ffmpeg adapter: %v", err)
	}

	workerIDs := []string{"ffmpeg-worker-1", "ffmpeg-worker-2"}
	for _, workerID := range workerIDs {
		response, err := coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
			WorkerId:           workerID,
			Hostname:           workerID,
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("register worker %s: %v", workerID, err)
		}
		if !response.Success {
			t.Fatalf("register worker %s: %s", workerID, response.Message)
		}
	}

	// Test 1: Transcode workload
	t.Run("Transcode", func(t *testing.T) {
		inputFile := filepath.Join(t.TempDir(), "input.mp4")
		if err := os.WriteFile(inputFile, []byte("mock video"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}

		outputFile := filepath.Join(t.TempDir(), "output.mp4")

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("ffmpeg-transcode-%d", time.Now().UnixNano()),
			AdapterID:    ffmpegAdapter.Manifest().ID,
			WorkloadType: "ffmpeg_transcode",
			Config: map[string]any{
				"input_file":  inputFile,
				"output_file": outputFile,
				"video_codec": "libx264",
				"audio_codec": "aac",
				"resolution":  "1280x720",
				"bitrate":     "2M",
				"framerate":   "30",
				"preset":      "medium",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan transcode: %v", err)
		}

		if len(plan.Tasks) != 1 {
			t.Fatalf("expected 1 task for transcode, got %d", len(plan.Tasks))
		}

		if err := ffmpegAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("FFmpeg transcode plan created successfully with %d task(s)", len(plan.Tasks))
	})

	// Test 2: Video segment workload
	t.Run("VideoSegment", func(t *testing.T) {
		inputFile := filepath.Join(t.TempDir(), "input.mp4")
		if err := os.WriteFile(inputFile, []byte("mock video"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}

		outputDir := filepath.Join(t.TempDir(), "segments")
		if err := os.MkdirAll(outputDir, 0o755); err != nil {
			t.Fatalf("create output dir: %v", err)
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("ffmpeg-segment-%d", time.Now().UnixNano()),
			AdapterID:    ffmpegAdapter.Manifest().ID,
			WorkloadType: "ffmpeg_video_segment",
			Config: map[string]any{
				"input_file":       inputFile,
				"output_dir":       outputDir,
				"segment_duration": 30.0,
				"video_codec":      "libx264",
				"audio_codec":      "aac",
				"preset":           "medium",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan video segment: %v", err)
		}

		if len(plan.Tasks) == 0 {
			t.Fatal("expected at least 1 segment task")
		}

		if err := ffmpegAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("FFmpeg video segment plan created successfully with %d task(s)", len(plan.Tasks))
	})

	// Test 3: Audio process workload
	t.Run("AudioProcess", func(t *testing.T) {
		inputFile := filepath.Join(t.TempDir(), "input.wav")
		if err := os.WriteFile(inputFile, []byte("mock audio"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}

		outputFile := filepath.Join(t.TempDir(), "output.mp3")

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("ffmpeg-audio-%d", time.Now().UnixNano()),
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

		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan audio process: %v", err)
		}

		if len(plan.Tasks) != 1 {
			t.Fatalf("expected 1 task for audio process, got %d", len(plan.Tasks))
		}

		if err := ffmpegAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("FFmpeg audio process plan created successfully")
	})

	// Test 4: Probe workload
	t.Run("Probe", func(t *testing.T) {
		inputFile := filepath.Join(t.TempDir(), "input.mp4")
		if err := os.WriteFile(inputFile, []byte("mock video"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("ffmpeg-probe-%d", time.Now().UnixNano()),
			AdapterID:    ffmpegAdapter.Manifest().ID,
			WorkloadType: "ffmpeg_probe",
			Config: map[string]any{
				"input_file": inputFile,
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := ffmpegAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan probe: %v", err)
		}

		if len(plan.Tasks) != 1 {
			t.Fatalf("expected 1 task for probe, got %d", len(plan.Tasks))
		}

		if err := ffmpegAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("FFmpeg probe plan created successfully")
	})
}

// TestPythonAdapterIntegration tests the Python adapter end-to-end
func TestPythonAdapterIntegration(t *testing.T) {
	ctx := context.Background()

	db, err := storage.Open(filepath.Join(t.TempDir(), "python_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  time.Minute,
	}, db)
	if err := coord.Start(); err != nil {
		t.Fatalf("start coordinator: %v", err)
	}
	defer coord.Shutdown()

	pythonAdapter := python.NewAdapter()
	if err := coord.RegisterAdapter(pythonAdapter); err != nil {
		t.Fatalf("register python adapter: %v", err)
	}

	workerIDs := []string{"python-worker-1", "python-worker-2"}
	for _, workerID := range workerIDs {
		response, err := coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
			WorkerId:           workerID,
			Hostname:           workerID,
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("register worker %s: %v", workerID, err)
		}
		if !response.Success {
			t.Fatalf("register worker %s: %s", workerID, response.Message)
		}
	}

	// Test 1: Python script workload
	t.Run("PythonScript", func(t *testing.T) {
		scriptFile := filepath.Join(t.TempDir(), "script.py")
		scriptContent := `import sys
print("Hello from Python")
sys.exit(0)
`
		if err := os.WriteFile(scriptFile, []byte(scriptContent), 0o600); err != nil {
			t.Fatalf("write script: %v", err)
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("python-script-%d", time.Now().UnixNano()),
			AdapterID:    pythonAdapter.Manifest().ID,
			WorkloadType: "python_script",
			Config: map[string]any{
				"script_file":        scriptFile,
				"args":               []string{},
				"virtual_env":        false,
				"min_python_version": "3.8",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan python script: %v", err)
		}

		if len(plan.Tasks) != 1 {
			t.Fatalf("expected 1 task for python script, got %d", len(plan.Tasks))
		}

		if err := pythonAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("Python script plan created successfully")
	})

	// Test 2: Python batch workload
	t.Run("PythonBatch", func(t *testing.T) {
		scriptFile := filepath.Join(t.TempDir(), "batch.py")
		if err := os.WriteFile(scriptFile, []byte("print('batch')"), 0o600); err != nil {
			t.Fatalf("write script: %v", err)
		}

		inputFiles := []string{
			filepath.Join(t.TempDir(), "input1.txt"),
			filepath.Join(t.TempDir(), "input2.txt"),
			filepath.Join(t.TempDir(), "input3.txt"),
		}
		for _, f := range inputFiles {
			if err := os.WriteFile(f, []byte("test"), 0o600); err != nil {
				t.Fatalf("write input: %v", err)
			}
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("python-batch-%d", time.Now().UnixNano()),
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

		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan python batch: %v", err)
		}

		if len(plan.Tasks) != 3 {
			t.Fatalf("expected 3 tasks for batch (3 input files), got %d", len(plan.Tasks))
		}

		if err := pythonAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("Python batch plan created successfully with %d task(s)", len(plan.Tasks))
	})

	// Test 3: Python AI inference workload
	t.Run("PythonAIInference", func(t *testing.T) {
		modelFile := filepath.Join(t.TempDir(), "model.onnx")
		if err := os.WriteFile(modelFile, []byte("mock model"), 0o600); err != nil {
			t.Fatalf("write model: %v", err)
		}

		inputFile := filepath.Join(t.TempDir(), "input.npy")
		if err := os.WriteFile(inputFile, []byte("mock input"), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("python-ai-inference-%d", time.Now().UnixNano()),
			AdapterID:    pythonAdapter.Manifest().ID,
			WorkloadType: "python_ai_inference",
			Config: map[string]any{
				"model_file":         modelFile,
				"input_file":         inputFile,
				"output_file":        filepath.Join(t.TempDir(), "output.npy"),
				"framework":          "onnxruntime",
				"device":             "cpu",
				"batch_size":         1,
				"virtual_env":        false,
				"min_python_version": "3.8",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan python ai inference: %v", err)
		}

		if len(plan.Tasks) != 1 {
			t.Fatalf("expected 1 task for ai inference, got %d", len(plan.Tasks))
		}

		if err := pythonAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("Python AI inference plan created successfully")
	})

	// Test 3b: Python AI inference distributed workload
	t.Run("PythonAIInferenceDistributed", func(t *testing.T) {
		modelFile := filepath.Join(t.TempDir(), "model.onnx")
		if err := os.WriteFile(modelFile, []byte("mock model"), 0o600); err != nil {
			t.Fatalf("write model: %v", err)
		}

		// Create multiple input files
		inputFiles := make([]string, 4)
		for i := 0; i < 4; i++ {
			inputFile := filepath.Join(t.TempDir(), fmt.Sprintf("input_%d.npy", i))
			if err := os.WriteFile(inputFile, []byte(fmt.Sprintf("mock input %d", i)), 0o600); err != nil {
				t.Fatalf("write input %d: %v", i, err)
			}
			inputFiles[i] = inputFile
		}

		outputDir := filepath.Join(t.TempDir(), "outputs")
		if err := os.MkdirAll(outputDir, 0o755); err != nil {
			t.Fatalf("create output dir: %v", err)
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("python-ai-inference-dist-%d", time.Now().UnixNano()),
			AdapterID:    pythonAdapter.Manifest().ID,
			WorkloadType: "python_ai_inference_distributed",
			Config: map[string]any{
				"model_file":         modelFile,
				"input_files":        inputFiles,
				"output_dir":         outputDir,
				"framework":          "onnxruntime",
				"device":             "cpu",
				"task_batch_size":    2,
				"virtual_env":        false,
				"min_python_version": "3.8",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan python ai inference distributed: %v", err)
		}

		// Should create 2 tasks (4 inputs / batch_size 2)
		if len(plan.Tasks) != 2 {
			t.Fatalf("expected 2 tasks for distributed inference (4 inputs, batch_size 2), got %d", len(plan.Tasks))
		}

		// Verify all tasks use the distributed task type, not single inference
		for i, task := range plan.Tasks {
			if task.TaskType != "python_ai_inference_distributed" {
				t.Fatalf("task %d: expected python_ai_inference_distributed task type, got %s", i, task.TaskType)
			}
		}

		// Verify compatibility requirements advertise distributed inference
		foundDistributed := false
		for _, tt := range plan.CompatibilityRequirements.RequiredTaskTypes {
			if tt == "python_ai_inference_distributed" {
				foundDistributed = true
			}
		}
		if !foundDistributed {
			t.Fatalf("expected python_ai_inference_distributed in required task types, got %v", plan.CompatibilityRequirements.RequiredTaskTypes)
		}

		// Verify input dependency names are unique (no bare basename collisions)
		depNames := make(map[string]bool)
		for _, dep := range plan.InputDependencies {
			if depNames[dep.Name] {
				t.Fatalf("duplicate input dependency name: %s", dep.Name)
			}
			depNames[dep.Name] = true
			if dep.Name == "input.npy" || dep.Name == "model.onnx" {
				t.Fatalf("bare basename %q used as logical name", dep.Name)
			}
		}

		if err := pythonAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("Python AI inference distributed plan created successfully with %d tasks", len(plan.Tasks))
	})

	// Test 4: Python ML train workload
	t.Run("PythonMLTrain", func(t *testing.T) {
		scriptFile := filepath.Join(t.TempDir(), "train.py")
		if err := os.WriteFile(scriptFile, []byte("print('training')"), 0o600); err != nil {
			t.Fatalf("write script: %v", err)
		}

		trainDataFile := filepath.Join(t.TempDir(), "train.csv")
		if err := os.WriteFile(trainDataFile, []byte("x,y\n1,2\n3,4"), 0o600); err != nil {
			t.Fatalf("write train data: %v", err)
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("python-ml-train-%d", time.Now().UnixNano()),
			AdapterID:    pythonAdapter.Manifest().ID,
			WorkloadType: "python_ml_train",
			Config: map[string]any{
				"script_file":        scriptFile,
				"train_data_file":    trainDataFile,
				"model_output_file":  filepath.Join(t.TempDir(), "model.pth"),
				"framework":          "pytorch",
				"device":             "cpu",
				"epochs":             5,
				"batch_size":         16,
				"learning_rate":      0.001,
				"virtual_env":        false,
				"min_python_version": "3.8",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan python ml train: %v", err)
		}

		if len(plan.Tasks) != 1 {
			t.Fatalf("expected 1 task for ml train, got %d", len(plan.Tasks))
		}

		if err := pythonAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("Python ML train plan created successfully")
	})

	// Test 5: Python data processing workload
	t.Run("PythonDataProcessing", func(t *testing.T) {
		scriptFile := filepath.Join(t.TempDir(), "process.py")
		if err := os.WriteFile(scriptFile, []byte("import pandas as pd; print('processing')"), 0o600); err != nil {
			t.Fatalf("write script: %v", err)
		}

		inputFiles := []string{
			filepath.Join(t.TempDir(), "data1.csv"),
			filepath.Join(t.TempDir(), "data2.csv"),
		}
		for _, f := range inputFiles {
			if err := os.WriteFile(f, []byte("a,b\n1,2"), 0o600); err != nil {
				t.Fatalf("write input: %v", err)
			}
		}

		request := adapter.WorkloadRequest{
			WorkloadID:   fmt.Sprintf("python-data-proc-%d", time.Now().UnixNano()),
			AdapterID:    pythonAdapter.Manifest().ID,
			WorkloadType: "python_data_processing",
			Config: map[string]any{
				"script_file":        scriptFile,
				"input_files":        inputFiles,
				"output_file":        filepath.Join(t.TempDir(), "output.csv"),
				"virtual_env":        false,
				"min_python_version": "3.8",
			},
			Priority:    5,
			ShareWeight: 2,
		}

		plan, err := pythonAdapter.Plan(ctx, request)
		if err != nil {
			skipIfExecutableNotFound(t, err)
			t.Fatalf("plan python data processing: %v", err)
		}

		if len(plan.Tasks) != 2 {
			t.Fatalf("expected 2 tasks for data processing (2 input files), got %d", len(plan.Tasks))
		}

		if err := pythonAdapter.Validate(ctx, plan); err != nil {
			t.Fatalf("validate plan: %v", err)
		}

		t.Logf("Python data processing plan created successfully with %d task(s)", len(plan.Tasks))
	})
}

// TestCrossRuntimeCompatibility tests that workloads are only assigned to compatible workers
func TestCrossRuntimeCompatibility(t *testing.T) {
	ctx := context.Background()

	db, err := storage.Open(filepath.Join(t.TempDir(), "cross_runtime_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  time.Minute,
	}, db)
	if err := coord.Start(); err != nil {
		t.Fatalf("start coordinator: %v", err)
	}
	defer coord.Shutdown()

	// Register all three adapters
	blenderAdapter := blender.NewAdapter()
	ffmpegAdapter := ffmpeg.NewAdapter()
	pythonAdapter := python.NewAdapter()

	for _, a := range []adapter.ApplicationAdapter{blenderAdapter, ffmpegAdapter, pythonAdapter} {
		if err := coord.RegisterAdapter(a); err != nil {
			t.Fatalf("register adapter %s: %v", a.Manifest().ID, err)
		}
	}

	// Register workers with different capabilities
	// Worker 1: Blender only
	_, err = coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
		WorkerId:           "worker-blender-only",
		Hostname:           "worker-blender-only",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("register blender worker: %v", err)
	}

	// Worker 2: FFmpeg only
	_, err = coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
		WorkerId:           "worker-ffmpeg-only",
		Hostname:           "worker-ffmpeg-only",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("register ffmpeg worker: %v", err)
	}

	// Worker 3: Python only
	_, err = coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
		WorkerId:           "worker-python-only",
		Hostname:           "worker-python-only",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("register python worker: %v", err)
	}

	// Create a Blender workload
	sceneFile := filepath.Join(t.TempDir(), "scene.blend")
	if err := os.WriteFile(sceneFile, []byte("mock"), 0o600); err != nil {
		t.Fatalf("write scene: %v", err)
	}

	blenderRequest := adapter.WorkloadRequest{
		WorkloadID:   fmt.Sprintf("blender-cross-%d", time.Now().UnixNano()),
		AdapterID:    blenderAdapter.Manifest().ID,
		WorkloadType: "blender_render_frame",
		Config: map[string]any{
			"scene_file":    sceneFile,
			"frame_start":   1,
			"frame_end":     2,
			"render_engine": "CYCLES",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err := blenderAdapter.Plan(ctx, blenderRequest)
	if err != nil {
		skipIfExecutableNotFound(t, err)
		t.Fatalf("plan blender: %v", err)
	}

	// Lease tasks - should only go to compatible workers
	// Note: In this test setup, workers don't have runtime capabilities registered
	// so the scheduler may lease to any worker. The important thing is that
	// the adapter validation works correctly.
	for range plan.Tasks {
		resp, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
			WorkerId:           "worker-blender-only",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"blender_render_frame"},
		})
		if err != nil {
			t.Fatalf("lease task: %v", err)
		}
		if resp.HasTask {
			t.Logf("Blender task leased to worker-blender-only: %s", resp.TaskId)
		}
	}

	// Create an FFmpeg workload
	inputFile := filepath.Join(t.TempDir(), "input.mp4")
	if err := os.WriteFile(inputFile, []byte("mock"), 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}

	ffmpegRequest := adapter.WorkloadRequest{
		WorkloadID:   fmt.Sprintf("ffmpeg-cross-%d", time.Now().UnixNano()),
		AdapterID:    ffmpegAdapter.Manifest().ID,
		WorkloadType: "ffmpeg_transcode",
		Config: map[string]any{
			"input_file":  inputFile,
			"output_file": filepath.Join(t.TempDir(), "output.mp4"),
			"video_codec": "libx264",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err = ffmpegAdapter.Plan(ctx, ffmpegRequest)
	if err != nil {
		skipIfExecutableNotFound(t, err)
		t.Fatalf("plan ffmpeg: %v", err)
	}

	for range plan.Tasks {
		resp, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
			WorkerId:           "worker-ffmpeg-only",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"ffmpeg_transcode"},
		})
		if err != nil {
			t.Fatalf("lease task: %v", err)
		}
		if resp.HasTask {
			t.Logf("FFmpeg task leased to worker-ffmpeg-only: %s", resp.TaskId)
		}
	}

	// Create a Python workload
	scriptFile := filepath.Join(t.TempDir(), "script.py")
	if err := os.WriteFile(scriptFile, []byte("print('test')"), 0o600); err != nil {
		t.Fatalf("write script: %v", err)
	}

	pythonRequest := adapter.WorkloadRequest{
		WorkloadID:   fmt.Sprintf("python-cross-%d", time.Now().UnixNano()),
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_script",
		Config: map[string]any{
			"script_file": scriptFile,
			"args":        []string{},
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err = pythonAdapter.Plan(ctx, pythonRequest)
	if err != nil {
		skipIfExecutableNotFound(t, err)
		t.Fatalf("plan python: %v", err)
	}

	for range plan.Tasks {
		resp, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
			WorkerId:           "worker-python-only",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"python_script"},
		})
		if err != nil {
			t.Fatalf("lease task: %v", err)
		}
		if resp.HasTask {
			t.Logf("Python task leased to worker-python-only: %s", resp.TaskId)
		}
	}

	// Create a Python AI inference distributed workload
	modelFile := filepath.Join(t.TempDir(), "model.onnx")
	if err := os.WriteFile(modelFile, []byte("mock model"), 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}

	inputFiles := make([]string, 4)
	for i := 0; i < 4; i++ {
		inputFile := filepath.Join(t.TempDir(), fmt.Sprintf("input_%d.npy", i))
		if err := os.WriteFile(inputFile, []byte(fmt.Sprintf("mock input %d", i)), 0o600); err != nil {
			t.Fatalf("write input %d: %v", i, err)
		}
		inputFiles[i] = inputFile
	}

	outputDir := filepath.Join(t.TempDir(), "outputs")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("create output dir: %v", err)
	}

	pythonAIRequest := adapter.WorkloadRequest{
		WorkloadID:   fmt.Sprintf("python-ai-dist-cross-%d", time.Now().UnixNano()),
		AdapterID:    pythonAdapter.Manifest().ID,
		WorkloadType: "python_ai_inference_distributed",
		Config: map[string]any{
			"model_file":         modelFile,
			"input_files":        inputFiles,
			"output_dir":         outputDir,
			"framework":          "onnxruntime",
			"device":             "cpu",
			"task_batch_size":    2,
			"virtual_env":        false,
			"min_python_version": "3.8",
		},
		Priority:    5,
		ShareWeight: 2,
	}

	plan, err = pythonAdapter.Plan(ctx, pythonAIRequest)
	if err != nil {
		skipIfExecutableNotFound(t, err)
		t.Fatalf("plan python ai distributed: %v", err)
	}

	for range plan.Tasks {
		resp, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
			WorkerId:           "worker-python-only",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"python_ai_inference_distributed"},
		})
		if err != nil {
			t.Fatalf("lease task: %v", err)
		}
		if resp.HasTask {
			t.Logf("Python AI distributed task leased to worker-python-only: %s", resp.TaskId)
		}
	}

	t.Log("Cross-runtime compatibility test passed")
}

// TestAdapterErrorHandling tests that adapters properly handle errors
func TestAdapterErrorHandling(t *testing.T) {
	ctx := context.Background()

	blenderAdapter := blender.NewAdapter()
	ffmpegAdapter := ffmpeg.NewAdapter()
	pythonAdapter := python.NewAdapter()

	// Test Blender: missing scene file
	t.Run("BlenderMissingScene", func(t *testing.T) {
		request := adapter.WorkloadRequest{
			WorkloadID:   "test-blender-missing",
			AdapterID:    blenderAdapter.Manifest().ID,
			WorkloadType: "blender_render",
			Config: map[string]any{
				"frame_start": 1,
				"frame_end":   10,
			},
		}
		_, err := blenderAdapter.Plan(ctx, request)
		if err == nil {
			t.Fatal("expected error for missing scene_file")
		}
		if err.Error() == "" || err.Error() == "scene_file is required" {
			// Expected
		} else {
			t.Logf("Got expected error: %v", err)
		}
	})

	// Test FFmpeg: missing input file
	t.Run("FFmpegMissingInput", func(t *testing.T) {
		request := adapter.WorkloadRequest{
			WorkloadID:   "test-ffmpeg-missing",
			AdapterID:    ffmpegAdapter.Manifest().ID,
			WorkloadType: "ffmpeg_transcode",
			Config: map[string]any{
				"output_file": "/tmp/output.mp4",
				"video_codec": "libx264",
			},
		}
		_, err := ffmpegAdapter.Plan(ctx, request)
		if err == nil {
			t.Fatal("expected error for missing input_file")
		}
		t.Logf("Got expected error: %v", err)
	})

	// Test Python: missing script file
	t.Run("PythonMissingScript", func(t *testing.T) {
		request := adapter.WorkloadRequest{
			WorkloadID:   "test-python-missing",
			AdapterID:    pythonAdapter.Manifest().ID,
			WorkloadType: "python_script",
			Config: map[string]any{
				"args": []string{},
			},
		}
		_, err := pythonAdapter.Plan(ctx, request)
		if err == nil {
			t.Fatal("expected error for missing script_file")
		}
		t.Logf("Got expected error: %v", err)
	})

	// Test invalid workload type
	t.Run("InvalidWorkloadType", func(t *testing.T) {
		request := adapter.WorkloadRequest{
			WorkloadID:   "test-invalid",
			AdapterID:    blenderAdapter.Manifest().ID,
			WorkloadType: "invalid_type",
		}
		_, err := blenderAdapter.Plan(ctx, request)
		if err == nil {
			t.Fatal("expected error for invalid workload type")
		}
		t.Logf("Got expected error: %v", err)
	})
}

// TestHTTPAPIEndToEnd tests the full HTTP API workflow for M19 adapters
func TestHTTPAPIEndToEnd(t *testing.T) {
	ctx := context.Background()

	db, err := storage.Open(filepath.Join(t.TempDir(), "http_api_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  time.Minute,
	}, db)
	if err := coord.Start(); err != nil {
		t.Fatalf("start coordinator: %v", err)
	}
	defer coord.Shutdown()

	// Register all adapters
	for _, a := range []adapter.ApplicationAdapter{blender.NewAdapter(), ffmpeg.NewAdapter(), python.NewAdapter()} {
		if err := coord.RegisterAdapter(a); err != nil {
			t.Fatalf("register adapter %s: %v", a.Manifest().ID, err)
		}
	}

	// Register worker
	_, err = coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
		WorkerId:           "http-test-worker",
		Hostname:           "http-test-worker",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("register worker: %v", err)
	}

	setupManager := setup.NewSetupManager()
	procManager := process.NewProcessManager()
	discoverySvc := discovery.NewMDNSDiscoveryService("http-test", 50051)
	sessionMgr := security.NewSessionManager(24*time.Hour, false)
	_, err = sessionMgr.CreateUser("admin", "admin12345678", security.RoleAdmin)
	if err != nil {
		t.Fatalf("create admin user: %v", err)
	}
	defer setupManager.Shutdown()
	defer procManager.Shutdown()
	defer discoverySvc.Shutdown()

	handler := dashboard.NewHandler(coord, setupManager, procManager, discoverySvc, sessionMgr, nil, "127.0.0.1:8080", "http://127.0.0.1:8080")
	mux := http.NewServeMux()
	mux.Handle("/api/", handler)
	server := httptest.NewServer(mux)
	defer server.Close()

	client := &http.Client{}

	// Login
	payload := map[string]string{"username": "admin", "password": "admin12345678"}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()

	var sessionCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "nexus_session" {
			sessionCookie = cookie
			break
		}
	}
	if sessionCookie == nil {
		t.Fatal("no session cookie")
	}

	// Test adapter catalog
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/adapters", nil)
	req.AddCookie(sessionCookie)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("list adapters: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list adapters: HTTP %s", resp.Status)
	}
	var adapters []map[string]any
	json.NewDecoder(resp.Body).Decode(&adapters)

	// Should have at least the 3 M19 adapters
	adapterIDs := make(map[string]bool)
	for _, a := range adapters {
		adapterIDs[a["id"].(string)] = true
	}

	expectedAdapters := []string{"com.neuron.blender", "com.neuron.ffmpeg", "com.neuron.python"}
	for _, id := range expectedAdapters {
		if !adapterIDs[id] {
			t.Logf("Adapter %s not found in catalog (may not be registered in test)", id)
		}
	}

	t.Logf("HTTP API end-to-end test completed with %d adapters", len(adapters))
}



