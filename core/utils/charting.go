package utils

import (
	"fmt"
	"math"
	"strings"
)

func GenerateSparklineSVG(points []float64, width, height float64) string {
	if len(points) < 2 {
		return ""
	}

	minY := points[0]
	maxY := points[0]
	for _, p := range points {
		if p < minY {
			minY = p
		}
		if p > maxY {
			maxY = p
		}
	}

	yRange := maxY - minY
	if yRange == 0 {
		var sb strings.Builder
		fmt.Fprintf(&sb, "0,%.2f %.2f,%.2f", height/2, width, height/2)
		return sb.String()
	}

	xStep := width / float64(len(points)-1)
	var sb strings.Builder
	for i, p := range points {
		x := float64(i) * xStep
		y := height - ((p - minY) / yRange * height)
		y = math.Max(0, math.Min(height, y))
		fmt.Fprintf(&sb, "%.2f,%.2f ", x, y)
	}

	return strings.TrimSpace(sb.String())
}
