package repository

import (
	"strings"
	"time"

	"bugmanager/internal/model"

	"gorm.io/gorm"
)

// BugFilter Bug 列表过滤条件
type BugFilter struct {
	ProjectIDs []int64 // 可见项目范围
	ProjectID  int64
	Status     string
	Statuses   []string // 多状态(IN 查询),优先于 Status
	Severity   string
	Priority   string
	BugType    string
	AssigneeID int64
	CreatorID  int64
	Keyword    string
	Sort       string // bug_no | created_at | updated_at,默认 bug_no
	Order      string // asc | desc,默认 asc
	Page       int
	PageSize   int
}

type BugRepo struct{ DB *gorm.DB }

func (r *BugRepo) buildQuery(f BugFilter) *gorm.DB {
	q := r.DB.Model(&model.Bug{})
	if f.ProjectIDs != nil {
		q = q.Where("bugs.project_id IN ?", f.ProjectIDs)
	}
	if f.ProjectID > 0 {
		q = q.Where("bugs.project_id = ?", f.ProjectID)
	}
	if len(f.Statuses) > 0 {
		q = q.Where("bugs.status IN ?", f.Statuses)
	} else if f.Status != "" {
		q = q.Where("bugs.status = ?", f.Status)
	}
	if f.Severity != "" {
		q = q.Where("bugs.severity = ?", f.Severity)
	}
	if f.Priority != "" {
		q = q.Where("bugs.priority = ?", f.Priority)
	}
	if f.BugType != "" {
		q = q.Where("bugs.bug_type = ?", f.BugType)
	}
	if f.AssigneeID > 0 {
		q = q.Where("bugs.assignee_id = ?", f.AssigneeID)
	}
	if f.CreatorID > 0 {
		q = q.Where("bugs.creator_id = ?", f.CreatorID)
	}
	if f.Keyword != "" {
		kw := "%" + strings.ToLower(f.Keyword) + "%"
		q = q.Where("(LOWER(bugs.bug_no) LIKE ? OR LOWER(bugs.title) LIKE ? OR LOWER(bugs.description) LIKE ?)", kw, kw, kw)
	}
	return q
}

// bugNoSeqExpr 返回 bug_no 数字后序号的表达式(兼容 SQLite / Postgres),
// 用于按编号数值排序,避免 KEY-10 < KEY-9 的字符串排序问题
func (r *BugRepo) bugNoSeqExpr() string {
	if r.DB.Dialector.Name() == "postgres" {
		return "CAST(SPLIT_PART(bugs.bug_no, '-', 2) AS INTEGER)"
	}
	return "CAST(SUBSTR(bugs.bug_no, INSTR(bugs.bug_no, '-') + 1) AS INTEGER)"
}

// orderClause 列表排序子句(默认:编号降序)
func (r *BugRepo) orderClause(f BugFilter) string {
	order := strings.ToLower(f.Order)
	if order != "asc" && order != "desc" {
		order = "desc"
	}
	switch f.Sort {
	case "created_at":
		return "bugs.created_at " + order + ", bugs.id " + order
	case "updated_at":
		return "bugs.updated_at " + order + ", bugs.id " + order
	default:
		// 按编号:同项目聚在一起,组内按编号数字序
		return "bugs.project_id " + order + ", " + r.bugNoSeqExpr() + " " + order
	}
}

func (r *BugRepo) List(f BugFilter) ([]model.Bug, int64, error) {
	var bugs []model.Bug
	var total int64

	q := r.buildQuery(f)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := q.
		Preload("Project").
		Preload("Creator").
		Preload("Assignee").
		Order(r.orderClause(f)).
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&bugs).Error
	return bugs, total, err
}

func (r *BugRepo) FindByID(id int64) (*model.Bug, error) {
	var b model.Bug
	err := r.DB.
		Preload("Project").
		Preload("Creator").
		Preload("Assignee").
		Preload("Resolver").
		First(&b, id).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BugRepo) FindByBugNo(bugNo string) (*model.Bug, error) {
	var b model.Bug
	err := r.DB.Preload("Project").Where("bug_no = ?", bugNo).First(&b).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BugRepo) Create(b *model.Bug) error {
	return r.DB.Create(b).Error
}

func (r *BugRepo) Update(b *model.Bug) error {
	// 关键:剥离已 Preload 的关联对象。
	// 否则 Save 进入 association 模式,会用旧 Assignee/Resolver 对象的主键反向覆盖
	// assignee_id/resolver_id 外键,导致"修改负责人不生效"。
	b.Project = nil
	b.Creator = nil
	b.Assignee = nil
	b.Resolver = nil
	// Omit 关联字段做双保险:即使未来有人重新塞入关联对象也不会触发 association 保存
	return r.DB.Omit("Project", "Creator", "Assignee", "Resolver").Save(b).Error
}

