package repository

import (
	"time"

	"gorm.io/gorm"

	"adminx/internal/model"
)

// JobRepo 定时任务数据访问。
type JobRepo struct {
	db *gorm.DB
}

func NewJobRepo(db *gorm.DB) *JobRepo { return &JobRepo{db: db} }

func (r *JobRepo) FindByID(id string) (*model.ScheduleJob, error) {
	var j model.ScheduleJob
	err := r.db.First(&j, "id = ?", id).Error
	return &j, err
}

func (r *JobRepo) List(offset, limit int, search string) ([]model.ScheduleJob, int64, error) {
	var jobs []model.ScheduleJob
	var count int64
	q := r.db.Model(&model.ScheduleJob{})
	if search != "" {
		q = q.Where("name LIKE ? ESCAPE '\\'", "%"+EscapeLike(search)+"%")
	}
	if err := q.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	if int64(offset) >= count {
		return []model.ScheduleJob{}, count, nil
	}
	err := q.Order("created_at DESC, id DESC").Offset(offset).Limit(limit).Find(&jobs).Error
	return jobs, count, err
}

// ActiveJobs 查询所有启用的任务（调度器启动时加载）。
func (r *JobRepo) ActiveJobs() ([]model.ScheduleJob, error) {
	var jobs []model.ScheduleJob
	err := r.db.Where("is_active = ?", true).Find(&jobs).Error
	return jobs, err
}

func (r *JobRepo) Create(j *model.ScheduleJob) error {
	return createWithFlags(r.db, j, j.IsActive, nil)
}

func (r *JobRepo) Update(j *model.ScheduleJob) error {
	return r.db.Save(j).Error
}

func (r *JobRepo) Delete(id string) error {
	return r.db.Delete(&model.ScheduleJob{}, "id = ?", id).Error
}

// ── JobLog ──

func (r *JobRepo) CreateLog(l *model.JobLog) error {
	return r.db.Create(l).Error
}

func (r *JobRepo) UpdateLog(l *model.JobLog) error {
	return r.db.Save(l).Error
}

// HasRunningLog 该任务在窗口内是否已有 running 状态的日志（手动执行防重入用）。
// 窗口外的 running 是进程崩溃/被 KILL 留下的陈迹，不忽略就会永久挡住该任务的手动执行。
func (r *JobRepo) HasRunningLog(jobID string, within time.Duration) (bool, error) {
	var count int64
	q := r.db.Model(&model.JobLog{}).Where("job_id = ? AND status = ?", jobID, "running")
	if within > 0 {
		q = q.Where("started_at >= ?", time.Now().Add(-within))
	}
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *JobRepo) ListLogs(offset, limit int, jobID, status string) ([]model.JobLog, int64, error) {
	var logs []model.JobLog
	var count int64
	q := r.db.Model(&model.JobLog{})
	if jobID != "" {
		q = q.Where("job_id = ?", jobID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	if int64(offset) >= count {
		return []model.JobLog{}, count, nil
	}
	err := q.Order("started_at DESC, id DESC").Offset(offset).Limit(limit).Find(&logs).Error
	return logs, count, err
}

// ── SchedulerHeartbeat ──

// heartbeatID 调度器心跳单例行 ID（与 model.SchedulerHeartbeat 的固定 ID 约定一致）。
const heartbeatID = "00000000-0000-0000-0000-000000000001"

// heartbeatTTL 心跳存活窗口（超过视为调度器未运行）。
const heartbeatTTL = 30 * time.Second

// WriteHeartbeat 写调度器心跳（固定单例 ID，幂等 upsert）。
// 时间由 Go 侧传入而非 SQL NOW()，postgres / sqlite 通用。
func (r *JobRepo) WriteHeartbeat() error {
	return r.db.Exec(`INSERT INTO scheduler_heartbeats (id, last_heartbeat, reload_pending)
		VALUES (?, ?, false)
		ON CONFLICT (id) DO UPDATE SET last_heartbeat = excluded.last_heartbeat`,
		heartbeatID, time.Now()).Error
}

// IsSchedulerAlive 检查调度器是否存活（heartbeatTTL 内有心跳）。
func (r *JobRepo) IsSchedulerAlive() (bool, error) {
	var count int64
	err := r.db.Raw(`SELECT COUNT(*) FROM scheduler_heartbeats
		WHERE id = ? AND last_heartbeat > ?`,
		heartbeatID, time.Now().Add(-heartbeatTTL)).Scan(&count).Error
	return count > 0, err
}

// SetReloadPending 标记调度器需要重载（跨进程通知：web 进程写，调度器进程消费）。
// 插入分支不写 last_heartbeat：心跳只能由调度器进程自己写，否则 web 进程一旦调 reload，
// 心跳活性判定就会把“根本没启动的调度器”误报成在线。
func (r *JobRepo) SetReloadPending() error {
	return r.db.Exec(`INSERT INTO scheduler_heartbeats (id, last_heartbeat, reload_pending)
		VALUES (?, NULL, true)
		ON CONFLICT (id) DO UPDATE SET reload_pending = true`,
		heartbeatID).Error
}

// ConsumeReloadPending 原子读取并清除 reload_pending，返回是否被置位。
// 单条 UPDATE + WHERE reload_pending = true：多消费者并发时只有一个能拿到 true（不改原子性）。
// 不用 CTE + RETURNING，因为 SQLite 的 WITH 不支持数据修改语句。
func (r *JobRepo) ConsumeReloadPending() (bool, error) {
	res := r.db.Exec(`UPDATE scheduler_heartbeats SET reload_pending = false
		WHERE id = ? AND reload_pending = true`, heartbeatID)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
