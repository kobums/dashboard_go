package rest

// 수기 컨트롤러 공용 조각 — 반올림·날짜 경계·요일 이름·지표 조회처럼 여러 화면이 같이 쓰는 것.
// 수기 작성 파일: buildtool-model 재생성에 덮이지 않는다.

import (
	"math"
	"strings"
	"time"

	"dashboard/models"
)

var weekdayKo = []string{"일요일", "월요일", "화요일", "수요일", "목요일", "금요일", "토요일"}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// startOfDay 는 t 와 같은 날 0시 (t 의 타임존 기준).
func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// mondayOf 는 date 가 속한 주의 월요일.
func mondayOf(t time.Time) time.Time {
	offset := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-offset, 0, 0, 0, 0, time.Local)
}

// splitList 는 콤마로 묶어 저장한 목록(ld_parts·GROUP_CONCAT)을 나눈다. 빈 문자열이면 빈 목록(JSON []).
func splitList(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, ",")
}

// sqlPlaceholders 는 IN (...) 에 넣을 "?, ?, ?" (n 개).
func sqlPlaceholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", n), ", ")
}

// loadDailyMetrics 는 from~to 의 healthmetric_tb 지표(names)를 날짜 → 이름 → 값으로 읽는다. 조회 실패 시 빈 맵.
func loadDailyMetrics(conn *models.Connection, from, to string, names ...string) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	args := make([]interface{}, 0, len(names)+2)
	for _, n := range names {
		args = append(args, n)
	}
	args = append(args, from, to)
	rows, err := conn.Query("SELECT hm_metricdate, hm_name, hm_qty FROM healthmetric_tb WHERE hm_name IN ("+sqlPlaceholders(len(names))+") AND hm_metricdate BETWEEN ? AND ?", args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var d, name string
		var q float64
		if rows.Scan(&d, &name, &q) == nil {
			if out[d[:10]] == nil {
				out[d[:10]] = map[string]float64{}
			}
			out[d[:10]][name] = q
		}
	}
	return out
}
