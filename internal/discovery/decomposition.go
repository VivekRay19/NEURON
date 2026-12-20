package discovery

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// DecompositionTask represents a single decomposed task
type DecompositionTask struct {
	TaskID            string
	InputPartition    PartitionInfo
	OutputExpectation OutputInfo
	RequiredResources ResourceRequirements
	Dependencies      []string
	Retryable         bool
	Checkpointable    bool
	EstimatedDuration time.Duration
	Priority          int
}

// PartitionInfo describes a single input partition
type PartitionInfo struct {
	PartitionID     string
	Scheme          PartitioningScheme
	StartOffset     int64
	EndOffset       int64
	SizeBytes       int64
	Metadata        map[string]string
	RequiresShuffle bool
}

// OutputInfo describes expected output for a task
type OutputInfo struct {
	PartitionID    string
	Scheme         AggregationScheme
	ExpectedSizeMB int64
	Format         string
	RequiresMerge  bool
}

// DecompositionEngine handles workload decomposition analysis
type DecompositionEngine struct {
	mu       sync.RWMutex
	cache    map[string]*DecompositionPlan
	cacheTTL time.Duration
}

// NewDecompositionEngine creates a new decomposition engine
func NewDecompositionEngine() *DecompositionEngine {
	return &DecompositionEngine{
		cache:    make(map[string]*DecompositionPlan),
		cacheTTL: 5 * time.Minute,
	}
}

// GetDecompositionStrategies returns supported strategies for a workload type
func (de *DecompositionEngine) GetDecompositionStrategies(workloadType string, manifest *adapter.AdapterManifest) []DecompositionStrategy {
	var strategies []DecompositionStrategy

	switch workloadType {
	case "video_rendering":
		strategies = append(strategies, StrategyFrameBasedRendering, StrategyTileBasedRendering)
	case "3d_rendering":
		strategies = append(strategies, StrategyTileBasedRendering, StrategyFrameBasedRendering)
	case "video":
		strategies = append(strategies, StrategyFrameBasedRendering)
	case "ai_inference":
		strategies = append(strategies, StrategyDataParallel, StrategyBatchProcessing, StrategyModelParallel)
	case "ai_training":
		strategies = append(strategies, StrategyDataParallel, StrategyModelParallel, StrategyPipelineParallel)
	case "data_processing":
		strategies = append(strategies, StrategyDataParallel, StrategyChunkBased, StrategyMapReduce)
	case "code_execution":
		strategies = append(strategies, StrategyBatchProcessing, StrategyPipeline)
	case "document_processing":
		strategies = append(strategies, StrategyChunkBased)
	case "batch_processing":
		strategies = append(strategies, StrategyBatchProcessing, StrategyChunkBased)
	case "monte_carlo":
		strategies = append(strategies, StrategyMonteCarlo)
	case "image_processing":
		strategies = append(strategies, StrategyTileBasedRendering, StrategyDataParallel)
	default:
		strategies = append(strategies, StrategyBatchProcessing)
	}

	// Filter by adapter support
	var supported []DecompositionStrategy
	for _, s := range strategies {
		if de.adapterSupportsStrategy(manifest, s) {
			supported = append(supported, s)
		}
	}

	return supported
}

// CanDecompose checks if a workload can be decomposed
func (de *DecompositionEngine) CanDecompose(workloadType string, manifest *adapter.AdapterManifest) bool {
	strategies := de.GetDecompositionStrategies(workloadType, manifest)
	return len(strategies) > 0
}

