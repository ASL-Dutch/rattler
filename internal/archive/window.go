package archive

import (
	"fmt"
	"time"
)

// ParseHHMM 解析 05:00 这类窗口时刻。
func ParseHHMM(s string) (hour, min int, err error) {
	var h, m int
	if _, err = fmt.Sscanf(s, "%d:%d", &h, &m); err != nil {
		return 0, 0, err
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, fmt.Errorf("invalid time %s", s)
	}
	return h, m, nil
}

// InWindow 判断 now 是否落在 [start, end) 。
func InWindow(now time.Time, startHHMM, endHHMM string) bool {
	sh, sm, err1 := ParseHHMM(startHHMM)
	eh, em, err2 := ParseHHMM(endHHMM)
	if err1 != nil || err2 != nil {
		return false
	}
	mins := now.Hour()*60 + now.Minute()
	start := sh*60 + sm
	end := eh*60 + em
	if start == end {
		return false
	}
	if start < end {
		return mins >= start && mins < end
	}
	return mins >= start || mins < end
}
