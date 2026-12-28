package main

import (
	"context"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm/logger"
)

// 只保留计数，绝不把 SQL、参数或用户数据写入日志。
type queryMeter struct {
	logger.Interface
	mu            sync.Mutex
	count, totals int
}

func (m *queryMeter) Trace(_ context.Context, _ time.Time, fn func() (string, int64), _ error) {
	sql, _ := fn()
	sql = strings.ToLower(strings.TrimSpace(sql))
	if !strings.HasPrefix(sql, "select") {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.count++
	if strings.Contains(sql, "count(") {
		m.totals++
	}
}

func (m *queryMeter) take() (int, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, c := m.count, m.totals
	m.count, m.totals = 0, 0
	return n, c
}

func (a *apiSuite) checkQueryBudget() {
	// 每次请求需要 1 次 JWT 用户读取，分页额外 1 次总数查询。
	meter := a.meter
	for _, path := range []string{
		"accounts/users/", "accounts/roles/", "accounts/login-logs/", "audit/",
		"cluster/nodes/", "cluster/components/", "config/", "files/records/",
		"jobs/", "jobs/logs/", "notification/messages/", "notification/webhooks/", "notification/webhook-logs/",
	} {
		meter.take()
		data := a.get(path + "?page=10000&size=200").(object)
		rows, ok := data["results"].([]any)
		if !ok || len(rows) != 0 || data["next"] != nil && data["next"] != "" {
			a.t.Errorf("%s: expected empty array and no next link", path)
		}
		n, c := meter.take()
		a.t.Logf("budget %s: selects=%d counts=%d", path, n, c)
		if n != 2 || c != 1 {
			a.t.Errorf("%s: want only user lookup and count; got %d selects, %d counts", path, n, c)
		}
	}
	// 同一采样窗口内，后台仪表盘只查基础统计、节点分组和最近登录。
	a.get("monitor/resources/")
	meter.take()
	data := a.get("common/dashboard/stats/").(object)
	n, c := meter.take()
	a.t.Logf("budget dashboard: selects=%d counts=%d", n, c)
	if n != 4 {
		a.t.Errorf("dashboard: want user lookup and 3 queries, got %d", n)
	}
	if data["user_count"] != float64(1) || data["role_count"] != float64(0) || data["menu_count"] != float64(0) {
		a.t.Error("dashboard must exclude deleted users and reflect remaining roles and menus")
	}
}
