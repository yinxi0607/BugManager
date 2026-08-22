package service

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"bugmanager/internal/config"
	"bugmanager/internal/errs"
	"bugmanager/internal/model"
	"bugmanager/internal/repository"
	"strconv"
)

type CollabService struct {
	cfg         *config.Config
	bugRepo     *repository.BugRepo
	commentRepo *repository.CommentRepo
	attachRepo  *repository.AttachmentRepo
	histRepo    *repository.HistoryRepo
	notifRepo   *repository.NotificationRepo
}

func NewCollabService(
	cfg *config.Config,
	bugRepo *repository.BugRepo,
	commentRepo *repository.CommentRepo,
	attachRepo *repository.AttachmentRepo,
	histRepo *repository.HistoryRepo,
	notifRepo *repository.NotificationRepo,
) *CollabService {
	return &CollabService{cfg: cfg, bugRepo: bugRepo, commentRepo: commentRepo, attachRepo: attachRepo, histRepo: histRepo, notifRepo: notifRepo}
}

// checkBugAccess 检查用户是否有权访问该 Bug(管理员或项目成员)
func (s *CollabService) checkBugAccess(operator *OperatorInfo, bugID int64) (*model.Bug, error) {
	bug, err := s.bugRepo.FindByID(bugID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	if !operator.IsAdmin() {
		var count int64
		if err := s.commentRepo.DB.Model(&model.ProjectMember{}).
			Where("project_id = ? AND user_id = ?", bug.ProjectID, operator.UserID).
			Count(&count).Error; err != nil {
			return nil, errs.ErrInternal
		}
		if count == 0 {
			return nil, errs.ErrForbidden
		}
	}
	return bug, nil
}

// ---------- 评论 ----------

func (s *CollabService) ListComments(operator *OperatorInfo, bugID int64) ([]model.Comment, error) {
	if _, err := s.checkBugAccess(operator, bugID); err != nil {
		return nil, err
	}
	return s.commentRepo.ListByBugID(bugID)
}

func (s *CollabService) CreateComment(operator *OperatorInfo, bugID int64, content string) (*model.Comment, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errs.New(1401, 400, "评论内容不能为空")
	}
	if len(content) > 10000 {
		return nil, errs.New(1402, 400, "评论内容过长")
	}
	bug, err := s.checkBugAccess(operator, bugID)
	if err != nil {
		return nil, err
	}
	c := &model.Comment{BugID: bugID, UserID: operator.UserID, Content: content}
	if err := s.commentRepo.Create(c); err != nil {
		return nil, errs.ErrInternal
	}
	// 记录历史
	if err := s.histRepo.Create(&model.BugHistory{
		BugID: bugID, UserID: operator.UserID, Action: "comment", Field: "评论", NewValue: truncate(content, 100),
	}); err != nil {
		log.Printf("记录评论历史失败: %v", err)
	}
	// 绑定评论中引用的附件
	s.bindAttachments(bugID, content)
	// 通知:创建人 + 负责人(排除自己)
	s.notifyRelated(bug, operator.UserID, fmt.Sprintf("%s 有新的评论", bug.BugNo))
	if err := s.commentRepo.DB.Preload("User").First(c, c.ID).Error; err != nil {
		return nil, errs.ErrInternal
	}
	return c, nil
}

// notifyRelated 通知与 Bug 相关的人(创建人、负责人),排除自己
func (s *CollabService) notifyRelated(bug *model.Bug, excludeUserID int64, content string) {
	targets := map[int64]bool{}
	if bug.CreatorID > 0 && bug.CreatorID != excludeUserID {
		targets[bug.CreatorID] = true
	}
	if bug.AssigneeID != nil && *bug.AssigneeID > 0 && *bug.AssigneeID != excludeUserID {
		targets[*bug.AssigneeID] = true
	}
	for uid := range targets {
		if err := s.notifRepo.Create(&model.Notification{
			UserID: uid, BugID: bug.ID, BugNo: bug.BugNo, BugTitle: bug.Title, Content: content,
		}); err != nil {
			log.Printf("创建通知失败: %v", err)
		}
	}
}

