package main

import (
	"testing"
	"time"
)

func TestSummary(t *testing.T) {
	s := summarize([]int64{40, 10, 30, 20}, 1, time.Second)
	if s.P50 != 20 || s.P95 != 40 || s.P99 != 40 || s.Max != 40 || s.Throughput != 3 || s.SamplesNS[0] != 40 {
		t.Fatalf("摘要錯誤：%+v", s)
	}
}
