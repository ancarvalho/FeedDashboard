package utils

import (
	"fmt"
	"math"
	"time"
)

func FormatTimeElapsedUnix(t int64) string {
	now := time.Now().Unix()
	diff := float64(now - t)

	isFuture := false
	if diff < 0 {
		isFuture = true
		diff = math.Abs(diff)
	}

	// Constants in Seconds
	const minute = 60
	const hour = 3600     // 60 * 60
	const day = 86400     // 24 * 60 * 60
	const month = 2629743 // Average month (30.44 days)
	const year = 31556926 // Average year (365.24 days)

	// 1. Handle "Just Now" (less than 1 minute)
	if diff < minute {
		if isFuture {
			return "soon"
		}
		return "just now"
	}

	var val float64
	var unit string

	// 2. Determine Unit
	if diff < hour {
		val = diff / minute
		unit = "min"
	} else if diff < day {
		val = diff / hour
		unit = "hr"
	} else if diff < month {
		val = diff / day
		unit = "day"
	} else if diff < year {
		val = diff / month
		unit = "mo"
	} else {
		val = diff / year
		unit = "yr"
	}

	// 3. Format string (rounds to nearest integer)
	elapsedTime := fmt.Sprintf("%.0f %s", val, unit)

	// Handle Pluralization (Optional clean up: "1 day" vs "2 days")
	// If you want strictly "day" vs "days", you need extra logic here.
	// But sticking to your short format "hr", "min", "yr" is usually fine without 's'.

	if isFuture {
		return fmt.Sprintf("in %s", elapsedTime)
	}
	return fmt.Sprintf("%s ago", elapsedTime)
}
