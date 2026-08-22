package history

import (
	"testing"
	"time"
)

func at(day string, hour int, min int) time.Time {
	ts, err := time.Parse(time.RFC3339, day+"T00:00:00Z")
	if err != nil {
		panic(err)
	}
	return ts.Add(time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute)
}

var day = "2026-08-22"

func TestSummarizeBasic(t *testing.T) {
	now := at(day, 12, 0)
	entries := []Entry{
		{TS: at(day, 10, 0), OK: true, LatencyMS: 100},
		{TS: at(day, 10, 5), OK: true, LatencyMS: 200},
		{TS: at(day, 10, 10), OK: false, LatencyMS: 0},
	}
	s := Summarize("api", entries, 24*time.Hour, now)
	if s.Samples != 3 || s.Failures != 1 {
		t.Fatalf("samples=%d failures=%d", s.Samples, s.Failures)
	}
	wantUptime := float64(2) / 3 * 100
	if diff := s.UptimePct - wantUptime; diff > 0.01 || diff < -0.01 {
		t.Errorf("uptime = %.2f, want %.2f", s.UptimePct, wantUptime)
	}
	if s.P50MS != 100 || s.P95MS != 200 {
		t.Errorf("p50=%d p95=%d", s.P50MS, s.P95MS)
	}
}

func TestSummarizeRespectsWindowCutoff(t *testing.T) {
	now := at(day, 12, 0)
	entries := []Entry{
		{TS: at("2026-07-01", 10, 0), OK: false, LatencyMS: 1},
		{TS: at(day, 11, 59), OK: true, LatencyMS: 10},
	}
	s := Summarize("api", entries, time.Hour, now)
	if s.Samples != 1 || s.UptimePct != 100 {
		t.Errorf("old entries must be excluded: %+v", s)
	}
}

func TestSummarizeEmptyEntries(t *testing.T) {
	s := Summarize("x", nil, 24*time.Hour, time.Now())
	if s.Samples != 0 || s.UptimePct != 0 {
		t.Errorf("empty summary wrong: %+v", s)
	}
}

func TestDailyBucketsFillsGapsWithHundredPercent(t *testing.T) {
	now := at(day, 12, 0)
	entries := []Entry{
		{TS: at(day, 8, 0), OK: true, LatencyMS: 50},
		{TS: at("2026-08-21", 8, 0), OK: true, LatencyMS: 60},
		{TS: at("2026-08-19", 8, 0), OK: true, LatencyMS: 70},
	}
	buckets := DailyBuckets(entries, 4, now)
	if len(buckets) != 4 {
		t.Fatalf("buckets = %d, want 4 (gaps must be filled)", len(buckets))
	}
	if buckets[0].Date != "2026-08-19" {
		t.Errorf("first bucket = %s, want oldest first", buckets[0].Date)
	}
	gap := buckets[2]
	if gap.Date != "2026-08-21" || gap.UptimePct != 100 {
		t.Errorf("gap bucket wrong: %+v", gap)
	}
	today := buckets[3]
	if today.Date != day || today.AvgMS != 50 {
		t.Errorf("today bucket wrong: %+v", today)
	}
}

func TestDailyBucketsIgnoresOutOfRangeEntries(t *testing.T) {
	now := at(day, 12, 0)
	entries := []Entry{{TS: at("2026-01-01", 0, 0), OK: true}}
	buckets := DailyBuckets(entries, 7, now)
	for _, b := range buckets {
		if b.Date == "2026-01-01" {
			t.Fatal("out-of-window entry must not create a bucket")
		}
	}
}

func TestPercentileSingleValueAndEmpty(t *testing.T) {
	if got := percentile(nil, 0.95); got != 0 {
		t.Errorf("empty percentile = %d", got)
	}
	if got := percentile([]int64{42}, 0.99); got != 42 {
		t.Errorf("single percentile = %d", got)
	}
}
