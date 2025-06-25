package stats

import (
	"math"
	"sort"
)

func Average(data []int) float64 {
	sum := 0
	for _, v := range data {
		sum += v
	}
	return float64(sum) / float64(len(data))
}

func Median(data []int) float64 {
	sorted := make([]int, len(data))
	copy(sorted, data)
	sort.Ints(sorted)
	n := len(sorted)
	if n%2 == 1 {
		return float64(sorted[n/2])
	}
	return float64(sorted[n/2-1]+sorted[n/2]) / 2.0
}
 // Variance and Standard Deviation are calculated from the mean of the data set 
func Variance(data []int, mean float64) float64 {
	sum := 0.0
	for _, v := range data {
		diff := float64(v) - mean
		sum += diff * diff
	}
	return sum / float64(len(data))
}

func Stddev(varn float64) float64 {
	return math.Sqrt(varn)
}
