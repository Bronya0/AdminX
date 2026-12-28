package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	apperr "adminx/pkg/errors"

	"adminx/internal/model"
	"adminx/internal/repository"
)

// maxDispatchBatches 同时进行的外发批次上限（每次通知一个批次）。
const maxDispatchBatches = 8

// NotificationService 通知中心。
type NotificationService struct {
	db         *gorm.DB
	repo       *repository.NotificationRepo
	log        *slog.Logger
	httpClient *http.Client
	// dispatchSem 用带缓冲 channel 当信号量：通知外发是尽力而为，
	// 堆积时丢掉批次并记 warn，而不是无限起 goroutine 把内存/连接打满。
	dispatchSem chan struct{}
}

func NewNotificationService(db *gorm.DB, repo *repository.NotificationRepo, logger *slog.Logger) *NotificationService {
	return &NotificationService{
		db:          db,
		repo:        repo,
		log:         logger,
		httpClient:  &http.Client{Timeout: 10 * time.Second},
		dispatchSem: make(chan struct{}, maxDispatchBatches),
	}
}

// CreateInput 创建通知入参。
type NotificationCreateInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
	Type    string `json:"notification_type"` // info/success/warning/error
	UserID  string `json:"user_id"`           // 空 = 广播
}

// Create 创建通知 + 异步触发 webhook 外发。
func (s *NotificationService) Create(ctx context.Context, in NotificationCreateInput) (*model.Notification, error) {
	nType := in.Type
	if nType == "" {
		nType = "info"
	}
	n := &model.Notification{
		Title:            in.Title,
		Content:          in.Content,
		NotificationType: nType,
	}
	if in.UserID != "" {
		uid := in.UserID
		n.UserID = &uid
	}
	if err := s.repo.Create(n); err != nil {
		return nil, apperr.ErrInternal
	}

	// 异步触发 webhook（信号驱动，独立 goroutine 内已 recover）
	// 名额非阻塞获取：拿不到就放弃本次外发（通知本身已入库，外发本来就是尽力而为）。
	select {
	case s.dispatchSem <- struct{}{}:
		go func() {
			defer func() { <-s.dispatchSem }()
			s.dispatchWebhooks(context.Background(), n)
		}()
	default:
		if s.log != nil {
			s.log.Warn("webhook 外发并发已满，跳过本次通知", "notification_id", n.ID)
		}
	}
	return n, nil
}

// ListByUser 查询用户通知。
func (s *NotificationService) ListByUser(offset, limit int, userID string, unreadOnly bool) ([]model.Notification, int64, error) {
	return s.repo.ListByUser(offset, limit, userID, unreadOnly)
}

// UnreadCount 未读数。
func (s *NotificationService) UnreadCount(userID string) (int64, error) {
	return s.repo.UnreadCount(userID)
}

// MarkRead 标记单条已读（校验归属：仅本人或广播通知可标记）。
func (s *NotificationService) MarkRead(id, userID string) error {
	// 先校验该通知属于当前用户或是广播通知，防止越权标记他人通知
	var n model.Notification
	err := s.db.Select("id").First(&n, "id = ? AND (user_id IS NULL OR user_id = ?)", id, userID).Error
	if err != nil {
		return apperr.ErrNotFound
	}
	if err := s.repo.MarkRead(id, userID); err != nil {
		return apperr.ErrInternal
	}
	return nil
}

// MarkAllRead 标记全部已读。
func (s *NotificationService) MarkAllRead(userID string) error {
	if err := s.repo.MarkAllRead(userID); err != nil {
		return apperr.ErrInternal
	}
	return nil
}

// ── Webhook 管理 ──

func (s *NotificationService) ListWebhooks(offset, limit int) ([]model.WebhookConfigDTO, int64, error) {
	items, count, err := s.repo.ListWebhooks(offset, limit)
	if err != nil {
		return nil, 0, err
	}
	return model.ToWebhookConfigDTOList(items), count, nil
}

// WebhookInput webhook 创建/更新入参（白名单字段，杜绝 map 直通 Updates 的任意列写入）。
type WebhookInput struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Secret   string `json:"secret"`
	Events   string `json:"events"`
	IsActive *bool  `json:"is_active"`
}

