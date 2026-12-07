package main

import (
	"math"
	"sort"
	"time"
)

type summary struct {
	SamplesNS  []int64 `json:"samples_ns"`
	Errors     int     `json:"errors"`
	P50        int64   `json:"p50_ns"`
	P95        int64   `json:"p95_ns"`
	P99        int64   `json:"p99_ns"`
	Max        int64   `json:"max_ns"`
	Seconds    float64 `json:"seconds"`
	Throughput float64 `json:"successful_operations_per_second"`
}

func summarize(samples []int64, failures int, elapsed time.Duration) summary {
	sorted := append([]int64(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	s := summary{SamplesNS: samples, Errors: failures, Seconds: elapsed.Seconds()}
	if len(sorted) > 0 {
		q := func(p float64) int64 { return sorted[int(math.Ceil(p*float64(len(sorted))))-1] }
		s.P50 = q(.5)
		s.P95 = q(.95)
		s.P99 = q(.99)
		s.Max = sorted[len(sorted)-1]
	}
	if elapsed > 0 {
		s.Throughput = float64(len(samples)-failures) / elapsed.Seconds()
	}
	return s
}