// UpdateStatus 保存状态流转,强制更新可空字段(ResolverID/ResolvedAt/ClosedAt 可置 NULL)
// GORM 的 Save/Updates(struct) 会跳过 nil 指针字段,必须用 map 指定列。
// 注意:必须带上全部业务字段,否则"状态+负责人"等组合修改会丢失非状态列。
func (r *BugRepo) UpdateStatus(b *model.Bug) error {
	b.Project = nil
	b.Creator = nil
	b.Assignee = nil
	b.Resolver = nil
	return r.DB.Model(b).
		Select("Title", "Description", "Status", "Severity", "Priority", "BugType", "Version", "AssigneeID", "ResolverID", "ResolvedAt", "ClosedAt").
		Updates(map[string]interface{}{
			"title":       b.Title,
			"description": b.Description,
			"status":      b.Status,
			"severity":    b.Severity,
			"priority":    b.Priority,
			"bug_type":    b.BugType,
			"version":     b.Version,
			"assignee_id": b.AssigneeID,
			"resolver_id": b.ResolverID,
			"resolved_at": b.ResolvedAt,
			"closed_at":   b.ClosedAt,
		}).Error
}

func (r *BugRepo) Delete(id int64) error {
	return r.DB.Delete(&model.Bug{}, id).Error
}

// DeleteCascade 删除 Bug 及其全部关联数据(评论/附件记录/历史/通知),事务保证
func (r *BugRepo) DeleteCascade(bugID int64) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("bug_id = ?", bugID).Delete(&model.Comment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bug_id = ?", bugID).Delete(&model.Attachment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bug_id = ?", bugID).Delete(&model.BugHistory{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bug_id = ?", bugID).Delete(&model.Notification{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Bug{}, bugID).Error
	})
}

// MaxBugSeq 返回项目内最大 Bug 序号(根据 bug_no 前缀解析)
func (r *BugRepo) MaxBugSeq(projectID int64, key string) (int, error) {
	var maxNo string
	// 取项目内 ID 最大的 Bug 的编号
	err := r.DB.Model(&model.Bug{}).
		Where("project_id = ?", projectID).
		Order("id DESC").
		Limit(1).
		Pluck("bug_no", &maxNo).Error
	if err != nil || maxNo == "" {
		return 0, err
	}
	maxNo = strings.TrimPrefix(maxNo, key+"-")
	n := 0
	for _, c := range maxNo {
		if c < '0' || c > '9' {
			return 0, nil
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}

// ---------- 统计(Dashboard) ----------

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

func (r *BugRepo) CountByStatus(projectIDs []int64) ([]StatusCount, error) {
	var res []StatusCount
	q := r.DB.Model(&model.Bug{}).Select("status, COUNT(*) as count")
	if projectIDs != nil {
		q = q.Where("project_id IN ?", projectIDs)
	}
	err := q.Group("status").Scan(&res).Error
	return res, err
}

func (r *BugRepo) CountToday(projectIDs []int64) (int64, error) {
	var n int64
	// 本地时区今日零点(Truncate 是按 UTC 对齐的,不能用)
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	q := r.DB.Model(&model.Bug{}).Where("created_at >= ?", start)
	if projectIDs != nil {
		q = q.Where("project_id IN ?", projectIDs)
	}
	err := q.Count(&n).Error
	return n, err
}

// LatestBugs 最新 Bug(按编号降序),用于 Dashboard
func (r *BugRepo) LatestBugs(projectIDs []int64, limit int) ([]model.Bug, error) {
	var bugs []model.Bug
	q := r.DB.Model(&model.Bug{}).
		Preload("Project").
		Preload("Creator").
		Preload("Assignee")
	if projectIDs != nil {
		q = q.Where("project_id IN ?", projectIDs)
	}
	err := q.Order(r.orderClause(BugFilter{})).Limit(limit).Find(&bugs).Error
	return bugs, err
}

func (r *BugRepo) MyBugs(userID int64, projectIDs []int64, limit int) ([]model.Bug, error) {
	var bugs []model.Bug
	q := r.DB.Model(&model.Bug{}).
		Preload("Project").
		Preload("Creator").
		Preload("Assignee").
		Where("assignee_id = ? OR creator_id = ?", userID, userID).
		Where("status != ?", "CLOSED") // 已关闭的不再出现在"我的 Bug"
	// 只显示可见项目内的 Bug(被移出项目后不再泄露)
	if projectIDs != nil {
		q = q.Where("project_id IN ?", projectIDs)
	}
	err := q.Order(r.orderClause(BugFilter{})).Limit(limit).Find(&bugs).Error
	return bugs, err
}
