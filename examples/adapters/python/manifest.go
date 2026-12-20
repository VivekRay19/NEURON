package python

import (
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// Manifest returns the Python adapter manifest.
func Manifest() adapter.AdapterManifest {
	return adapter.AdapterManifest{
		ID:            "com.neuron.python",
		Name:          "Python",
		Version:       "1.0.0",
		Description:   "Python runtime adapter for distributed Python execution and AI/ML workloads",
		Publisher:     "NEURON",
		SupportedOS:   []string{"windows", "linux", "darwin"},
		SupportedArch: []string{"amd64", "arm64"},
		SupportedApplications: []adapter.ApplicationIdentity{
			{
				ID:          "python",
				DisplayName: "Python",
				Executable:  "python",
				Version:     "",
			},
			{
				ID:          "python3",
				DisplayName: "Python 3",
				Executable:  "python3",
				Version:     "",
			},
		},
		SupportedWorkloadTypes: []string{
			"python_script",
			"python_batch",
			"python_ai_inference",
			"python_ai_inference_distributed",
			"python_ml_train",
			"python_data_processing",
		},
		RequiredCapabilities: []string{
			"python_script",
			"python_batch",
			"python_ai_inference",
			"python_ai_inference_distributed",
			"python_ml_train",
			"python_data_processing",
		},
		RequiredPermissions: []string{},
		ResourceRequirements: &adapter.ResourceRequirements{
			CPUCores:             1,
			MemoryBytes:          1 * 1024 * 1024 * 1024, // 1GB
			DiskBytes:            2 * 1024 * 1024 * 1024, // 2GB
			GPUCount:             0,
			PreferredCPUCores:    2,
			PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,  // 4GB
			PreferredDiskBytes:   10 * 1024 * 1024 * 1024, // 10GB
			OS:                   "",
			Arch:                 "amd64",
		},
		Trusted:               true,
		IsolationLevel:        string(adapter.IsolationProcess),
		SupportsDiscovery:     true,
		SupportsAggregation:   true,
		SupportsCheckpointing: false,
		APIVersion:            1,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}
}


