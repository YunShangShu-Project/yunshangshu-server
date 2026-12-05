package service

import (
	"testing"
	"time"
)

func TestMondayCalendarRange(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)

	// 2026-12-01 是周二，2026-12-31 是周四
	// 周一起始网格应从 2026-11-30（周一）开始，到 2027-01-03（周日）结束，共 35 天（5 周）
	first := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	start, end := mondayCalendarRange(first)

	if start.Format("2006-01-02") != "2026-11-30" {
		t.Fatalf("expected grid start 2026-11-30, got %s", start.Format("2006-01-02"))
	}
	if end.Format("2006-01-02") != "2027-01-03" {
		t.Fatalf("expected grid end 2027-01-03, got %s", end.Format("2006-01-02"))
	}
	if start.Weekday() != time.Monday {
		t.Fatalf("expected start weekday Monday, got %s", start.Weekday())
	}
	if end.Weekday() != time.Sunday {
		t.Fatalf("expected end weekday Sunday, got %s", end.Weekday())
	}
}

func TestFormatCents(t *testing.T) {
	if got := formatCents(842650); got != "8426.50" {
		t.Fatalf("expected 8426.50, got %s", got)
	}
	if got := formatCents(0); got != "0.00" {
		t.Fatalf("expected 0.00, got %s", got)
	}
}
