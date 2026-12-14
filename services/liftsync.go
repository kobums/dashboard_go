package services

// 노션 운동 기록 동기화 스케줄러 (식단은 dietsync.go, 10분마다) — 기동 직후 1회 + 이후 3시간마다 전체 재동기화.
// 헬스장에서 기록한 직후 바로 보고 싶으면 웨이트 화면의 「지금 동기화」(POST /api/lift/sync).

import (
	"time"

	"dashboard/clients"
	"dashboard/global/config"
	"dashboard/global/log"
)

const liftSyncInterval = 3 * time.Hour

func StartLiftSync() {
	if config.NotionToken == "" {
		log.Info().Str("service", "lift-sync").Msg("disabled (NOTION_TOKEN 미설정)")
		return
	}
	startPeriodic("lift-sync", "every 3h", liftSyncInterval, runLiftSync)
}

func runLiftSync() {
	clients.SyncLift() // 오류는 SyncLift 안에서 로그 + 상태에 남긴다
}
