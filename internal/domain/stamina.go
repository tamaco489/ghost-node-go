package domain

import (
	"time"
)

const (
	staminaLimit           = 100
	staminaRecoverInterval = 300 * time.Second
)

// Stamina は、ある時刻でのスタミナを表す。
type Stamina struct {
	Value  int       // 今の値
	NextAt time.Time // 次に回復する時刻。上限以上ならゼロ値
	BaseAt time.Time // 新しい起点
}

// RecoverStamina は保存した値と日時から、今のスタミナを計算する。
func RecoverStamina(value int, savedAt, now time.Time) Stamina {
	if value >= staminaLimit {
		return Stamina{
			Value:  value,
			NextAt: time.Time{},
			BaseAt: now,
		}
	}

	elapsed := max(now.Sub(savedAt), 0)

	recovered := int(elapsed / staminaRecoverInterval)
	newValue := value + recovered

	if newValue >= staminaLimit {
		return Stamina{
			Value:  staminaLimit,
			NextAt: time.Time{},
			BaseAt: now,
		}
	}

	baseAt := savedAt.Add(time.Duration(recovered) * staminaRecoverInterval)
	return Stamina{
		Value:  newValue,
		NextAt: baseAt.Add(staminaRecoverInterval),
		BaseAt: baseAt,
	}
}