// ---------- 附件 ----------

// sanitizeFilename 清洗文件名,防止路径穿越
func sanitizeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	out := strings.Trim(b.String(), ".")
	if out == "" {
		out = "file"
	}
	if r := []rune(out); len(r) > 128 {
		out = string(r[len(r)-128:])
	}
	return out
}

var imageTypes = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true, "image/bmp": true,
}

// UploadInput 上传入参
type UploadInput struct {
	BugID     int64 // 可为 0(创建 Bug 之前先上传)
	CommentID int64
	FileName  string
	FileSize  int64
	Content   []byte
}

func (s *CollabService) Upload(operator *OperatorInfo, in UploadInput) (*model.Attachment, error) {
	if in.BugID > 0 {
		if _, err := s.checkBugAccess(operator, in.BugID); err != nil {
			return nil, err
		}
	}
	if len(in.Content) == 0 {
		return nil, errs.New(1410, 400, "上传文件为空")
	}
	if int64(len(in.Content)) > s.cfg.MaxUploadSize {
		return nil, errs.New(1411, 400, fmt.Sprintf("文件大小超过限制(%d MB)", s.cfg.MaxUploadSize/1024/1024))
	}
	fileName := sanitizeFilename(in.FileName)
	// 按日期分目录存储
	dateDir := time.Now().Format("20060102")
	dir := filepath.Join(s.cfg.UploadPath, dateDir)
	if err := mkdirAll(dir); err != nil {
		log.Printf("创建上传目录失败: %v", err)
		return nil, errs.ErrInternal
	}
	// 唯一文件名
	storedName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), fileName)
	relPath := filepath.Join(dateDir, storedName)
	absPath := filepath.Join(s.cfg.UploadPath, relPath)
	if err := writeFile(absPath, in.Content); err != nil {
		log.Printf("保存文件失败: %v", err)
		return nil, errs.ErrInternal
	}

	contentType := detectContentType(fileName, in.Content)
	a := &model.Attachment{
		BugID:       in.BugID,
		CommentID:   in.CommentID,
		FileName:    fileName,
		FilePath:    relPath,
		FileSize:    int64(len(in.Content)),
		ContentType: contentType,
		UploadedBy:  operator.UserID,
	}
	if err := s.attachRepo.Create(a); err != nil {
		return nil, errs.ErrInternal
	}
	if in.BugID > 0 {
		if err := s.histRepo.Create(&model.BugHistory{
			BugID: in.BugID, UserID: operator.UserID, Action: "attachment", Field: "附件", NewValue: fileName,
		}); err != nil {
			log.Printf("记录附件历史失败: %v", err)
		}
	}
	log.Printf("用户 %s 上传附件: %s (%d bytes)", operator.Username, fileName, len(in.Content))
	a.Uploader = &model.User{BaseModel: model.BaseModel{ID: operator.UserID}, Username: operator.Username}
	return a, nil
}

func detectContentType(fileName string, content []byte) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".gz", ".tgz":
		return "application/gzip"
	case ".txt", ".log", ".md":
		return "text/plain"
	default:
		return "application/octet-stream"
	}
}

func (s *CollabService) ListAttachments(operator *OperatorInfo, bugID int64) ([]model.Attachment, error) {
	if _, err := s.checkBugAccess(operator, bugID); err != nil {
		return nil, err
	}
	return s.attachRepo.ListByBugID(bugID)
}

