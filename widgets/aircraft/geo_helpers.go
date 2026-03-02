package aircraft

import "math"

func toRadians(deg float64) float64 {
	return deg * (math.Pi / 180)
}

func calculateBoundingBox(centerLat, centerLon, radiusKm float64) (latMin, lonMin, latMax, lonMax float64) {

	const earthRadiusKm = 6371.0

	angularRadius := radiusKm / earthRadiusKm

	latRad := toRadians(centerLat)

	latMin = centerLat - (angularRadius * (180 / math.Pi))
	latMax = centerLat + (angularRadius * (180 / math.Pi))

	lonDelta := math.Asin(math.Sin(angularRadius) / math.Cos(latRad))
	lonMin = centerLon - (lonDelta * (180 / math.Pi))
	lonMax = centerLon + (lonDelta * (180 / math.Pi))

	return latMin, lonMin, latMax, lonMax
}
