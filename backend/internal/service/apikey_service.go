package service

import (
	"log"

	"bugmanager/internal/auth"
	"bugmanager/internal/errs"
	"bugmanager/internal/model"
	"bugmanager/internal/repository"
)

// MaxApiKeysPerUser 每个用户最多持有的密钥数
const MaxApiKeysPerUser = 10

type ApiKeyService struct {
	repo *repository.ApiKeyRepo
}

func NewApiKeyService(repo *repository.ApiKeyRepo) *ApiKeyService {
	return &ApiKeyService{repo: repo}
}

// ApiKeySecret 创建成功后的一次性完整密钥(SK 不再展示第二次)
type ApiKeySecret struct {
	ID        int64  `json:"id"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Name      string `json:"name"`
	Status    string `json:"status"`
}

// Create 创建 AK/SK,归属当前登录用户
func (s *ApiKeyService) Create(op OperatorInfo, name string) (*ApiKeySecret, error) {
	if op.UserID == 0 {
		return nil, errs.ErrUnauthorized
	}
	n, err := s.repo.CountByUserID(op.UserID)
	if err != nil {
		return nil, errs.ErrInternal
	}
	if n >= MaxApiKeysPerUser {
		return nil, errs.New(1601, 400, "最多创建 10 个 API 密钥,请先删除不再使用的密钥")
	}
	ak, err := auth.GenerateAccessKey()
	if err != nil {
		return nil, errs.ErrInternal
	}
	sk, err := auth.GenerateSecretKey()
	if err != nil {
		return nil, errs.ErrInternal
	}
	// AK 冲突概率极低,重试一次
	if _, err := s.repo.FindByAccessKey(ak); err == nil {
		if ak, err = auth.GenerateAccessKey(); err != nil {
			return nil, errs.ErrInternal
		}
	}
	k := &model.ApiKey{
		UserID:    op.UserID,
		AccessKey: ak,
		SecretKey: sk,
		Name:      name,
		Status:    "active",
	}
	if err := s.repo.Create(k); err != nil {
		return nil, errs.ErrInternal
	}
	log.Printf("创建 API 密钥: user=%s ak=%s", op.Username, ak)
	return &ApiKeySecret{
		ID:        k.ID,
		AccessKey: k.AccessKey,
		SecretKey: sk,
		Name:      k.Name,
		Status:    k.Status,
	}, nil
}

// List 当前用户的密钥列表(不含 SK)
func (s *ApiKeyService) List(userID int64) ([]model.ApiKey, error) {
	if userID == 0 {
		return nil, errs.ErrUnauthorized
	}
	list, err := s.repo.ListByUserID(userID)
	if err != nil {
		return nil, errs.ErrInternal
	}
	return list, nil
}

// findOwned 校验密钥归属
func (s *ApiKeyService) findOwned(op OperatorInfo, id int64) (*model.ApiKey, error) {
	k, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	// 仅属主可管理自己的密钥
	if k.UserID != op.UserID {
		return nil, errs.ErrForbidden
	}
	return k, nil
}

// SetStatus 启用/禁用密钥
func (s *ApiKeyService) SetStatus(op OperatorInfo, id int64, status string) (*model.ApiKey, error) {
	if status != "active" && status != "disabled" {
		return nil, errs.ErrBadRequest
	}
	k, err := s.findOwned(op, id)
	if err != nil {
		return nil, err
	}
	k.Status = status
	if err := s.repo.Update(k); err != nil {
		return nil, errs.ErrInternal
	}
	log.Printf("更新 API 密钥状态: user=%s ak=%s status=%s", op.Username, k.AccessKey, status)
	return k, nil
}

// Delete 删除密钥
func (s *ApiKeyService) Delete(op OperatorInfo, id int64) error {
	k, err := s.findOwned(op, id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(k); err != nil {
		return errs.ErrInternal
	}
	log.Printf("删除 API 密钥: user=%s ak=%s", op.Username, k.AccessKey)
	return nil
}
