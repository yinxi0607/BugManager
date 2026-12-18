package repository

import (
	"time"

	"bugmanager/internal/model"

	"gorm.io/gorm"
)

// ApiKeyRepo AK/SK 密钥数据访问
type ApiKeyRepo struct{ DB *gorm.DB }

func (r *ApiKeyRepo) FindByAccessKey(ak string) (*model.ApiKey, error) {
	var k model.ApiKey
	if err := r.DB.Where("access_key = ?", ak).First(&k).Error; err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *ApiKeyRepo) FindByID(id int64) (*model.ApiKey, error) {
	var k model.ApiKey
	if err := r.DB.First(&k, id).Error; err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *ApiKeyRepo) ListByUserID(userID int64) ([]model.ApiKey, error) {
	var list []model.ApiKey
	err := r.DB.Where("user_id = ?", userID).Order("id DESC").Find(&list).Error
	return list, err
}

func (r *ApiKeyRepo) CountByUserID(userID int64) (int64, error) {
	var n int64
	err := r.DB.Model(&model.ApiKey{}).Where("user_id = ?", userID).Count(&n).Error
	return n, err
}

func (r *ApiKeyRepo) Create(k *model.ApiKey) error {
	return r.DB.Create(k).Error
}

func (r *ApiKeyRepo) Update(k *model.ApiKey) error {
	return r.DB.Save(k).Error
}

func (r *ApiKeyRepo) Delete(k *model.ApiKey) error {
	return r.DB.Delete(k).Error
}

// Touch 更新最后使用时间(节流由调用方控制)
func (r *ApiKeyRepo) Touch(id int64, t time.Time) error {
	return r.DB.Model(&model.ApiKey{}).Where("id = ?", id).Update("last_used_at", t).Error
}
