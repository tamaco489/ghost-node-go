package domain

import (
	"time"
)

// jst は日本時間 (UTC+9)。
var jst = time.FixedZone("JST", 9*60*60)

// JapanDate は時刻 t から日本時間の年、月、日を返す。
func JapanDate(t time.Time) (year int, month time.Month, day int) {
	tj := t.In(jst)
	year, month, day = tj.Date()
	return year, month, day
}

// FormatTime は時刻 t をミリ秒付きの文字列で返す。
// ミリ秒より下の桁は切り捨てる。例: 2026-12-24T04:00:00.000Z
func FormatTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}
