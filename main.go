package main

import (
	"flag"
	"fmt"
	"math"
	"strings"
)

func histogram(values []float64, bins int) []string {
	if len(values) == 0 || bins < 1 {
		return nil
	}
	sorted := sortedCopy(values)
	low, high := sorted[0], sorted[len(sorted)-1]
	if high == low {
		return []string{fmt.Sprintf("%.2f | %s %d", low, strings.Repeat("#", len(values)), len(values))}
	}
	width := (high - low) / float64(bins)
	counts := make([]int, bins)
	for _, value := range values {
		index := int(math.Floor((value - low) / width))
		if index >= bins {
			index = bins - 1
		}
		if index < 0 {
			index = 0
		}
		counts[index]++
	}
	maximum := 0
	for _, count := range counts {
		if count > maximum {
			maximum = count
		}
	}
	lines := make([]string, 0, bins)
	for index, count := range counts {
		bar := ""
		if maximum > 0 {
			bar = strings.Repeat("#", int(math.Ceil(float64(count)*30/float64(maximum))))
		}
		start := low + float64(index)*width
		lines = append(lines, fmt.Sprintf("%.2f - %.2f | %s %d", start, start+width, bar, count))
	}
	return lines
}

func main() {
	flagFile := flag.String("f", "", "input file")
	flagBins := flag.Int("bins", 10, "number of bins")
	flag.Parse()
	for _, line := range histogram(inputNumbers(*flagFile), *flagBins) {
		fmt.Println(line)
	}
}
