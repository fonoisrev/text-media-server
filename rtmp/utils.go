package rtmp

import "time"

// formatTimestamp 格式化时间戳为微秒精度，不包含年份
func formatTimestamp() string {
	now := time.Now()
	return now.Format("01-02 15:04:05.000000")
}
