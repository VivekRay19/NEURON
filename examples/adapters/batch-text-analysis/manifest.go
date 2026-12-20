package batchtext

import (
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// Manifest returns the adapter manifest for the batch text analysis adapter.
func Manifest() adapter.AdapterManifest {
	return adapter.AdapterManifest{
		ID:            "com.neuron.example.batch-text-analysis",
		Name:          "Batch Text Analysis",
		Version:       "1.0.0",
		APIVersion:    adapter.AdapterAPIVersion,
		Description:   "Analyzes text files in batch, computing word counts, character frequencies, and basic statistics across multiple files.",
		Publisher:     "NEURON Team",
		SupportedOS:   []string{"windows", "linux", "darwin"},
		SupportedArch: []string{"amd64", "arm64"},
		SupportedApplications: []adapter.ApplicationIdentity{
			{
				ID:          "text-files",
				DisplayName: "Text Files",
				Executable:  "*.txt",
				Version:     "any",
			},
		},
		SupportedWorkloadTypes: []string{
			"batch-text-analysis",
		},
		RequiredCapabilities: []string{
			"compute",
		},
		RequiredPermissions: []string{
			"file_read",
		},
		ConfigSchema: `{
			"type": "object",
			"properties": {
				"input_directory": {"type": "string", "description": "Directory containing text files to analyze"},
				"file_pattern": {"type": "string", "description": "Glob pattern for files to analyze", "default": "*.txt"},
				"include_subdirectories": {"type": "boolean", "default": true},
				"analysis_types": {"type": "array", "items": {"type": "string"}, "default": ["word_count", "char_freq", "line_count"]},
				"min_word_length": {"type": "integer", "default": 1},
				"case_sensitive": {"type": "boolean", "default": false}
			},
			"required": ["input_directory"]
		}`,
		SupportsDiscovery:     true,
		SupportsAggregation:   true,
		SupportsCheckpointing: false,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}
}


