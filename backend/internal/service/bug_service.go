package service

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bugmanager/internal/errs"
	"bugmanager/internal/model"
	"bugmanager/internal/repository"

	"gorm.io/gorm"
	"regexp"
	"strconv"
)

type BugService struct {
	bugRepo    *repository.BugRepo
	projRepo   *repository.ProjectRepo
	userRepo   *repository.UserRepo
	histRepo   *repository.HistoryRepo
	notifRepo  *repository.NotificationRepo
	attachRepo *repository.AttachmentRepo
	uploadPath string
}

func NewBugService(
	bugRepo *repository.BugRepo,
	projRepo *repository.ProjectRepo,
	userRepo *repository.UserRepo,
	histRepo *repository.HistoryRepo,
	notifRepo *repository.NotificationRepo,
	attachRepo *repository.AttachmentRepo,
	uploadPath string,
) *BugService {
	return &BugService{bugRepo: bugRepo, projRepo: projRepo, userRepo: userRepo, histRepo: histRepo, notifRepo: notifRepo, attachRepo: attachRepo, uploadPath: uploadPath}
}

// 有效枚举
var (
	validStatusesBug = map[string]bool{"OPEN": true, "IN_PROGRESS": true, "RESOLVED": true, "CLOSED": true, "REOPENED": true}
	validSeverity    = map[string]bool{"BLOCKER": true, "CRITICAL": true, "MAJOR": true, "MINOR": true}
	validPriority    = map[string]bool{"P0": true, "P1": true, "P2": true, "P3": true}
)

// attachmentRefPatternRe 匹配描述中引用的附件
var attachmentRefPatternRe = regexp.MustCompile(`/api/v1/attachments/(\d+)`)

// bindReferencedAttachments 把描述中引用的无主附件绑定到 Bug
func (s *BugService) bindReferencedAttachments(bugID int64, content string) {
	if content == "" {
		return
	}
	for _, m := range attachmentRefPatternRe.FindAllStringSubmatch(content, -1) {
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		a, err := s.attachRepo.FindByID(id)
		if err != nil || a.BugID != 0 {
			continue
		}
		a.BugID = bugID
		_ = s.attachRepo.Update(a)
	}
}

