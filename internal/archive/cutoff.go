package archive

import "time"

// Cutoff 返回活跃期起点。activeYears=3 且当前年为 2026 时，返回 2024-01-01 00:00:00。
func Cutoff(now time.Time, activeYears int) time.Time {
	if activeYears <= 0 {
		activeYears = 3
	}
	year := now.Year() - (activeYears - 1)
	return time.Date(year, 1, 1, 0, 0, 0, 0, now.Location())
}

// ShouldArchive 年龄 mtime 早于 cutoff 才归档。
func ShouldArchive(mtime, cutoff time.Time) bool {
	return mtime.Before(cutoff)
}

// MonthKey 用年龄 mtime 生成 YYYY-MM。
func MonthKey(mtime time.Time) string {
	return mtime.Format("2006-01")
}
