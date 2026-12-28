package repository

import (
	"context"

	"gorm.io/gorm"
)

// DashboardCounts 的三个标量子查询共用一条连接和同一个语句级快照。
type DashboardCounts struct {
	UserCount int64
	RoleCount int64
	MenuCount int64
}

func CountDashboard(ctx context.Context, db *gorm.DB) (DashboardCounts, error) {
	var totals DashboardCounts
	err := db.WithContext(ctx).Raw(`SELECT
		(SELECT COUNT(*) FROM users WHERE deleted_at IS NULL) AS user_count,
		(SELECT COUNT(*) FROM roles) AS role_count,
		(SELECT COUNT(*) FROM menus WHERE is_active = ?) AS menu_count`, true).Scan(&totals).Error
	return totals, err
}
