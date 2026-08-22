package repository

import (
	"bugmanager/internal/model"

	"gorm.io/gorm"
)

type UserRepo struct{ DB *gorm.DB }

func (r *UserRepo) FindByUsername(username string) (*model.User, error) {
	var u model.User
	if err := r.DB.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByID(id int64) (*model.User, error) {
	var u model.User
	if err := r.DB.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByIDs(ids []int64) ([]model.User, error) {
	var users []model.User
	if len(ids) == 0 {
		return users, nil
	}
	err := r.DB.Where("id IN ?", ids).Find(&users).Error
	return users, err
}

// ListActive 全部启用用户(下拉选项用,无分页)
func (r *UserRepo) ListActive() ([]model.User, error) {
	var users []model.User
	err := r.DB.Where("status = ?", "active").Order("id ASC").Find(&users).Error
	return users, err
}

func (r *UserRepo) List(page, pageSize int, keyword string) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	q := r.DB.Model(&model.User{})
	if keyword != "" {
		q = q.Where("username LIKE ? OR nickname LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *UserRepo) CountAdmins() (int64, error) {
	var n int64
	err := r.DB.Model(&model.User{}).Where("role = ? AND status = ?", "admin", "active").Count(&n).Error
	return n, err
}

func (r *UserRepo) ActiveCount() (int64, error) {
	var n int64
	err := r.DB.Model(&model.User{}).Where("status = ?", "active").Count(&n).Error
	return n, err
}

func (r *UserRepo) Create(u *model.User) error {
	return r.DB.Create(u).Error
}

func (r *UserRepo) Update(u *model.User) error {
	return r.DB.Save(u).Error
}
