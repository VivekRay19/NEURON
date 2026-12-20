package mandelbrot

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"

	v1 "github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/compute"
	"google.golang.org/protobuf/proto"
)

// MandelbrotHandler implements the TaskHandler interface for Mandelbrot fractal rendering.
type MandelbrotHandler struct{}

// NewMandelbrotHandler creates a new Mandelbrot handler.
func NewMandelbrotHandler() *MandelbrotHandler {
	return &MandelbrotHandler{}
}

// Type returns the task type identifier.
func (h *MandelbrotHandler) Type() compute.TaskType {
	return compute.TaskTypeMandelbrot
}

// Execute runs the Mandelbrot computation for a single tile.
func (h *MandelbrotHandler) Execute(ctx context.Context, payload []byte) ([]byte, error) {
	var req v1.MandelbrotPayload
	if err := proto.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	// Validate payload
	if req.TileWidth <= 0 || req.TileHeight <= 0 {
		return nil, errors.New("tile dimensions must be positive")
	}
	if req.ImageWidth <= 0 || req.ImageHeight <= 0 {
		return nil, errors.New("image dimensions must be positive")
	}
	if req.MaxIterations <= 0 {
		req.MaxIterations = 1000
	}

	// Create image for this tile
	img := image.NewRGBA(image.Rect(0, 0, int(req.TileWidth), int(req.TileHeight)))

	// Calculate coordinate ranges for this tile
	xStep := (req.XMax - req.XMin) / float64(req.ImageWidth)
	yStep := (req.YMax - req.YMin) / float64(req.ImageHeight)

	// Starting coordinates for this tile
	startX := req.XMin + float64(req.TileX)*xStep
	startY := req.YMin + float64(req.TileY)*yStep

	maxIter := int(req.MaxIterations)

	// Check for cancellation periodically
	checkInterval := int(req.TileWidth * req.TileHeight / 100)
	if checkInterval < 1000 {
		checkInterval = 1000
	}
	pixelCount := 0

	for ty := int32(0); ty < req.TileHeight; ty++ {
		for tx := int32(0); tx < req.TileWidth; tx++ {
			// Check for cancellation
			pixelCount++
			if pixelCount%checkInterval == 0 {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				default:
				}
			}

			// Calculate complex coordinate for this pixel
			cx := startX + float64(tx)*xStep
			cy := startY + float64(ty)*yStep

			// Mandelbrot iteration
			iter := mandelbrotIterations(cx, cy, maxIter)

			// Color mapping
			col := colorForIteration(iter, maxIter)
			img.Set(int(tx), int(ty), col)
		}
	}

	// Encode as PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}

	result := &v1.MandelbrotResult{
		TileX:     req.TileX,
		TileY:     req.TileY,
		PixelData: buf.Bytes(),
	}

	return proto.Marshal(result)
}

// mandelbrotIterations computes the number of iterations for a point in the Mandelbrot set.
func mandelbrotIterations(cx, cy float64, maxIter int) int {
	var x, y, xsq, ysq float64
	for i := 0; i < maxIter; i++ {
		xsq = x * x
		ysq = y * y
		if xsq+ysq > 4.0 {
			return i
		}
		y = 2*x*y + cy
		x = xsq - ysq + cx
	}
	return maxIter
}

// colorForIteration maps iteration count to a color.
func colorForIteration(iter, maxIter int) color.RGBA {
	if iter == maxIter {
		return color.RGBA{0, 0, 0, 255} // Inside set = black
	}

	// Smooth coloring using normalized iteration count
	t := float64(iter) / float64(maxIter)

	// HSV to RGB for nice color cycling
	h := t * 360.0
	s := 0.8
	v := 1.0

	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60.0, 2)-1))
	m := v - c

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	return color.RGBA{
		R: uint8((r + m) * 255),
		G: uint8((g + m) * 255),
		B: uint8((b + m) * 255),
		A: 255,
	}
}


