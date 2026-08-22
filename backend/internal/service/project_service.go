package service

import (
	"log"
	"strings"

	"bugmanager/internal/errs"
	"bugmanager/internal/model"
	"bugmanager/internal/repository"

	"gorm.io/gorm"
)

type ProjectService struct {
	repo     *repository.ProjectRepo
	userRepo *repository.UserRepo
}

func NewProjectService(repo *repository.ProjectRepo, userRepo *repository.UserRepo) *ProjectService {
	return &ProjectService{repo: repo, userRepo: userRepo}
}

var validStatuses = map[string]bool{"active": true, "archived": true}

type CreateProjectInput struct {
	Name        string `json:"name" binding:"required"`
	Key         string `json:"key" binding:"required"`
	Description string `json:"description"`
}

// sanitizeKey 项目 KEY 只保留大写字母数字
func sanitizeKey(key string) string {
	key = strings.ToUpper(strings.TrimSpace(key))
	var b strings.Builder
	for _, c := range key {
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		}
	}
	return b.String()
}

func (s *ProjectService) Create(operator *OperatorInfo, in CreateProjectInput) (*model.Project, error) {
	in.Name = strings.TrimSpace(in.Name)
	key := sanitizeKey(in.Key)
	if in.Name == "" {
		return nil, errs.New(1201, 400, "项目名称不能为空")
	}
	if len(key) < 2 || len(key) > 16 {
		return nil, errs.New(1202, 400, "项目 KEY 必须是 2-16 位大写字母或数字")
	}
	if exists, err := s.repo.KeyExists(key, 0); err != nil {
		return nil, errs.ErrInternal
	} else if exists {
		return nil, errs.ErrProjectKeyExists
	}
	p := &model.Project{
		Name:        in.Name,
		Key:         key,
		Description: strings.TrimSpace(in.Description),
		Status:      "active",
		CreatedBy:   operator.UserID,
	}
	if err := s.repo.Create(p); err != nil {
		return nil, errs.ErrInternal
	}
	// 创建者自动成为项目成员(否则建完项目"指派给"下拉为空)
	_ = s.repo.AddMember(&model.ProjectMember{ProjectID: p.ID, UserID: operator.UserID})
	log.Printf("用户 %s 创建项目 %s(%s) 并自动加入成员", operator.Username, p.Name, p.Key)
	log.Printf("用户 %s 创建项目: %s(%s)", operator.Username, p.Name, p.Key)
	return p, nil
}

type UpdateProjectInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

func (s *ProjectService) Update(operator *OperatorInfo, projectID int64, in UpdateProjectInput) (*model.Project, error) {
	p, err := s.repo.FindByID(projectID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
		p.Name = strings.TrimSpace(*in.Name)
	}
	if in.Description != nil {
		p.Description = strings.TrimSpace(*in.Description)
	}
	if in.Status != nil && validStatuses[*in.Status] {
		p.Status = *in.Status
	}
	if err := s.repo.Update(p); err != nil {
		return nil, errs.ErrInternal
	}
	log.Printf("用户 %s 更新项目: id=%d", operator.Username, projectID)
	return p, nil
}

// List 项目列表,普通用户只能看到自己是成员的项目
func (s *ProjectService) List(operator *OperatorInfo, includeArchived bool) ([]model.Project, error) {
	ids, err := s.repo.VisibleProjectIDs(operator.Role, operator.UserID)
	if err != nil {
		return nil, errs.ErrInternal
	}
	if ids != nil && len(ids) == 0 {
		return []model.Project{}, nil
	}
	return s.repo.List(ids, includeArchived)
}

func (s *ProjectService) Get(operator *OperatorInfo, projectID int64) (*model.Project, []model.ProjectMember, error) {
	p, err := s.repo.FindByID(projectID)
	if err != nil {
		return nil, nil, errs.ErrNotFound
	}
	if !operator.IsAdmin() {
		ok, err := s.repo.IsMember(projectID, operator.UserID)
		if err != nil {
			return nil, nil, errs.ErrInternal
		}
		if !ok {
			return nil, nil, errs.ErrForbidden
		}
	}
	members, err := s.repo.ListMembers(projectID)
	if err != nil {
		return nil, nil, errs.ErrInternal
	}
	return p, members, nil
}

// AddMember 添加成员
func (s *ProjectService) AddMember(operator *OperatorInfo, projectID, userID int64) error {
	if _, err := s.repo.FindByID(projectID); err != nil {
		return errs.ErrNotFound
	}
	// 校验用户存在且未被禁用
	u, err := s.userRepo.FindByID(userID)
	if err != nil {
		return errs.New(1204, 400, "用户不存在")
	}
	if u.Status != "active" {
		return errs.New(1205, 400, "用户已被禁用,无法添加")
	}
	ok, err := s.repo.IsMember(projectID, userID)
	if err != nil {
		return errs.ErrInternal
	}
	if ok {
		return errs.New(1203, 400, "该用户已是项目成员")
	}
	if err := s.repo.AddMember(&model.ProjectMember{ProjectID: projectID, UserID: userID}); err != nil {
		return errs.ErrInternal
	}
	log.Printf("用户 %s 将用户 %d 加入项目 %d", operator.Username, userID, projectID)
	return nil
}

// RemoveMember 移除成员
func (s *ProjectService) RemoveMember(operator *OperatorInfo, projectID, userID int64) error {
	if _, err := s.repo.FindByID(projectID); err != nil {
		return errs.ErrNotFound
	}
	if err := s.repo.RemoveMember(projectID, userID); err != nil {
		return errs.ErrInternal
	}
	log.Printf("用户 %s 将用户 %d 移出项目 %d", operator.Username, userID, projectID)
	return nil
}

func (s *ProjectService) ListMembers(operator *OperatorInfo, projectID int64) ([]model.ProjectMember, error) {
	if _, err := s.repo.FindByID(projectID); err != nil {
		return nil, errs.ErrNotFound
	}
	// 权限:仅项目成员或管理员可查看成员列表
	if !operator.IsAdmin() {
		ok, err := s.repo.IsMember(projectID, operator.UserID)
		if err != nil {
			return nil, errs.ErrInternal
		}
		if !ok {
			return nil, errs.ErrForbidden
		}
	}
	return s.repo.ListMembers(projectID)
}

// OperatorInfo 当前操作人
type OperatorInfo struct {
	UserID   int64
	Username string
	Role     string
}

func (o *OperatorInfo) IsAdmin() bool { return o.Role == "admin" }

// ensure compile
var _ = gorm.ErrRecordNotFound
