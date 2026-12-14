package clients

// fetchcache_tb 키 단위 읽기·쓰기 공용.
// 같은 테이블을 외부 API 캐시(GetCached/GetFresh)와 영구 저장 키(push_subscriptions·diet_targets·
// reading_progress_snapshots·signup_notify_state)가 함께 쓰므로, 키 조회와 upsert 를 여기 한곳에 둔다.
// 영구 저장 키는 TTL·stale 갱신이 없어야 하므로 GetCached 대신 LoadStored/SaveStored 를 쓴다.

import (
	"errors"
	"time"

	"dashboard/models"
)

// errNoDB 는 DB 연결을 열지 못했을 때.
var errNoDB = errors.New("db connection failed")

// fetchcacheItem 은 cachekey 행을 찾는다 (없으면 nil).
func fetchcacheItem(conn *models.Connection, key string) *models.Fetchcache {
	return models.NewFetchcacheManager(conn).GetWhere([]interface{}{models.Where{Column: "cachekey", Value: key, Compare: "="}})
}

// LoadStored 는 key 행의 payload 를 돌려준다 (행이 없으면 "").
func LoadStored(conn *models.Connection, key string) string {
	if item := fetchcacheItem(conn, key); item != nil {
		return item.Payload
	}
	return ""
}

// SaveStored 는 key 행을 payload 로 upsert 하고 fc_fetchedat 을 지금으로 찍는다.
func SaveStored(conn *models.Connection, key string, payload []byte) error {
	manager := models.NewFetchcacheManager(conn)
	now := time.Now().Format(cacheTimeFormat)
	item := fetchcacheItem(conn, key)
	if item == nil {
		return manager.Insert(&models.Fetchcache{Cachekey: key, Payload: string(payload), Fetchedat: now})
	}
	item.Payload = string(payload)
	item.Fetchedat = now
	return manager.Update(item)
}