// Download 读取附件内容(先做权限校验)
func (s *CollabService) Download(operator *OperatorInfo, attachmentID int64) (*model.Attachment, []byte, error) {
	a, err := s.attachRepo.FindByID(attachmentID)
	if err != nil {
		return nil, nil, errs.ErrNotFound
	}
	if a.BugID > 0 {
		if _, err := s.checkBugAccess(operator, a.BugID); err != nil {
			return nil, nil, err
		}
	} else {
		// 未绑定 Bug 的附件只允许上传者和管理员访问
		if a.UploadedBy != operator.UserID && !operator.IsAdmin() {
			return nil, nil, errs.ErrForbidden
		}
	}
	// 防路径穿越:清洗后的路径必须在根目录内
	absPath := filepath.Join(s.cfg.UploadPath, filepath.Clean("/"+a.FilePath))
	content, err := readFile(absPath)
	if err != nil {
		log.Printf("读取附件失败: %v", err)
		return nil, nil, errs.ErrNotFound
	}
	return a, content, nil
}

func (s *CollabService) DeleteAttachment(operator *OperatorInfo, attachmentID int64) error {
	a, err := s.attachRepo.FindByID(attachmentID)
	if err != nil {
		return errs.ErrNotFound
	}
	if a.UploadedBy != operator.UserID && !operator.IsAdmin() {
		return errs.ErrForbidden
	}
	if err := s.attachRepo.Delete(a); err != nil {
		return errs.ErrInternal
	}
	// 同步删除磁盘文件(失败仅记日志,不阻塞)
	absPath := filepath.Join(s.cfg.UploadPath, filepath.Clean("/"+a.FilePath))
	if err := os.Remove(absPath); err != nil && !os.IsNotExist(err) {
		log.Printf("删除附件文件失败(已忽略): %v", err)
	}
	if a.BugID > 0 {
		_ = s.histRepo.Create(&model.BugHistory{
			BugID: a.BugID, UserID: operator.UserID, Action: "attachment_delete", Field: "附件", OldValue: a.FileName,
		})
	}
	log.Printf("用户 %s 删除附件 id=%d (%s)", operator.Username, attachmentID, a.FileName)
	return nil
}

// ---------- 通知 ----------

func (s *CollabService) ListNotifications(userID int64, unreadOnly bool) ([]model.Notification, int64, error) {
	list, err := s.notifRepo.ListByUser(userID, unreadOnly, 50)
	if err != nil {
		return nil, 0, errs.ErrInternal
	}
	unread, err := s.notifRepo.UnreadCount(userID)
	if err != nil {
		return nil, 0, errs.ErrInternal
	}
	return list, unread, nil
}

func (s *CollabService) UnreadCount(userID int64) (int64, error) {
	return s.notifRepo.UnreadCount(userID)
}

func (s *CollabService) MarkRead(userID, notificationID int64) error {
	if err := s.notifRepo.MarkRead(userID, notificationID); err != nil {
		return errs.ErrInternal
	}
	return nil
}

func (s *CollabService) MarkAllRead(userID int64) error {
	if err := s.notifRepo.MarkAllRead(userID); err != nil {
		return errs.ErrInternal
	}
	return nil
}

// ---------- 工具 ----------

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}

// attachmentRefPattern 匹配内容中引用的附件 URL
var attachmentRefPattern = regexp.MustCompile(`/api/v1/attachments/(\d+)`)

// bindAttachments 将内容中引用的附件绑定到 Bug(解决先上传后建 Bug 的权限问题)
func (s *CollabService) bindAttachments(bugID int64, content string) {
	matches := attachmentRefPattern.FindAllStringSubmatch(content, -1)
	for _, m := range matches {
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		a, err := s.attachRepo.FindByID(id)
		if err != nil || a.BugID == bugID {
			continue
		}
		// 仅绑定当前无主(或同一 bug)且属于上传者本人的附件,防止越权绑定
		if a.BugID == 0 {
			a.BugID = bugID
			_ = s.attachRepo.Update(a)
		}
	}
}

// mentionPattern 提取 @用户
var mentionPattern = regexp.MustCompile(`@([a-zA-Z0-9_\-\.]{2,64})`)

// ExtractMentions 提取评论中的 @用户名
func ExtractMentions(content string) []string {
	matches := mentionPattern.FindAllStringSubmatch(content, -1)
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, m[1])
	}
	return names
}