// GetDecompositionPlan generates a detailed decomposition plan
func (de *DecompositionEngine) GetDecompositionPlan(
	ctx context.Context,
	app *DiscoveredApplication,
	reg *adapter.RegisteredAdapter,
) *DecompositionPlan {
	cacheKey := app.ExecutablePath + ":" + reg.Manifest.ID + ":" + reg.Manifest.Version

	de.mu.RLock()
	if cached, ok := de.cache[cacheKey]; ok && time.Since(cached.GeneratedAt) < de.cacheTTL {
		de.mu.RUnlock()
		return cached
	}
	de.mu.RUnlock()

	workloadType := getWorkloadTypeForCategory(app.Category)
	strategies := de.GetDecompositionStrategies(workloadType, &reg.Manifest)

	dp := &DecompositionPlan{
		Supported:         len(strategies) > 0,
		Strategies:        strategies,
		IndependenceLevel: 0.5,
		RetrySafe:         false,
		Checkpointable:    false,
		GeneratedAt:       time.Now(),
		Constraints:       []string{},
		Assumptions:       []string{},
	}

	if len(strategies) == 0 {
		dp.Constraints = append(dp.Constraints, "No supported decomposition strategies for workload type: "+workloadType)
		de.cachePlan(cacheKey, dp)
		return dp
	}

	// Select best strategy
	dp.SelectedStrategy = de.selectBestStrategy(strategies, app, &reg.Manifest)
	dp.TaskCount = de.estimateTaskCount(app, dp.SelectedStrategy, &reg.Manifest)
	dp.InputPartitioning = de.getPartitioningScheme(dp.SelectedStrategy)
	dp.OutputAggregation = de.getAggregationScheme(dp.SelectedStrategy)
	dp.RetrySafe = de.isRetrySafe(dp.SelectedStrategy)
	dp.Checkpointable = de.isCheckpointable(dp.SelectedStrategy, &reg.Manifest)
	dp.DeterministicAggregation = de.isDeterministicAggregation(dp.SelectedStrategy)
	dp.EstimatedOverhead = de.estimateOverhead(dp.SelectedStrategy)
	dp.EstimatedTaskCount = dp.TaskCount
	dp.InputPartitioningDetails = de.getPartitioningDetails(dp.SelectedStrategy, app)
	dp.OutputAggregationDetails = de.getAggregationDetails(dp.SelectedStrategy, app)
	dp.Tasks = de.generateTasks(app, dp.SelectedStrategy, dp.TaskCount, &reg.Manifest)
	dp.IndependenceLevel = de.calculateIndependenceLevel(dp.SelectedStrategy)
	dp.Constraints = de.identifyConstraints(app, dp.SelectedStrategy, &reg.Manifest)
	dp.Assumptions = de.identifyAssumptions(app, dp.SelectedStrategy)

	de.cachePlan(cacheKey, dp)
	return dp
}

func (de *DecompositionEngine) cachePlan(key string, plan *DecompositionPlan) {
	de.mu.Lock()
	defer de.mu.Unlock()
	de.cache[key] = plan
}

// selectBestStrategy selects the most appropriate decomposition strategy
func (de *DecompositionEngine) selectBestStrategy(strategies []DecompositionStrategy, app *DiscoveredApplication, manifest *adapter.AdapterManifest) DecompositionStrategy {
	// Prefer strategies that the adapter explicitly supports
	for _, s := range strategies {
		if de.adapterExplicitlySupports(manifest, s) {
			return s
		}
	}

	// Default priority order based on workload type
	workloadType := getWorkloadTypeForCategory(app.Category)
	switch workloadType {
	case "video_rendering", "video":
		return StrategyFrameBasedRendering
	case "3d_rendering":
		return StrategyTileBasedRendering
	case "ai_inference", "ai_training":
		return StrategyDataParallel
	case "data_processing":
		return StrategyDataParallel
	case "code_execution":
		return StrategyBatchProcessing
	case "document_processing":
		return StrategyChunkBased
	case "monte_carlo":
		return StrategyMonteCarlo
	default:
		return StrategyBatchProcessing
	}
}

func (de *DecompositionEngine) adapterExplicitlySupports(manifest *adapter.AdapterManifest, strategy DecompositionStrategy) bool {
	for _, cap := range manifest.RequiredCapabilities {
		if strings.EqualFold(cap, string(strategy)) {
			return true
		}
	}
	return false
}

