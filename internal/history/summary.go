package history

import (
	"math"
	"sort"
	"time"
)

type Summary struct {
	Service   string        `json:"service"`
	UptimePct float64       `json:"uptime_pct"`
	Samples   int           `json:"samples"`
	P50MS     int64         `json:"p50_ms"`
	P95MS     int64         `json:"p95_ms"`
	AvgMS     float64       `json:"avg_ms"`
	Failures  int           `json:"failures"`
	Window    time.Duration `json:"-"`
}

func Summarize(service string, entries []Entry, window time.Duration, now time.Time) Summary {
	cutoff := now.Add(-window)
	var okCount, failCount int
	var latencies []int64
	var total int64
	for _, e := range entries {
		if !e.TS.After(cutoff) {
			continue
		}
		latencies = append(latencies, e.LatencyMS)
		total += e.LatencyMS
		if e.OK {
			okCount++
		} else {
			failCount++
		}
	}
	samples := okCount + failCount
	s := Summary{
		Service:  service,
		Samples:  samples,
		Failures: failCount,
		Window:   window,
	}
	if samples > 0 {
		s.UptimePct = float64(okCount) / float64(samples) * 100
		s.AvgMS = float64(total) / float64(samples)
		s.P50MS = percentile(latencies, 0.50)
		s.P95MS = percentile(latencies, 0.95)
	}
	return s
}

func percentile(sorted []int64, q float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := int(math.Ceil(q*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

type DayBucket struct {
	Date      string  `json:"date"`
	UptimePct float64 `json:"uptime_pct"`
	AvgMS     float64 `json:"avg_ms"`
	Samples   int     `json:"samples"`
	OK        bool    `json:"ok"`
}

func DailyBuckets(entries []Entry, days int, now time.Time) []DayBucket {
	start := now.UTC().AddDate(0, 0, -(days - 1))
	startDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	buckets := make(map[string]*bucketAcc)
	for i := range days {
		day := startDay.AddDate(0, 0, i).Format("2006-01-02")
		buckets[day] = &bucketAcc{date: day}
	}
	for _, e := range entries {
		key := e.TS.UTC().Format("2006-01-02")
		acc, ok := buckets[key]
		if !ok {
			continue
		}
		acc.total += e.LatencyMS
		acc.count++
		if e.OK {
			acc.ok++
		}
	}
	out := make([]DayBucket, 0, len(buckets))
	for _, acc := range buckets {
		b := DayBucket{Date: acc.date, Samples: acc.count}
		if acc.count > 0 {
			b.UptimePct = float64(acc.ok) / float64(acc.count) * 100
			b.AvgMS = float64(acc.total) / float64(acc.count)
			b.OK = b.UptimePct >= 99.5
		} else {
			b.UptimePct = 100
			b.OK = true
		}
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

type bucketAcc struct {
	date  string
	ok    int
	count int
	total int64
}
