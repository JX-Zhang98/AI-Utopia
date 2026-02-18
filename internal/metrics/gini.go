package metrics

import "sort"

func Gini(values []float64) float64 {
	n := len(values)
	if n == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)

	total := 0.0
	for _, v := range sorted {
		total += v
	}
	if total == 0 {
		return 0
	}

	cum := 0.0
	for i, v := range sorted {
		cum += float64(i+1) * v
	}
	return (2*cum)/(float64(n)*total) - (float64(n)+1)/float64(n)
}