func (de *DecompositionEngine) adapterSupportsStrategy(manifest *adapter.AdapterManifest, strategy DecompositionStrategy) bool {
	// Check explicit support
	if de.adapterExplicitlySupports(manifest, strategy) {
		return true
	}

	// Default allow common strategies
	switch strategy {
	case StrategyBatchProcessing, StrategyDataParallel, StrategyChunkBased:
		return true
	case StrategyTileBasedRendering, StrategyFrameBasedRendering:
		// Require GPU or rendering capabilities
		for _, cap := range manifest.RequiredCapabilities {
			if strings.Contains(strings.ToLower(cap), "gpu") ||
				strings.Contains(strings.ToLower(cap), "render") ||
				strings.Contains(strings.ToLower(cap), "cuda") {
				return true
			}
		}
		return false
	case StrategyMonteCarlo:
		return true
	case StrategyMapReduce:
		for _, cap := range manifest.RequiredCapabilities {
			if strings.Contains(strings.ToLower(cap), "mapreduce") ||
				strings.Contains(strings.ToLower(cap), "hadoop") ||
				strings.Contains(strings.ToLower(cap), "spark") {
				return true
			}
		}
		return false
	case StrategyModelParallel, StrategyPipelineParallel:
		for _, cap := range manifest.RequiredCapabilities {
			if strings.Contains(strings.ToLower(cap), "model_parallel") ||
				strings.Contains(strings.ToLower(cap), "pipeline_parallel") ||
				strings.Contains(strings.ToLower(cap), "distributed_training") {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func (de *DecompositionEngine) estimateTaskCount(app *DiscoveredApplication, strategy DecompositionStrategy, manifest *adapter.AdapterManifest) int {
	baseCount := 4

	switch strategy {
	case StrategyTileBasedRendering:
		// Estimate based on resolution/complexity
		baseCount = 16
	case StrategyFrameBasedRendering:
		// Estimate based on frame count
		baseCount = 30
	case StrategyDataParallel:
		baseCount = 8
	case StrategyChunkBased:
		baseCount = 8
	case StrategyBatchProcessing:
		baseCount = 4
	case StrategyMonteCarlo:
		baseCount = 32
	case StrategyMapReduce:
		baseCount = 16
	case StrategyModelParallel, StrategyPipelineParallel:
		baseCount = 4
	}

	// Adjust based on process count
	if len(app.Processes) > 0 {
		baseCount = max(baseCount, len(app.Processes))
	}

	// Cap at reasonable maximum
	return min(baseCount, 256)
}

func (de *DecompositionEngine) getPartitioningScheme(strategy DecompositionStrategy) PartitioningScheme {
	switch strategy {
	case StrategyTileBasedRendering:
		return PartitioningByTile
	case StrategyFrameBasedRendering:
		return PartitioningByFrame
	case StrategyDataParallel:
		return PartitioningByChunk
	case StrategyChunkBased:
		return PartitioningByChunk
	case StrategyBatchProcessing:
		return PartitioningByFile
	case StrategyMonteCarlo:
		return PartitioningBySample
	case StrategyMapReduce:
		return PartitioningByChunk
	case StrategyModelParallel:
		return PartitioningByChunk
	case StrategyPipelineParallel:
		return PartitioningByChunk
	default:
		return PartitioningNone
	}
}

func (de *DecompositionEngine) getAggregationScheme(strategy DecompositionStrategy) AggregationScheme {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering:
		return AggregationComposite
	case StrategyDataParallel:
		return AggregationMerge
	case StrategyChunkBased:
		return AggregationConcat
	case StrategyMapReduce:
		return AggregationReduce
	case StrategyBatchProcessing:
		return AggregationMerge
	case StrategyMonteCarlo:
		return AggregationReduce
	case StrategyModelParallel, StrategyPipelineParallel:
		return AggregationMerge
	default:
		return AggregationNone
	}
}

func (de *DecompositionEngine) isRetrySafe(strategy DecompositionStrategy) bool {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering,
		StrategyDataParallel, StrategyChunkBased,
		StrategyMonteCarlo, StrategyBatchProcessing,
		StrategyMapReduce:
		return true
	case StrategyModelParallel, StrategyPipelineParallel:
		return false // Model/pipeline parallel typically not retry-safe without checkpointing
	default:
		return false
	}
}

func (de *DecompositionEngine) isCheckpointable(strategy DecompositionStrategy, manifest *adapter.AdapterManifest) bool {
	// Check if adapter supports checkpointing
	for _, cap := range manifest.RequiredCapabilities {
		if strings.Contains(strings.ToLower(cap), "checkpoint") {
			return true
		}
	}

	// Default checkpointable strategies
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering,
		StrategyDataParallel, StrategyChunkBased,
		StrategyMonteCarlo:
		return true
	default:
		return false
	}
}

func (de *DecompositionEngine) isDeterministicAggregation(strategy DecompositionStrategy) bool {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering,
		StrategyDataParallel, StrategyChunkBased,
		StrategyMapReduce:
		return true
	case StrategyMonteCarlo:
		return true // Statistical aggregation is deterministic
	default:
		return false
	}
}

