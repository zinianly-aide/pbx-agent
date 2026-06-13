package flinksrv

import "math"

// ConnectRate returns the connection rate as a percentage (0-100).
func ConnectRate(stats *CallStats) float64 {
	if stats == nil || stats.TotalCalls == 0 {
		return 0
	}
	return float64(stats.Connected) / float64(stats.TotalCalls) * 100
}

// AvgDuration returns the average call duration in seconds.
func AvgDuration(stats *CallStats) float64 {
	if stats == nil || stats.TotalCalls == 0 {
		return 0
	}
	return stats.TotalDurSec / float64(stats.TotalCalls)
}

// FailRate returns the failure rate as a percentage (0-100).
func FailRate(stats *CallStats) float64 {
	if stats == nil || stats.TotalCalls == 0 {
		return 0
	}
	return float64(stats.Failed) / float64(stats.TotalCalls) * 100
}

// RoundTo rounds a float64 to the given number of decimal places.
func RoundTo(v float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(v*pow) / pow
}

// TopNExtensions returns the top N hottest extensions from a sorted slice.
// If sorted is nil/empty or n <= 0, returns nil.
func TopNExtensions(sorted []HotItem, n int) []HotItem {
	if n <= 0 || len(sorted) == 0 {
		return nil
	}
	if n > len(sorted) {
		n = len(sorted)
	}
	return sorted[:n]
}

// AbnormalByFailCount returns abnormal items sorted by fail count descending.
func AbnormalByFailCount(items []AbnormalItem) []AbnormalItem {
	if len(items) == 0 {
		return items
	}
	// Simple insertion sort — good enough for small n
	sorted := make([]AbnormalItem, len(items))
	copy(sorted, items)
	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		for j >= 0 && sorted[j].FailCount < key.FailCount {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}
	return sorted
}

// HourlyVolume returns a sorted slice of (hourKey, totalCalls) pairs.
func HourlyVolume(hourStats map[string]*CallStats) []struct {
	Hour  string `json:"hour"`
	Calls int    `json:"calls"`
} {
	if len(hourStats) == 0 {
		return nil
	}
	out := make([]struct {
		Hour  string `json:"hour"`
		Calls int    `json:"calls"`
	}, 0, len(hourStats))
	for k, v := range hourStats {
		out = append(out, struct {
			Hour  string `json:"hour"`
			Calls int    `json:"calls"`
		}{Hour: k, Calls: v.TotalCalls})
	}
	// Sort by hour key ascending
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[i].Hour > out[j].Hour {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}
