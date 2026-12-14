package main

import (
	"errors"
	"fmt"
	"math"
)

const (
	_        = iota
	KB int64 = 1 << (10 * iota) // 1024
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 60 * SecondsPerMinute
)

func HumanSize(bytes int64) string {
	if bytes < 0 {
		return "invalid"
	}
	if bytes < KB {
		return fmt.Sprintf("%d B", bytes)
	}
	units := []string{"MB", "GB", "TB"}
	size := float64(bytes)
	i := 0
	for size >= 1024*1024 && i < len(units)-1 {
		size /= 1024
		i++
	}
	size /= 1024
	return fmt.Sprintf("%.2f %s", size, units[i])
}
func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}
	h := seconds / SecondsPerHour
	m := (seconds % SecondsPerHour) / SecondsPerMinute
	s := seconds % SecondsPerMinute
	if h > 0 {
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}
func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", errors.New("negative pages")
	}
	if pagesPerHour <= 0 {
		return "", errors.New("pages per hour must be positive")
	}
	hours := float64(pages) / pagesPerHour
	seconds := int(math.Round(hours * float64(SecondsPerHour)))
	return FormatDuration(seconds), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n",
		HumanSize(0),
		HumanSize(512),
		HumanSize(1536),
		HumanSize(5*MB),
	)
	fmt.Printf("%s | %s | %s\n",
		HumanSize(3*GB),
		HumanSize(TB),
		HumanSize(-1),
	)
	if s, err := ReadingTime(352, 40); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("352 pages at 40 pages/hour: %s\n", s)
	}
	if s, err := ReadingTime(120, 45); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("120 pages at 45 pages/hour: %s\n", s)
	}
	if _, err := ReadingTime(10, 0); err != nil {
		fmt.Printf("error: %v\n", err)
	}
}