func (de *DecompositionEngine) estimateOverhead(strategy DecompositionStrategy) float64 {
	switch strategy {
	case StrategyTileBasedRendering:
		return 0.15 // 15% overhead for tile management
	case StrategyFrameBasedRendering:
		return 0.10
	case StrategyDataParallel:
		return 0.10
	case StrategyChunkBased:
		return 0.05
	case StrategyBatchProcessing:
		return 0.05
	case StrategyMonteCarlo:
		return 0.02
	case StrategyMapReduce:
		return 0.20 // Higher overhead for shuffle/sort
	case StrategyModelParallel:
		return 0.25
	case StrategyPipelineParallel:
		return 0.15
	default:
		return 0.10
	}
}

func (de *DecompositionEngine) getPartitioningDetails(strategy DecompositionStrategy, app *DiscoveredApplication) PartitioningDetails {
	scheme := de.getPartitioningScheme(strategy)
	taskCount := de.estimateTaskCount(app, strategy, nil)

	partitionSize := int64(100 * 1024 * 1024) // 100MB default
	if app.TotalMemoryPercent > 0 {
		// Estimate based on memory usage
		partitionSize = int64(app.TotalMemoryPercent * 1024 * 1024 * 100 / float64(taskCount))
	}

	return PartitioningDetails{
		Scheme:              scheme,
		PartitionCount:      taskCount,
		PartitionSizeBytes:  partitionSize,
		PartitionOverheadMs: 50.0,
		Dependencies:        []string{},
		RequiresShuffle:     strategy == StrategyMapReduce,
	}
}

func (de *DecompositionEngine) getAggregationDetails(strategy DecompositionStrategy, app *DiscoveredApplication) AggregationDetails {
	scheme := de.getAggregationScheme(strategy)

	return AggregationDetails{
		Scheme:              scheme,
		AggregationTimeMs:   100.0,
		IntermediateSizeMB:  100,
		FinalOutputSizeMB:   500,
		RequiresCoordinator: true,
	}
}

func (de *DecompositionEngine) generateTasks(app *DiscoveredApplication, strategy DecompositionStrategy, taskCount int, manifest *adapter.AdapterManifest) []DecompositionTask {
	tasks := make([]DecompositionTask, 0, taskCount)
	partitioning := de.getPartitioningScheme(strategy)

	for i := 0; i < taskCount; i++ {
		task := DecompositionTask{
			TaskID:         app.ID + "-task-" + string(rune('a'+i%26)) + string(rune('0'+i/26)),
			InputPartition: de.createPartitionInfo(i, taskCount, partitioning),
			OutputExpectation: OutputInfo{
				PartitionID:    "out-" + string(rune('a'+i%26)),
				Scheme:         de.getAggregationScheme(strategy),
				ExpectedSizeMB: 100,
				Format:         "binary",
				RequiresMerge:  true,
			},
			RequiredResources: ResourceRequirements{
				CPUCores:    1.0,
				MemoryBytes: 1024 * 1024 * 1024, // 1GB default
			},
			Dependencies:      []string{},
			Retryable:         de.isRetrySafe(strategy),
			Checkpointable:    de.isCheckpointable(strategy, manifest),
			EstimatedDuration: 3600 * time.Second, // 1 hour default
			Priority:          0,
		}
		tasks = append(tasks, task)
	}

	return tasks
}

