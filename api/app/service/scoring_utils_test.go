package service

import (
	"testing"
	"time"

	"github.com/kikudesuyo/whichway/api/app/external"
)

func TestParseDurationToMinutes(t *testing.T) {
	for in, want := range map[string]int{"1時間5分": 65, "45分": 45, "2時間": 120, "": 0} {
		if got := ParseDurationToMinutes(in); got != want {
			t.Errorf("%q = %d, want %d", in, got, want)
		}
	}
}

func TestMinutesUntil(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 1, h, m, 0, 0, jst) }
	for _, c := range []struct {
		arrival string
		now     time.Time
		want    int
	}{
		{"12:30", at(12, 0), 30},
		{"00:30", at(19, 0), 330}, // 日付をまたぐ到着は翌日
		{"11:58", at(12, 0), 0},   // 直近の過去は 0
		{"bad", at(12, 0), 0},
	} {
		if got := minutesUntil(c.arrival, c.now); got != c.want {
			t.Errorf("minutesUntil(%q, %s) = %d, want %d", c.arrival, c.now.Format("15:04"), got, c.want)
		}
	}
}

func TestCalculateScorePrefersLinesAndFewerTransfers(t *testing.T) {
	route := func(transfers, line string) external.TransitResp {
		return external.TransitResp{
			SummaryInfo:  external.SummaryInfo{TotalPrice: "1,000", TransferCount: transfers},
			EdgeInfoList: []external.EdgeInfo{{RailName: line}},
		}
	}
	if CalculateScore(route("0", "山手線"), nil) <= CalculateScore(route("1", "山手線"), nil) {
		t.Error("fewer transfers should score higher")
	}
	if CalculateScore(route("0", "山手線"), []string{"山手"}) <= CalculateScore(route("0", "中央線"), []string{"山手"}) {
		t.Error("preferred line should score higher")
	}
}
