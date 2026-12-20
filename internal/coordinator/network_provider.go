package coordinator

import (
	"github.com/VivekRay19/NEURON/internal/interfaces"
)

// WorkerProviderImpl implements interfaces.WorkerProvider using the coordinator's WorkerRegistry.
type WorkerProviderImpl struct {
	registry *WorkerRegistry
}

// NewWorkerProvider creates a new WorkerProviderImpl.
func NewWorkerProvider(registry *WorkerRegistry) *WorkerProviderImpl {
	return &WorkerProviderImpl{registry: registry}
}

// GetOnlineWorkers returns all online workers with minimal info for network monitoring.
func (wp *WorkerProviderImpl) GetOnlineWorkers() []*interfaces.WorkerInfo {
	workers := wp.registry.GetOnlineWorkers()
	result := make([]*interfaces.WorkerInfo, 0, len(workers))
	for _, w := range workers {
		w.mu.RLock()
		result = append(result, &interfaces.WorkerInfo{
			ID:             w.ID,
			CPUUtilization: w.CPUUtilization,
		})
		w.mu.RUnlock()
	}
	return result
}

