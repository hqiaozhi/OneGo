package utility

import (
	"fmt"
	"math"
	"time"
)

func FormatAge(timestamp time.Time) string {
	age := time.Since(timestamp)
	seconds := int64(age.Seconds())
	if seconds < 0 {
		seconds = 0
	}
	days := seconds / 86400
	hours := (seconds % 86400) / 3600
	minutes := (seconds % 3600) / 60

	if days > 0 {
		return fmt.Sprintf("%dd%dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh%dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

func FormatEventAge(timestamp time.Time) string {
	age := time.Since(timestamp)
	seconds := int64(age.Seconds())
	if seconds < 0 {
		seconds = 0
	}
	minutes := seconds / 60
	hours := minutes / 60
	days := hours / 24

	if days > 0 {
		return fmt.Sprintf("%dd", days)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", minutes)
}

func FormatMemory(memoryStr string) string {
	if len(memoryStr) < 2 {
		return memoryStr
	}
	suffix := memoryStr[len(memoryStr)-2:]
	var value float64
	var unit string
	switch suffix {
	case "Ki":
		_, _ = fmt.Sscanf(memoryStr[:len(memoryStr)-2], "%f", &value)
		value = value / 1024 / 1024
		unit = "Gi"
	case "Mi":
		_, _ = fmt.Sscanf(memoryStr[:len(memoryStr)-2], "%f", &value)
		value = value / 1024
		unit = "Gi"
	case "Gi":
		_, _ = fmt.Sscanf(memoryStr[:len(memoryStr)-2], "%f", &value)
		unit = "Gi"
	case "Ti":
		_, _ = fmt.Sscanf(memoryStr[:len(memoryStr)-2], "%f", &value)
		unit = "Ti"
	default:
		return memoryStr
	}
	value = math.Round(value*100) / 100
	return fmt.Sprintf("%.2f%s", value, unit)
}
