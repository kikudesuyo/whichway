package service

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kikudesuyo/whichway/api/app/external"
)

var (
	hourRegexp = regexp.MustCompile(`(\d+)時間`)
	minRegexp  = regexp.MustCompile(`(\d+)分`)
	jst        = time.FixedZone("JST", 9*60*60)
)

// pastGrace より前の時刻は翌日の到着とみなす。
const pastGrace = 5 * time.Minute

func CalculateScore(route external.TransitResp, preferredLines []string) int {
	score := 0

	minutesFromNow := minutesUntil(route.SummaryInfo.ArrivalTime, time.Now())
	score -= minutesFromNow * 10

	price := parsePrice(route.SummaryInfo.TotalPrice)
	score -= price / 10

	transfers, _ := strconv.Atoi(route.SummaryInfo.TransferCount)
	score -= transfers * 50

	matchedPref := make(map[string]bool)
	for _, edge := range route.EdgeInfoList {
		for _, pref := range preferredLines {
			pref = strings.TrimSpace(pref)
			if pref != "" && strings.Contains(edge.RailName, pref) {
				matchedPref[pref] = true
			}
		}
	}
	score += len(matchedPref) * 50

	return score
}

func ParseDurationToMinutes(durationStr string) int {
	totalMinutes := 0
	hourMatches := hourRegexp.FindStringSubmatch(durationStr)
	if len(hourMatches) > 1 {
		hours, _ := strconv.Atoi(hourMatches[1])
		totalMinutes += hours * 60
	}
	minMatches := minRegexp.FindStringSubmatch(durationStr)
	if len(minMatches) > 1 {
		mins, _ := strconv.Atoi(minMatches[1])
		totalMinutes += mins
	}
	return totalMinutes
}

func parsePrice(priceStr string) int {
	clean := strings.ReplaceAll(priceStr, ",", "")
	price, _ := strconv.Atoi(clean)
	return price
}

// minutesUntil は now から見て "HH:MM" まで何分かを返す。
func minutesUntil(timeStr string, now time.Time) int {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 2 {
		return 0
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil {
		return 0
	}

	now = now.In(jst)
	target := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, jst)
	if target.Before(now.Add(-pastGrace)) {
		target = target.Add(24 * time.Hour)
	}
	return max(0, int(target.Sub(now).Minutes()))
}