// CreateBugInput 创建 Bug 入参
type CreateBugInput struct {
	ProjectID   int64  `json:"project_id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Severity    string `json:"severity" binding:"required"`
	Priority    string `json:"priority"`
	BugType     string `json:"bug_type"`
	Version     string `json:"version"`
	AssigneeID  *int64 `json:"assignee_id"`
}

// checkProjectAccess 检查操作人对项目的访问权限,返回项目
func (s *BugService) checkProjectAccess(operator *OperatorInfo, projectID int64) (*model.Project, error) {
	p, err := s.projRepo.FindByID(projectID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	if !operator.IsAdmin() {
		ok, err := s.projRepo.IsMember(projectID, operator.UserID)
		if err != nil {
			return nil, errs.ErrInternal
		}
		if !ok {
			return nil, errs.ErrForbidden
		}
	}
	return p, nil
}

// notify 给用户发站内通知(跳过自己)
func (s *BugService) notify(userID int64, bug *model.Bug, content string) {
	if userID == 0 || bug == nil {
		return
	}
	if err := s.notifRepo.Create(&model.Notification{
		UserID:   userID,
		BugID:    bug.ID,
		BugNo:    bug.BugNo,
		BugTitle: bug.Title,
		Content:  content,
	}); err != nil {
		log.Printf("创建通知失败: %v", err)
	}
}

func (s *BugService) recordHistory(bugID, userID int64, action, field, oldV, newV string) {
	if err := s.histRepo.Create(&model.BugHistory{
		BugID: bugID, UserID: userID, Action: action, Field: field, OldValue: oldV, NewValue: newV,
	}); err != nil {
		log.Printf("记录历史失败: %v", err)
	}
}

// Create 创建 Bug
func (s *BugService) Create(operator *OperatorInfo, in CreateBugInput) (*model.Bug, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return nil, errs.New(1301, 400, "标题不能为空")
	}
	if len(in.Title) > 256 {
		return nil, errs.New(1302, 400, "标题过长")
	}
	if !validSeverity[in.Severity] {
		return nil, errs.New(1303, 400, "严重程度无效")
	}
	if in.Priority == "" {
		in.Priority = "P2"
	}
	if !validPriority[in.Priority] {
		return nil, errs.New(1304, 400, "优先级无效")
	}

	p, err := s.checkProjectAccess(operator, in.ProjectID)
	if err != nil {
		return nil, err
	}
	if p.Status != "active" {
		return nil, errs.New(1305, 400, "项目已归档,无法创建 Bug")
	}

	// 生成编号: 项目KEY-自增
	seq, err := s.bugRepo.MaxBugSeq(p.ID, p.Key)
	if err != nil {
		return nil, errs.ErrInternal
	}
	bugNo := fmt.Sprintf("%s-%d", p.Key, seq+1)

	// 校验指派人
	if in.AssigneeID != nil && *in.AssigneeID > 0 {
		ok, err := s.projRepo.IsMember(p.ID, *in.AssigneeID)
		if err != nil {
			return nil, errs.ErrInternal
		}
		if !ok && !operator.IsAdmin() {
			return nil, errs.New(1306, 400, "指派人必须是项目成员")
		}
		if !ok {
			// 管理员指派非成员,自动加入项目
			_ = s.projRepo.AddMember(&model.ProjectMember{ProjectID: p.ID, UserID: *in.AssigneeID})
		}
	} else {
		in.AssigneeID = nil
	}

	bug := &model.Bug{
		ProjectID:   p.ID,
		BugNo:       bugNo,
		Title:       in.Title,
		Description: in.Description,
		Status:      "OPEN",
		Severity:    in.Severity,
		Priority:    in.Priority,
		BugType:     strings.TrimSpace(in.BugType),
		Version:     strings.TrimSpace(in.Version),
		CreatorID:   operator.UserID,
		AssigneeID:  in.AssigneeID,
	}
	// 并发创建可能编号冲突(唯一索引),自动递增重试
	var createErr error
	for i := 0; i < 3; i++ {
		createErr = s.bugRepo.Create(bug)
		if createErr == nil {
			break
		}
		seq++
		bug.BugNo = fmt.Sprintf("%s-%d", p.Key, seq+1)
	}
	if createErr != nil {
		log.Printf("创建 Bug 失败: %v", createErr)
		return nil, errs.ErrInternal
	}
	s.recordHistory(bug.ID, operator.UserID, "create", "", "", "")
	s.bindReferencedAttachments(bug.ID, in.Description)
	if in.AssigneeID != nil && *in.AssigneeID != operator.UserID {
		s.notify(*in.AssigneeID, bug, fmt.Sprintf("%s 已指派给你", bug.BugNo))
	}
	log.Printf("用户 %s 创建 Bug: %s", operator.Username, bugNo)
	return s.bugRepo.FindByID(bug.ID)
}

// UpdateBugInput 更新 Bug,所有字段可选
type UpdateBugInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
	Severity    *string `json:"severity"`
	Priority    *string `json:"priority"`
	BugType     *string `json:"bug_type"`
	Version     *string `json:"version"`
	AssigneeID  *int64  `json:"assignee_id"`
}

// statusLabel 状态中文
func statusLabel(s string) string {
	switch s {
	case "OPEN":
		return "待处理"
	case "IN_PROGRESS":
		return "处理中"
	case "RESOLVED":
		return "已解决"
	case "CLOSED":
		return "已关闭"
	case "REOPENED":
		return "重新打开"
	}
	return s
}

// Update 更新 Bug 字段并记录历史
func (s *BugService) Update(operator *OperatorInfo, bugID int64, in UpdateBugInput) (*model.Bug, error) {
	bug, err := s.bugRepo.FindByID(bugID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	// 基础权限:必须是项目成员或管理员
	if _, err := s.checkProjectAccess(operator, bug.ProjectID); err != nil {
		return nil, err
	}
	// 字段编辑权限:仅 创建人 / 负责人 / 管理员 可修改内容字段(状态除外,状态所有成员可流转)
	fieldEdit := operator.IsAdmin() || bug.CreatorID == operator.UserID ||
		(bug.AssigneeID != nil && *bug.AssigneeID == operator.UserID)
	fieldFields := map[string]bool{}
	if !fieldEdit {
		if in.Title != nil || in.Description != nil || in.Severity != nil ||
			in.Priority != nil || in.BugType != nil || in.Version != nil || in.AssigneeID != nil {
			return nil, errs.New(1311, 403, "只有创建人、负责人或管理员可以修改 Bug 字段")
		}
	}
	_ = fieldFields

	// 入参校验:无效枚举/超长字段直接报错,而不是静默忽略
	if in.Title != nil && len([]rune(strings.TrimSpace(*in.Title))) > 256 {
		return nil, errs.New(1302, 400, "标题过长")
	}
	if in.Severity != nil && !validSeverity[*in.Severity] {
		return nil, errs.New(1303, 400, "严重程度无效")
	}
	if in.Priority != nil && !validPriority[*in.Priority] {
		return nil, errs.New(1304, 400, "优先级无效")
	}
	if in.Status != nil && !validStatusesBug[*in.Status] {
		return nil, errs.New(1308, 400, "状态无效")
	}
	if in.Version != nil && len([]rune(*in.Version)) > 64 {
		return nil, errs.New(1309, 400, "影响版本过长")
	}
	if in.BugType != nil && len([]rune(*in.BugType)) > 32 {
		return nil, errs.New(1310, 400, "Bug 类型过长")
	}
	if in.Description != nil && len(*in.Description) > 65536 {
		return nil, errs.New(1312, 400, "描述内容过长")
	}

	if in.Title != nil && strings.TrimSpace(*in.Title) != "" && *in.Title != bug.Title {
		s.recordHistory(bugID, operator.UserID, "update", "标题", bug.Title, *in.Title)
		bug.Title = strings.TrimSpace(*in.Title)
	}
	if in.Description != nil && *in.Description != bug.Description {
		s.recordHistory(bugID, operator.UserID, "update", "描述", "", "")
		bug.Description = *in.Description
		s.bindReferencedAttachments(bugID, *in.Description)
	}
	if in.Severity != nil && *in.Severity != bug.Severity {
		s.recordHistory(bugID, operator.UserID, "update", "严重程度", bug.Severity, *in.Severity)
		bug.Severity = *in.Severity
	}
	if in.Priority != nil && *in.Priority != bug.Priority {
		s.recordHistory(bugID, operator.UserID, "update", "优先级", bug.Priority, *in.Priority)
		bug.Priority = *in.Priority
	}
	if in.BugType != nil && *in.BugType != bug.BugType {
		s.recordHistory(bugID, operator.UserID, "update", "Bug 类型", bug.BugType, *in.BugType)
		bug.BugType = *in.BugType
	}
	if in.Version != nil && *in.Version != bug.Version {
		s.recordHistory(bugID, operator.UserID, "update", "影响版本", bug.Version, *in.Version)
		bug.Version = *in.Version
	}

	// 指派人(先做存在性校验,避免前面的历史已写入而中途失败)
	if in.AssigneeID != nil {
		newID := *in.AssigneeID
		oldID := int64(0)
		if bug.AssigneeID != nil {
			oldID = *bug.AssigneeID
		}
		if newID != oldID && newID > 0 {
			if _, err := s.userRepo.FindByID(newID); err != nil {
				return nil, errs.New(1307, 400, "指派用户不存在")
			}
		}
		if newID != oldID {
			var oldName, newName = "未指派", "未指派"
			if newID > 0 {
				if u, err := s.userRepo.FindByID(newID); err == nil {
					newName = displayName(u)
				}
				// 自动加入项目成员
				if ok, _ := s.projRepo.IsMember(bug.ProjectID, newID); !ok {
					_ = s.projRepo.AddMember(&model.ProjectMember{ProjectID: bug.ProjectID, UserID: newID})
				}
			}
			if oldID > 0 {
				if u, err := s.userRepo.FindByID(oldID); err == nil {
					oldName = displayName(u)
				}
			}
			s.recordHistory(bugID, operator.UserID, "update", "负责人", oldName, newName)
			if newID > 0 {
				bug.AssigneeID = &newID
			} else {
				bug.AssigneeID = nil
			}
			if newID > 0 && newID != operator.UserID {
				s.notify(newID, bug, fmt.Sprintf("%s 已指派给你", bug.BugNo))
			}
		}
	}

	// 状态流转
	if in.Status != nil && *in.Status != bug.Status {
		oldStatus := bug.Status
		newStatus := *in.Status
		s.recordHistory(bugID, operator.UserID, "update", "状态", statusLabel(oldStatus), statusLabel(newStatus))
		bug.Status = newStatus
		now := time.Now()
		switch newStatus {
		case "RESOLVED":
			uid := operator.UserID
			bug.ResolverID = &uid
			bug.ResolvedAt = &now
		case "CLOSED":
			bug.ClosedAt = &now
			if bug.ResolvedAt == nil {
				bug.ResolvedAt = &now
			}
		case "REOPENED":
			// 重新打开 = 上次修复未通过验证,清空解决信息,回到待处理语义
			bug.ClosedAt = nil
			bug.ResolverID = nil
			bug.ResolvedAt = nil
		case "OPEN", "IN_PROGRESS":
			bug.ClosedAt = nil
		}
		// 通知创建人状态变化(自己操作不通知自己)
		if bug.CreatorID != operator.UserID {
			content := fmt.Sprintf("%s 状态变更:%s → %s", bug.BugNo, statusLabel(oldStatus), statusLabel(newStatus))
			s.notify(bug.CreatorID, bug, content)
		}
		// 重新打开时通知负责人
		if newStatus == "REOPENED" && bug.AssigneeID != nil && *bug.AssigneeID != operator.UserID {
			s.notify(*bug.AssigneeID, bug, fmt.Sprintf("%s 被重新打开", bug.BugNo))
		}
	}

	var saveErr error
	if in.Status != nil {
		// 状态变化需强制写可空字段(NULL 化)
		saveErr = s.bugRepo.UpdateStatus(bug)
	} else {
		saveErr = s.bugRepo.Update(bug)
	}
	if saveErr != nil {
		return nil, errs.ErrInternal
	}
	return s.bugRepo.FindByID(bugID)
}

// displayName 用户显示名
func displayName(u *model.User) string {
	if u.Nickname != "" {
		return u.Nickname
	}
	return u.Username
}

// ListQuery 列表查询参数
type ListQuery struct {
	ProjectID  int64
	Status     string
	Severity   string
	Priority   string
	BugType    string
	Assignee   int64
	Creator    int64
	Keyword    string
	Unresolved bool   // 只看未解决(待处理/处理中/重新打开),覆盖 Status
	Sort       string // bug_no | created_at | updated_at
	Order      string // asc | desc
	Page       int
	PageSize   int
}

func (s *BugService) List(operator *OperatorInfo, q ListQuery) ([]model.Bug, int64, int, error) {
	// 数据范围:普通用户只能看自己项目
	visibleIDs, err := s.projRepo.VisibleProjectIDs(operator.Role, operator.UserID)
	if err != nil {
		return nil, 0, q.PageSize, errs.ErrInternal
	}
	if visibleIDs != nil && len(visibleIDs) == 0 {
		return []model.Bug{}, 0, q.PageSize, nil
	}
	// 指定项目时校验权限
	if q.ProjectID > 0 {
		if _, err := s.checkProjectAccess(operator, q.ProjectID); err != nil {
			return nil, 0, q.PageSize, err
		}
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
	// 状态支持逗号分隔多值(如 OPEN,REOPENED)
	statuses := []string{}
	for _, s := range strings.Split(q.Status, ",") {
		if s != "" {
			statuses = append(statuses, s)
		}
	}
	// 只看未解决:覆盖状态筛选
	if q.Unresolved {
		statuses = []string{"OPEN", "IN_PROGRESS", "REOPENED"}
		q.Status = ""
	}
	f := repository.BugFilter{
		Statuses:   statuses,
		ProjectIDs: visibleIDs,
		ProjectID:  q.ProjectID,
		Status:     q.Status,
		Severity:   q.Severity,
		Priority:   q.Priority,
		BugType:    q.BugType,
		AssigneeID: q.Assignee,
		CreatorID:  q.Creator,
		Keyword:    strings.TrimSpace(q.Keyword),
		Sort:       q.Sort,
		Order:      q.Order,
		Page:       q.Page,
		PageSize:   q.PageSize,
	}
	bugs, total, err := s.bugRepo.List(f)
	return bugs, total, q.PageSize, err
}

func (s *BugService) Get(operator *OperatorInfo, bugID int64) (*model.Bug, error) {
	bug, err := s.bugRepo.FindByID(bugID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	if _, err := s.checkProjectAccess(operator, bug.ProjectID); err != nil {
		return nil, err
	}
	return bug, nil
}

func (s *BugService) Delete(operator *OperatorInfo, bugID int64) error {
	if !operator.IsAdmin() {
		return errs.ErrForbidden
	}
	bug, err := s.bugRepo.FindByID(bugID)
	if err != nil {
		return errs.ErrNotFound
	}
	// 记录附件路径,删除后清理磁盘文件
	atts, _ := s.attachRepo.ListByBugID(bugID)
	// 级联删除关联数据,避免孤儿记录
	if err := s.bugRepo.DeleteCascade(bugID); err != nil {
		return errs.ErrInternal
	}
	for _, a := range atts {
		abs := filepath.Join(s.uploadPath, filepath.Clean("/"+a.FilePath))
		if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
			log.Printf("删除 Bug 时清理附件文件失败(已忽略): %v", err)
		}
	}
	log.Printf("管理员 %s 删除 Bug: %s(含评论/附件/历史/通知)", operator.Username, bug.BugNo)
	return nil
}

func (s *BugService) ListHistory(operator *OperatorInfo, bugID int64) ([]model.BugHistory, error) {
	bug, err := s.bugRepo.FindByID(bugID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	if _, err := s.checkProjectAccess(operator, bug.ProjectID); err != nil {
		return nil, err
	}
	return s.histRepo.ListByBugID(bugID)
}

// ---------- Dashboard ----------

type DashboardData struct {
	OpenCount     int64       `json:"open_count"`
	ProgressCount int64       `json:"progress_count"`
	ResolvedCount int64       `json:"resolved_count"`
	TodayCount    int64       `json:"today_count"`
	Latest        []model.Bug `json:"latest"`
	Mine          []model.Bug `json:"mine"`
}

func (s *BugService) Dashboard(operator *OperatorInfo) (*DashboardData, error) {
	visibleIDs, err := s.projRepo.VisibleProjectIDs(operator.Role, operator.UserID)
	if err != nil {
		return nil, errs.ErrInternal
	}
	if visibleIDs != nil && len(visibleIDs) == 0 {
		return &DashboardData{Latest: []model.Bug{}, Mine: []model.Bug{}}, nil
	}
	counts, err := s.bugRepo.CountByStatus(visibleIDs)
	if err != nil {
		return nil, errs.ErrInternal
	}
	d := &DashboardData{}
	for _, c := range counts {
		switch c.Status {
		case "OPEN", "REOPENED":
			d.OpenCount += c.Count
		case "IN_PROGRESS":
			d.ProgressCount += c.Count
		case "RESOLVED":
			d.ResolvedCount += c.Count
		}
	}
	if d.TodayCount, err = s.bugRepo.CountToday(visibleIDs); err != nil {
		return nil, errs.ErrInternal
	}
	if d.Latest, err = s.bugRepo.LatestBugs(visibleIDs, 10); err != nil {
		return nil, errs.ErrInternal
	}
	if d.Mine, err = s.bugRepo.MyBugs(operator.UserID, visibleIDs, 10); err != nil {
		return nil, errs.ErrInternal
	}
	return d, nil
}

var _ = gorm.ErrRecordNotFound
