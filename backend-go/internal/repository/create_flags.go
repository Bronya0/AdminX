package repository

import "gorm.io/gorm"

// createWithFlags 保留 GORM 的建表默认值以及直接建模的历史语义。
// 服务已将省略的开关解析为 true。显式 false 会被 Create 改回 true，必须在提交前按列还原。
// 仅由仓储传入固定列名；正常启用的新增没有额外事务或 UPDATE。
func createWithFlags(db *gorm.DB, row any, active bool, visible *bool) error {
	disabled := !active
	hidden := visible != nil && !*visible
	if !disabled && !hidden {
		return db.Create(row).Error
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(row).Error; err != nil {
			return err
		}
		fields := make(map[string]any, 2)
		if disabled {
			fields["is_active"] = false
		}
		if hidden {
			fields["is_visible"] = false
		}
		return tx.Model(row).UpdateColumns(fields).Error
	})
}
