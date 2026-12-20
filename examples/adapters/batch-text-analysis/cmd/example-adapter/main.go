// Command example-adapter demonstrates the NEXUS adapter SDK using the batch
// text analysis adapter.
//
// Plan mode (default) plans a workload locally and prints the plan as JSON:
//
//	example-adapter -dir ./sample_data -recursive
//
// Submit mode submits the workload to a running coordinator HTTP API and polls
// until it reaches a terminal state:
//
//	example-adapter -mode submit -dir ./sample_data -coordinator http://127.0.0.1:8080
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	batchtext "github.com/VivekRay19/NEURON/examples/adapters/batch-text-analysis"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

func main() {
	mode := flag.String("mode", "plan", "Mode: plan or submit")
	inputDir := flag.String("dir", "sample_data", "Directory containing text files")
	pattern := flag.String("pattern", "*.txt", "File glob pattern")
	recursive := flag.Bool("recursive", false, "Scan subdirectories")
	coordinatorURL := flag.String("coordinator", "http://127.0.0.1:8080", "Coordinator HTTP base URL")
	workloadID := flag.String("workload", "", "Workload ID (generated when empty)")
	pollInterval := flag.Duration("poll", time.Second, "Status poll interval")
	flag.Parse()

	absoluteDir, err := filepath.Abs(*inputDir)
	if err != nil {
		fatalf("resolve input directory: %v", err)
	}

	id := *workloadID
	if id == "" {
		id = fmt.Sprintf("batch-text-analysis-%d", time.Now().Unix())
	}

	request := adapter.WorkloadRequest{
		WorkloadID:   id,
		AdapterID:    batchtext.NewAdapter().Manifest().ID,
		WorkloadType: "batch-text-analysis",
		Config: map[string]any{
			"input_directory":        absoluteDir,
			"file_pattern":           *pattern,
			"include_subdirectories": *recursive,
			"analysis_types":         []string{"word_count", "char_freq", "line_count"},
			"min_word_length":        1,
			"case_sensitive":         false,
		},
		Priority:    5,
		ShareWeight: 1,
		CreatedAt:   time.Now(),
	}

	switch strings.ToLower(*mode) {
	case "plan":
		planWorkload(request)
	case "submit":
		submitWorkload(request, *coordinatorURL, *pollInterval)
	default:
		fatalf("unknown mode %q (expected plan or submit)", *mode)
	}
}

func planWorkload(request adapter.WorkloadRequest) {
	applicationAdapter := batchtext.NewAdapter()
	plan, err := applicationAdapter.Plan(context.Background(), request)
	if err != nil {
		fatalf("plan workload: %v", err)
	}
	if err := plan.Validate(); err != nil {
		fatalf("validate plan: %v", err)
	}
	if err := applicationAdapter.Validate(context.Background(), plan); err != nil {
		fatalf("adapter validate: %v", err)
	}

	encoded, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		fatalf("encode plan: %v", err)
	}
	fmt.Printf("Planned %d tasks for workload %s\n", len(plan.Tasks), plan.WorkloadID)
	fmt.Println(string(encoded))
}

func submitWorkload(request adapter.WorkloadRequest, coordinatorURL string, pollInterval time.Duration) {
	baseURL := strings.TrimRight(coordinatorURL, "/")
	body, err := json.Marshal(request)
	if err != nil {
		fatalf("encode request: %v", err)
	}

	resp, err := http.Post(baseURL+"/api/adapters/workloads", "application/json", bytes.NewReader(body))
	if err != nil {
		fatalf("submit workload: %v", err)
	}
	defer resp.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		fatalf("submit workload: HTTP %s: %s", resp.Status, strings.TrimSpace(string(responseBody)))
	}
	fmt.Printf("Submitted workload %s\n", request.WorkloadID)

	statusURL := fmt.Sprintf("%s/api/workloads/%s", baseURL, request.WorkloadID)
	deadline := time.Now().Add(10 * time.Minute)
	for time.Now().Before(deadline) {
		workload, err := getWorkload(statusURL)
		if err != nil {
			fatalf("read workload status: %v", err)
		}
		fmt.Printf("status=%s tasks=%d/%d failed=%d\n", workload.Status, workload.CompletedTasks, workload.TotalTasks, workload.FailedTasks)
		if workload.Status == adapter.WorkloadStateCompleted ||
			workload.Status == adapter.WorkloadStatePartial ||
			workload.Status == adapter.WorkloadStateFailed ||
			workload.Status == adapter.WorkloadStateCancelled {
			result, err := getResult(baseURL, request.WorkloadID)
			if err != nil {
				fatalf("read workload result: %v", err)
			}
			encoded, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(encoded))
			return
		}
		time.Sleep(pollInterval)
	}
	fatalf("timed out waiting for workload %s", request.WorkloadID)
}

func getWorkload(url string) (adapter.ActiveWorkload, error) {
	var workload adapter.ActiveWorkload
	resp, err := http.Get(url)
	if err != nil {
		return workload, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return workload, fmt.Errorf("HTTP %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return workload, json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&workload)
}

func getResult(baseURL, workloadID string) (adapter.ApplicationResult, error) {
	var result adapter.ApplicationResult
	resp, err := http.Get(fmt.Sprintf("%s/api/workloads/%s/result", baseURL, workloadID))
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return result, fmt.Errorf("HTTP %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return result, json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&result)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}