func (s *NotificationService) CreateWebhook(in WebhookInput) (*model.WebhookConfigDTO, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return nil, apperr.New(400, "请填写 Webhook 名称")
	}
	if !validWebhookURL(in.URL) {
		return nil, apperr.New(400, "webhook URL 非法")
	}
	events := in.Events
	if events == "" {
		events = "info,success,warning,error"
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	w := &model.WebhookConfig{
		Name:     in.Name,
		URL:      in.URL,
		Secret:   in.Secret,
		Events:   events,
		IsActive: isActive,
	}
	if err := s.repo.CreateWebhook(w); err != nil {
		return nil, apperr.ErrInternal
	}
	dto := model.ToWebhookConfigDTO(w)
	return &dto, nil
}

func (s *NotificationService) UpdateWebhook(id string, in WebhookInput) (*model.WebhookConfigDTO, error) {
	if in.URL != "" && !validWebhookURL(in.URL) {
		return nil, apperr.New(400, "webhook URL 非法")
	}
	updates := map[string]interface{}{}
	if in.Name != "" {
		if strings.TrimSpace(in.Name) == "" {
			return nil, apperr.New(400, "请填写 Webhook 名称")
		}
		updates["name"] = strings.TrimSpace(in.Name)
	}
	if in.URL != "" {
		updates["url"] = in.URL
	}
	if in.Secret != "" {
		updates["secret"] = in.Secret
	}
	if in.Events != "" {
		updates["events"] = in.Events
	}
	if in.IsActive != nil {
		updates["is_active"] = *in.IsActive
	}
	if len(updates) > 0 {
		if err := s.db.Model(&model.WebhookConfig{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, apperr.ErrInternal
		}
	}
	var w model.WebhookConfig
	if err := s.db.First(&w, "id = ?", id).Error; err != nil {
		return nil, apperr.ErrNotFound
	}
	dto := model.ToWebhookConfigDTO(&w)
	return &dto, nil
}

func (s *NotificationService) DeleteWebhook(id string) error {
	return s.repo.DeleteWebhook(id)
}

func (s *NotificationService) ListWebhookLogs(offset, limit int, webhookID string) ([]model.WebhookLog, int64, error) {
	return s.repo.ListWebhookLogs(offset, limit, webhookID)
}

// ── Webhook 外发 ──

// dispatchWebhooks 向所有匹配的活跃 webhook 发送通知。
// 在独立 goroutine 中运行，内部 recover 防止 panic 杀死进程。
// 有界 worker（最多 5 并发）：不每通知无限制起 goroutine，避免 webhook 堆积打爆 goroutine/连接数。
func (s *NotificationService) dispatchWebhooks(ctx context.Context, n *model.Notification) {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("dispatchWebhooks panic", "panic", r)
		}
	}()
	configs, err := s.repo.ActiveWebhooks()
	if err != nil {
		s.log.Error("查询活跃 webhook 失败", "error", err)
		return
	}
	const maxWebhookWorkers = 5
	sem := make(chan struct{}, maxWebhookWorkers)
	var wg sync.WaitGroup
	for i := range configs {
		cfg := &configs[i]
		if !matchEvent(cfg.Events, n.NotificationType) {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			s.sendWebhook(ctx, cfg, n)
		}()
	}
	wg.Wait()
}

// sendWebhook 发送单个 webhook（HMAC-SHA256 签名。
func (s *NotificationService) sendWebhook(ctx context.Context, cfg *model.WebhookConfig, n *model.Notification) {
	payload := map[string]interface{}{
		"event":      n.NotificationType,
		"title":      n.Title,
		"content":    n.Content,
		"created_at": n.CreatedAt.Format(time.RFC3339),
	}
	body, _ := json.Marshal(payload)
	notificationID := n.ID
	s.deliver(ctx, cfg, body, &notificationID)
}

// WebhookDeliveryResult 单次投递结果。
//
// 测试发送要把“对方到底收没收到”如实告诉操作人，所以投递结果用返回值表达，
// 而不是只记日志：历史上这个按钮调的是一个不存在的接口，界面照样提示“测试消息已发送”。
type WebhookDeliveryResult struct {
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
}

