package pi

import (
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"

	v1 "github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/compute"
	"github.com/rs/zerolog/log"
	"google.golang.org/protobuf/proto"
)

// MonteCarloPiHandler implements the TaskHandler interface for Monte Carlo Pi estimation.
type MonteCarloPiHandler struct{}

// NewMonteCarloPiHandler creates a new Monte Carlo Pi handler.
func NewMonteCarloPiHandler() *MonteCarloPiHandler {
	return &MonteCarloPiHandler{}
}

// Type returns the task type identifier.
func (h *MonteCarloPiHandler) Type() compute.TaskType {
	return compute.TaskTypeMonteCarloPi
}

// Execute runs the Monte Carlo Pi computation.
func (h *MonteCarloPiHandler) Execute(ctx context.Context, payload []byte) ([]byte, error) {
	var req v1.MonteCarloPiPayload
	if err := proto.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	samples := req.Samples
	if samples <= 0 {
		samples = 1_000_000
	}

	seed := uint64(req.Seed)
	if seed == 0 {
		seed = rand.Uint64()
	}

	// Use a deterministic RNG per task for reproducible retries.
	rng := rand.New(rand.NewPCG(seed, seed>>32))

	var pointsInside int64
	for i := int64(0); i < samples; i++ {
		if i%16384 == 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}
		}
		x := rng.Float64()
		y := rng.Float64()
		if x*x+y*y <= 1.0 {
			pointsInside++
		}
	}

	result := &v1.MonteCarloPiResult{
		PointsInside: pointsInside,
		TotalSamples: samples,
	}

	return proto.Marshal(result)
}

// ExecuteWithCheckpoint runs the Monte Carlo Pi computation with checkpoint support.
func (h *MonteCarloPiHandler) ExecuteWithCheckpoint(ctx context.Context, payload []byte, checkpoint []byte, checkpointReporter compute.CheckpointReporter) ([]byte, error) {
	var req v1.MonteCarloPiPayload
	if err := proto.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	samples := req.Samples
	if samples <= 0 {
		samples = 1_000_000
	}

	seed := uint64(req.Seed)
	if seed == 0 {
		seed = rand.Uint64()
	}

	// Use a deterministic RNG per task for reproducible retries.
	rng := rand.New(rand.NewPCG(seed, seed>>32))

	// Checkpoint state
	var startSample int64
	var pointsInside int64

	// Restore from checkpoint if provided
	if len(checkpoint) > 0 {
		var ckpt MonteCarloPiCheckpoint
		if err := json.Unmarshal(checkpoint, &ckpt); err == nil {
			// Verify seed matches for deterministic resume
			if ckpt.Seed == seed {
				startSample = ckpt.NextSample
				pointsInside = ckpt.PointsInside
				// Advance RNG to the correct position
				for i := int64(0); i < startSample; i++ {
					rng.Float64()
					rng.Float64()
				}
			}
		}
	}

	const checkpointInterval = 100_000 // Report checkpoint every 100k samples

	for i := startSample; i < samples; i++ {
		if i%16384 == 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}
		}

		x := rng.Float64()
		y := rng.Float64()
		if x*x+y*y <= 1.0 {
			pointsInside++
		}

		// Report checkpoint periodically
		if (i+1)%checkpointInterval == 0 {
			ckpt := MonteCarloPiCheckpoint{
				Seed:         seed,
				NextSample:   i + 1,
				PointsInside: pointsInside,
				TotalSamples: samples,
			}
			ckptData, _ := json.Marshal(ckpt)
			if err := checkpointReporter(ckptData); err != nil {
				log.Warn().Err(err).Msg("Failed to report checkpoint")
			}
		}
	}

	result := &v1.MonteCarloPiResult{
		PointsInside: pointsInside,
		TotalSamples: samples,
	}

	return proto.Marshal(result)
}

// MonteCarloPiCheckpoint represents a checkpoint for Monte Carlo Pi computation.
type MonteCarloPiCheckpoint struct {
	Seed         uint64 `json:"seed"`
	NextSample   int64  `json:"next_sample"`
	PointsInside int64  `json:"points_inside"`
	TotalSamples int64  `json:"total_samples"`
}

// EstimatePi calculates the Pi estimate from aggregated results.
func EstimatePi(totalInside, totalSamples int64) float64 {
	if totalSamples == 0 {
		return 0
	}
	return 4.0 * float64(totalInside) / float64(totalSamples)
}

// PiError calculates the absolute error of the Pi estimate.
func PiError(estimate float64) float64 {
	return math.Abs(estimate - math.Pi)
}