func (de *DecompositionEngine) createPartitionInfo(index, total int, scheme PartitioningScheme) PartitionInfo {
	return PartitionInfo{
		PartitionID:     "part-" + string(rune('a'+index%26)),
		Scheme:          scheme,
		StartOffset:     int64(index) * 1024 * 1024 * 100,
		EndOffset:       int64(index+1) * 1024 * 1024 * 100,
		SizeBytes:       1024 * 1024 * 100,
		Metadata:        map[string]string{"index": string(rune('0' + index))},
		RequiresShuffle: scheme == PartitioningByChunk && total > 1,
	}
}

func (de *DecompositionEngine) calculateIndependenceLevel(strategy DecompositionStrategy) float64 {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering,
		StrategyMonteCarlo, StrategyBatchProcessing:
		return 0.95 // Highly independent tasks
	case StrategyDataParallel, StrategyChunkBased:
		return 0.85
	case StrategyMapReduce:
		return 0.60 // Map phase independent, reduce phase dependent
	case StrategyModelParallel, StrategyPipelineParallel:
		return 0.30 // Pipeline stages dependent
	default:
		return 0.50
	}
}

func (de *DecompositionEngine) identifyConstraints(app *DiscoveredApplication, strategy DecompositionStrategy, manifest *adapter.AdapterManifest) []string {
	var constraints []string

	if !de.adapterExplicitlySupports(manifest, strategy) {
		constraints = append(constraints, "Adapter does not explicitly support "+string(strategy)+" strategy")
	}

	if strategy == StrategyTileBasedRendering || strategy == StrategyFrameBasedRendering {
		hasGPU := false
		for _, cap := range manifest.RequiredCapabilities {
			if strings.Contains(strings.ToLower(cap), "gpu") || strings.Contains(strings.ToLower(cap), "cuda") {
				hasGPU = true
				break
			}
		}
		if !hasGPU {
			constraints = append(constraints, "Rendering strategies typically require GPU support")
		}
	}

	if strategy == StrategyModelParallel || strategy == StrategyPipelineParallel {
		constraints = append(constraints, "Distributed training strategies require explicit adapter support")
		constraints = append(constraints, "Not retry-safe without checkpointing support")
	}

	if len(app.Processes) == 0 {
		constraints = append(constraints, "No running processes found for workload characterization")
	}

	return constraints
}

func (de *DecompositionEngine) identifyAssumptions(app *DiscoveredApplication, strategy DecompositionStrategy) []string {
	var assumptions []string

	assumptions = append(assumptions, "Workload can be partitioned into "+string(de.getPartitioningScheme(strategy))+" partitions")
	assumptions = append(assumptions, "Task independence level estimated at "+string(rune('0'+int(de.calculateIndependenceLevel(strategy)*100)))+"%")
	assumptions = append(assumptions, "Aggregation method: "+string(de.getAggregationScheme(strategy)))

	if strategy == StrategyMonteCarlo {
		assumptions = append(assumptions, "Samples are statistically independent")
	}

	if strategy == StrategyDataParallel {
		assumptions = append(assumptions, "Data can be evenly partitioned without significant skew")
	}

	return assumptions
}

// Helper function
func getWorkloadTypeForCategory(category ApplicationCategory) string {
	categoryToWorkload := map[ApplicationCategory]string{
		CategoryIDE:            "code_execution",
		CategoryDevelopment:    "code_execution",
		CategoryBrowser:        "web_browsing",
		CategoryVideo:          "video_rendering",
		Category3D:             "3d_rendering",
		CategoryAI:             "ai_inference",
		CategoryDataProcessing: "data_processing",
		CategoryOffice:         "document_processing",
		CategoryCommunication:  "communication",
		CategoryGaming:         "gaming",
		CategorySystem:         "system",
	}
	if wt, ok := categoryToWorkload[category]; ok {
		return wt
	}
	return "unknown"
}

