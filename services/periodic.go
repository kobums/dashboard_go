package services

// 주기 작업 공용 — 동기화·스냅샷·가입 알림이 같은 모양(기동 직후 1회 + 이후 일정 간격, 회차별 패닉 격리)이라 여기 묶는다.

import (
	"fmt"
	"time"

	"dashboard/global/log"
)

// startPeriodic 은 run 을 기동 직후 한 번, 이후 interval 마다 실행하는 goroutine 을 띄운다.
// every 는 기동 로그에 남기는 주기 설명 (예: "every 10m").
func startPeriodic(name, every string, interval time.Duration, run func()) {
	log.Info().Str("service", name).Msg("Start Service (" + every + ")")
	go func() {
		for {
			runSafely(name, run)
			time.Sleep(interval)
		}
	}()
}

// runSafely 는 한 회차를 실행하고 패닉은 로그로만 남긴다 — DB 순단·외부 API 오류로 스케줄러 루프가 죽지 않게.
func runSafely(name string, run func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Str("service", name).Msg(fmt.Sprintf("panic: %v", r))
		}
	}()
	run()
}
