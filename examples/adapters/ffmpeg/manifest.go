package ffmpeg

import (
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// Manifest returns the FFmpeg adapter manifest.
func Manifest() adapter.AdapterManifest {
	return adapter.AdapterManifest{
		ID:            "com.neuron.ffmpeg",
		Name:          "FFmpeg",
		Version:       "1.0.0",
		Description:   "FFmpeg media processing adapter for distributed video/audio processing",
		Publisher:     "NEURON",
		SupportedOS:   []string{"windows", "linux", "darwin"},
		SupportedArch: []string{"amd64", "arm64"},
		SupportedApplications: []adapter.ApplicationIdentity{
			{
				ID:          "ffmpeg",
				DisplayName: "FFmpeg",
				Executable:  "ffmpeg",
				Version:     "",
			},
			{
				ID:          "ffprobe",
				DisplayName: "FFprobe",
				Executable:  "ffprobe",
				Version:     "",
			},
		},
		SupportedWorkloadTypes: []string{
			"ffmpeg_transcode",
			"ffmpeg_video_segment",
			"ffmpeg_audio_process",
			"ffmpeg_probe",
			"ffmpeg_concat",
		},
		RequiredCapabilities: []string{
			"ffmpeg_transcode",
			"ffmpeg_video_segment",
			"ffmpeg_audio_process",
			"ffmpeg_probe",
			"ffmpeg_concat",
		},
		RequiredPermissions: []string{},
		ResourceRequirements: &adapter.ResourceRequirements{
			CPUCores:             2,
			MemoryBytes:          2 * 1024 * 1024 * 1024, // 2GB
			DiskBytes:            5 * 1024 * 1024 * 1024, // 5GB
			GPUCount:             0,
			PreferredCPUCores:    4,
			PreferredMemoryBytes: 4 * 1024 * 1024 * 1024,  // 4GB
			PreferredDiskBytes:   20 * 1024 * 1024 * 1024, // 20GB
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


