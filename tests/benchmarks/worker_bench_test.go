package benchmarks

import (
	"context"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/compute/pi"
)

// BenchmarkMonteCarloPiComputation measures the Pi computation performance
func BenchmarkMonteCarloPiComputation(b *testing.B) {
	handler := pi.NewMonteCarloPiHandler()

	payload := createPiPayload(1000000)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := handler.Execute(context.Background(), payload)
		if err != nil {
			b.Fatalf("Execute failed: %v", err)
		}
	}
}

// BenchmarkMonteCarloPiSmallSamples measures Pi computation with small sample counts
func BenchmarkMonteCarloPiSmallSamples(b *testing.B) {
	handler := pi.NewMonteCarloPiHandler()

	payload := createPiPayload(10000)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := handler.Execute(context.Background(), payload)
		if err != nil {
			b.Fatalf("Execute failed: %v", err)
		}
	}
}

// BenchmarkMonteCarloPiLargeSamples measures Pi computation with large sample counts
func BenchmarkMonteCarloPiLargeSamples(b *testing.B) {
	handler := pi.NewMonteCarloPiHandler()

	payload := createPiPayload(100000000)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := handler.Execute(context.Background(), payload)
		if err != nil {
			b.Fatalf("Execute failed: %v", err)
		}
	}
}

// BenchmarkTaskExecutionWithCancellation measures task execution with context cancellation
func BenchmarkTaskExecutionWithCancellation(b *testing.B) {
	handler := pi.NewMonteCarloPiHandler()

	payload := createPiPayload(1000000)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		_, err := handler.Execute(ctx, payload)
		cancel()
		if err != nil && err != context.DeadlineExceeded {
			b.Fatalf("Execute failed: %v", err)
		}
	}
}

// BenchmarkPiEstimateCalculation measures the Pi estimate calculation overhead
func BenchmarkPiEstimateCalculation(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = pi.EstimatePi(785398163, 1000000000)
		_ = pi.PiError(3.141592653)
	}
}

