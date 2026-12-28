package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"adminx/pkg/response"
)

// 未传（或清空）表示不限，明确的 false 不能退化成不限。失败时已向客户端解释具体字段。
func boolFilter(c *gin.Context, key string) (*bool, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		response.Fail(c, 400, key+" 必须是 true 或 false")
		return nil, false
	}
	return &value, true
}

func timeRange(c *gin.Context, from, to string) (*time.Time, *time.Time, bool) {
	var bounds [2]*time.Time
	for i, key := range []string{from, to} {
		if raw := c.Query(key); raw != "" {
			value, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				response.Fail(c, 400, key+" 时间格式错误，请使用带时区的时间，例如 2026-01-01T00:00:00Z")
				return nil, nil, false
			}
			// SQLite 按时间文本比较，边界需与 time.Now() 写入的本地时区一致。
			value = value.Local()
			bounds[i] = &value
		}
	}
	if bounds[0] != nil && bounds[1] != nil && bounds[0].After(*bounds[1]) {
		response.Fail(c, 400, "开始时间不能晚于结束时间")
		return nil, nil, false
	}
	return bounds[0], bounds[1], true
}
