package repository

import (
	"bugmanager/internal/model"

	"gorm.io/gorm"
)

type ProjectRepo struct{ DB *gorm.DB }

func (r *ProjectRepo) FindByID(id int64) (*model.Project, error) {
	var p model.Project
	if err := r.DB.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepo) FindByKey(key string) (*model.Project, error) {
	var p model.Project
	if err := r.DB.Where("key = ?", key).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepo) KeyExists(key string, excludeID int64) (bool, error) {
	var n int64
	q := r.DB.Model(&model.Project{}).Where("key = ?", key)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	err := q.Count(&n).Error
	return n > 0, err
}

func (r *ProjectRepo) List(visibleProjectIDs []int64, includeArchived bool) ([]model.Project, error) {
	var projects []model.Project
	q := r.DB.Model(&model.Project{})
	if !includeArchived {
		q = q.Where("status = ?", "active")
	}
	if visibleProjectIDs != nil {
		q = q.Where("id IN ?", visibleProjectIDs)
	}
	err := q.Order("id ASC").Find(&projects).Error
	return projects, err
}

func (r *ProjectRepo) Create(p *model.Project) error {
	return r.DB.Create(p).Error
}

func (r *ProjectRepo) Update(p *model.Project) error {
	return r.DB.Save(p).Error
}

// ---------- 成员 ----------

func (r *ProjectRepo) AddMember(m *model.ProjectMember) error {
	return r.DB.Create(m).Error
}

func (r *ProjectRepo) RemoveMember(projectID, userID int64) error {
	return r.DB.Where("project_id = ? AND user_id = ?", projectID, userID).Delete(&model.ProjectMember{}).Error
}

func (r *ProjectRepo) ListMembers(projectID int64) ([]model.ProjectMember, error) {
	var members []model.ProjectMember
	err := r.DB.Preload("User").Where("project_id = ?", projectID).Order("id ASC").Find(&members).Error
	return members, err
}

func (r *ProjectRepo) IsMember(projectID, userID int64) (bool, error) {
	var n int64
	err := r.DB.Model(&model.ProjectMember{}).Where("project_id = ? AND user_id = ?", projectID, userID).Count(&n).Error
	return n > 0, err
}

// VisibleProjectIDs 返回普通用户可见的项目 ID,管理员返回 nil 表示全部可见
func (r *ProjectRepo) VisibleProjectIDs(userRole string, userID int64) ([]int64, error) {
	if userRole == "admin" {
		return nil, nil
	}
	var ids []int64
	err := r.DB.Model(&model.ProjectMember{}).Where("user_id = ?", userID).Pluck("project_id", &ids).Error
	return ids, err
}
