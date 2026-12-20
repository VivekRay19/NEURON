package blender

import (
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// Manifest returns the Blender adapter manifest.
func Manifest() adapter.AdapterManifest {
	return adapter.AdapterManifest{
		ID:            "com.neuron.blender",
		Name:          "Blender",
		Version:       "1.0.0",
		Description:   "Blender 3D rendering adapter for distributed rendering",
		Publisher:     "NEURON",
		SupportedOS:   []string{"windows", "linux", "darwin"},
		SupportedArch: []string{"amd64"},
		SupportedApplications: []adapter.ApplicationIdentity{
			{
				ID:          "blender",
				DisplayName: "Blender",
				Executable:  "blender",
				Version:     "",
			},
		},
		SupportedWorkloadTypes: []string{"blender_render_frame", "blender_render_tile"},
		RequiredCapabilities:   []string{"blender_render"},
		RequiredPermissions:    []string{},
		ResourceRequirements: &adapter.ResourceRequirements{
			CPUCores:             2,
			MemoryBytes:          4 * 1024 * 1024 * 1024,  // 4GB
			DiskBytes:            10 * 1024 * 1024 * 1024, // 10GB
			GPUCount:             0,
			PreferredCPUCores:    4,
			PreferredMemoryBytes: 8 * 1024 * 1024 * 1024,  // 8GB
			PreferredDiskBytes:   50 * 1024 * 1024 * 1024, // 50GB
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


