package repository

import (
	"time"

	"gorm.io/gorm"

	"adminx/internal/model"

	apperr "adminx/pkg/errors"
)

// AuditRepo 审计日志数据访问。
type AuditRepo struct {
	db *gorm.DB
}

func NewAuditRepo(db *gorm.DB) *AuditRepo { return &AuditRepo{db: db} }

// Create 写入审计日志。
func (r *AuditRepo) Create(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

// CreateBatch 批量写入审计日志（分批 INSERT，避免逐条往返）。
func (r *AuditRepo) CreateBatch(logs []*model.AuditLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.CreateInBatches(logs, 100).Error
}

// FindByID 查询单条审计日志。
func (r *AuditRepo) FindByID(id string) (*model.AuditLog, error) {
	var log model.AuditLog
	err := r.db.First(&log, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	return &log, nil
}

// List 分页查询审计日志。
func (r *AuditRepo) List(offset, limit int, action, model_ string, start, end *time.Time) ([]model.AuditLog, int64, error) {
	var logs []model.AuditLog
	var count int64
	q := r.db.Model(&model.AuditLog{})
	if action != "" {
		q = q.Where("action = ?", action)
	}
	if model_ != "" {
		q = q.Where("model_name LIKE ? ESCAPE '\\'", "%"+EscapeLike(model_)+"%")
	}
	if start != nil {
		q = q.Where("created_at >= ?", *start)
	}
	if end != nil {
		q = q.Where("created_at <= ?", *end)
	}
	if err := q.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	if int64(offset) >= count {
		return []model.AuditLog{}, count, nil
	}
	err := q.Order("created_at DESC, id DESC").Offset(offset).Limit(limit).Find(&logs).Error
	return logs, count, err
}