// deliver 投递一次 webhook 并落外发日志。
// body 由调用方组装：正式通知带 event/title/content，“测试”带 event=test；
// notificationID 为空表示不是由某条通知触发（测试发送）。
func (s *NotificationService) deliver(
	ctx context.Context,
	cfg *model.WebhookConfig,
	body []byte,
	notificationID *string,
) *WebhookDeliveryResult {
	// 校验 webhook URL 合法性，防止非法 URL 导致 NewRequest 返回 nil 后 panic
	if !validWebhookURL(cfg.URL) {
		s.log.Warn("webhook URL 非法，跳过发送", "name", cfg.Name, "url", cfg.URL)
		return &WebhookDeliveryResult{
			Message: "webhook URL 非法（仅允许 http/https，且不能指向本机或内网）",
		}
	}

	headers := map[string]string{"Content-Type": "application/json"}
	if cfg.Secret != "" {
		mac := hmac.New(sha256.New, []byte(cfg.Secret))
		mac.Write(body)
		headers["X-Signature"] = hex.EncodeToString(mac.Sum(nil))
	}

	req, err := http.NewRequestWithContext(ctx, "POST", cfg.URL, bytes.NewReader(body))
	if err != nil {
		s.log.Warn("构造 webhook 请求失败", "name", cfg.Name, "error", err)
		return &WebhookDeliveryResult{Message: "构造请求失败: " + err.Error()}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := s.httpClient.Do(req)
	logEntry := &model.WebhookLog{WebhookID: cfg.ID, NotificationID: notificationID}

	if err != nil {
		logEntry.Status = "failed"
		logEntry.ErrorMessage = err.Error()
		_ = s.repo.CreateWebhookLog(logEntry)
		s.log.Warn("webhook 发送失败", "name", cfg.Name, "error", err)
		return &WebhookDeliveryResult{Message: "请求发送失败: " + err.Error()}
	}
	defer resp.Body.Close()

	status := resp.StatusCode
	logEntry.Status = map[bool]string{true: "success", false: "failed"}[status < 400]
	logEntry.ResponseStatus = &status
	// 简化: 不读 body 详情

	if err := s.repo.CreateWebhookLog(logEntry); err != nil {
		s.log.Warn("写 webhook 日志失败", "error", err)
	}
	s.log.Info("webhook 已发送", "name", cfg.Name, "status", status)

	if status >= 400 {
		return &WebhookDeliveryResult{StatusCode: status, Message: fmt.Sprintf("对方返回 HTTP %d", status)}
	}
	return &WebhookDeliveryResult{OK: true, StatusCode: status}
}

// TestWebhook 向指定 webhook 发一条测试消息，把真实投递结果返回给操作人。
//
// 与正式外发的差别：不按 is_active / events 过滤（正在配置的 webhook 也要能测通），
// 载荷的 event 是 test，外发日志的 notification_id 为空（不是由某条通知触发）。
func (s *NotificationService) TestWebhook(ctx context.Context, id string) (*WebhookDeliveryResult, error) {
	var cfg model.WebhookConfig
	if err := s.db.First(&cfg, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, apperr.ErrInternal
	}

	body, err := json.Marshal(map[string]interface{}{
		"event":      "test",
		"title":      "测试消息",
		"content":    "这是 AdminX 通知中心发出的测试消息，用于验证 webhook 是否可达。",
		"created_at": time.Now().Format(time.RFC3339),
	})
	if err != nil {
		return nil, apperr.ErrInternal
	}

	return s.deliver(ctx, &cfg, body, nil), nil
}

// validWebhookURL 校验 webhook URL（必须 http/https 且能解析出 host，scheme 大小写不敏感），
// 并拒绝指向本机/内网的字面量地址：外发请求由服务端发起，允许内网地址等于给
// "有通知菜单权限"的用户一个 SSRF 跳板（典型目标是云元数据 169.254.169.254）。
// 注意：这里只查字面量 IP 与 localhost，不做 DNS 解析，
// 因此"域名解析到内网"仍能绕过，生产建议配合出口网络隔离。
func validWebhookURL(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
			ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
			return false
		}
	}
	return true
}

// matchEvent 检查事件类型是否在 webhook 关注列表中。
// 空 events 表示匹配所有。
func matchEvent(eventsCSV, eventType string) bool {
	if eventsCSV == "" {
		return true
	}
	for _, e := range strings.Split(eventsCSV, ",") {
		if strings.TrimSpace(e) == eventType {
			return true
		}
	}
	return false
}

func (s *NotificationService) GetWebhook(id string) (*model.WebhookConfigDTO, error) {
	var cfg model.WebhookConfig
	if err := s.db.First(&cfg, "id = ?", id).Error; err != nil {
		return nil, apperr.ErrNotFound
	}
	dto := model.ToWebhookConfigDTO(&cfg)
	return &dto, nil
}
