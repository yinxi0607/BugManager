package service

import (
	"errors"
	"log"
	"regexp"
	"strings"

	"bugmanager/internal/auth"
	"bugmanager/internal/config"
	"bugmanager/internal/errs"
	"bugmanager/internal/model"
	"bugmanager/internal/repository"

	"gorm.io/gorm"
)

type UserService struct {
	cfg  *config.Config
	repo *repository.UserRepo
}

func NewUserService(cfg *config.Config, repo *repository.UserRepo) *UserService {
	return &UserService{cfg: cfg, repo: repo}
}

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_\-\.]{2,64}$`)

// InitAdmin 首次启动时若没有管理员则创建
func (s *UserService) InitAdmin() {
	n, err := s.repo.CountAdmins()
	if err != nil {
		log.Printf("检查管理员失败: %v", err)
		return
	}
	if n > 0 {
		return
	}
	hash, err := auth.HashPassword(s.cfg.AdminPassword)
	if err != nil {
		log.Printf("初始化管理员密码加密失败: %v", err)
		return
	}
	admin := &model.User{
		Username: s.cfg.AdminUsername,
		Password: hash,
		Nickname: "管理员",
		Role:     "admin",
		Status:   "active",
	}
	if err := s.repo.Create(admin); err != nil {
		log.Printf("创建管理员失败: %v", err)
		return
	}
	log.Printf("已初始化管理员账户: %s", s.cfg.AdminUsername)
}

type LoginResult struct {
	Token string      `json:"token"`
	User  *model.User `json:"user"`
}

func (s *UserService) Login(username, password string) (*LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, errs.ErrBadRequest
	}
	u, err := s.repo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.New(1103, 401, "用户名或密码错误")
		}
		return nil, errs.ErrInternal
	}
	if u.Status != "active" {
		return nil, errs.New(1104, 403, "账户已被禁用,请联系管理员")
	}
	if !auth.CheckPassword(u.Password, password) {
		return nil, errs.New(1103, 401, "用户名或密码错误")
	}
	token, err := auth.GenerateToken(s.cfg.JWTSecret, u.ID, u.Username, u.Role, s.cfg.TokenExpiryHrs)
	if err != nil {
		log.Printf("签发 token 失败: %v", err)
		return nil, errs.ErrInternal
	}
	log.Printf("用户登录: %s (id=%d)", u.Username, u.ID)
	return &LoginResult{Token: token, User: u}, nil
}

func (s *UserService) GetMe(userID int64) (*model.User, error) {
	u, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return u, nil
}

// ChangePassword 修改自己的密码
func (s *UserService) ChangePassword(userID int64, oldPwd, newPwd string) error {
	if len(newPwd) < 6 {
		return errs.New(1105, 400, "新密码长度至少 6 位")
	}
	u, err := s.repo.FindByID(userID)
	if err != nil {
		return errs.ErrNotFound
	}
	if !auth.CheckPassword(u.Password, oldPwd) {
		return errs.New(1106, 400, "原密码错误")
	}
	hash, err := auth.HashPassword(newPwd)
	if err != nil {
		return errs.ErrInternal
	}
	u.Password = hash
	if err := s.repo.Update(u); err != nil {
		return errs.ErrInternal
	}
	return nil
}

// ---------- 管理员操作 ----------

type CreateUserInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func (s *UserService) AdminCreateUser(in CreateUserInput) (*model.User, error) {
	in.Username = strings.TrimSpace(in.Username)
	if !usernamePattern.MatchString(in.Username) {
		return nil, errs.New(1107, 400, "用户名只能包含字母、数字、下划线、点、横线,长度 2-64")
	}
	if len(in.Password) < 6 {
		return nil, errs.New(1105, 400, "密码长度至少 6 位")
	}
	if in.Role != "admin" && in.Role != "user" {
		in.Role = "user"
	}
	if _, err := s.repo.FindByUsername(in.Username); err == nil {
		return nil, errs.ErrUsernameExists
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, errs.ErrInternal
	}
	u := &model.User{
		Username: in.Username,
		Password: hash,
		Nickname: strings.TrimSpace(in.Nickname),
		Email:    strings.TrimSpace(in.Email),
		Role:     in.Role,
		Status:   "active",
	}
	if err := s.repo.Create(u); err != nil {
		return nil, errs.ErrInternal
	}
	log.Printf("管理员创建用户: %s", u.Username)
	return u, nil
}

func (s *UserService) AdminListUsers(page, pageSize int, keyword string) ([]model.User, int64, error) {
	return s.repo.List(page, pageSize, keyword)
}

// UserOption 用户下拉选项(id/用户名/昵称),供筛选器使用,不暴露敏感信息
type UserOption struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

// ListOptions 所有登录用户可获取的用户选项(仅启用用户,禁用用户不再出现在指派下拉)
func (s *UserService) ListOptions() ([]UserOption, error) {
	users, err := s.repo.ListActive()
	if err != nil {
		return nil, errs.ErrInternal
	}
	opts := make([]UserOption, 0, len(users))
	for _, u := range users {
		opts = append(opts, UserOption{ID: u.ID, Username: u.Username, Nickname: u.Nickname})
	}
	return opts, nil
}

// AdminUpdateUser 管理员编辑用户(昵称/邮箱/角色/状态/重置密码)
func (s *UserService) AdminUpdateUser(operatorID, targetID int64, nickname, email, role, status *string, newPassword *string) (*model.User, error) {
	u, err := s.repo.FindByID(targetID)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	if nickname != nil {
		u.Nickname = strings.TrimSpace(*nickname)
	}
	if email != nil {
		u.Email = strings.TrimSpace(*email)
	}
	if role != nil && (*role == "admin" || *role == "user") {
		u.Role = *role
	}
	if status != nil && (*status == "active" || *status == "disabled") {
		// 防止禁用自己
		if targetID == operatorID && *status == "disabled" {
			return nil, errs.New(1108, 400, "不能禁用自己的账户")
		}
		u.Status = *status
	}
	if newPassword != nil && *newPassword != "" {
		if len(*newPassword) < 6 {
			return nil, errs.New(1105, 400, "密码长度至少 6 位")
		}
		hash, err := auth.HashPassword(*newPassword)
		if err != nil {
			return nil, errs.ErrInternal
		}
		u.Password = hash
	}
	if err := s.repo.Update(u); err != nil {
		return nil, errs.ErrInternal
	}
	log.Printf("管理员更新用户: id=%d", targetID)
	return u, nil
}

// AdminResetPassword 管理员重置密码
func (s *UserService) AdminResetPassword(targetID int64, newPassword string) error {
	if len(newPassword) < 6 {
		return errs.New(1105, 400, "密码长度至少 6 位")
	}
	u, err := s.repo.FindByID(targetID)
	if err != nil {
		return errs.ErrNotFound
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return errs.ErrInternal
	}
	u.Password = hash
	if err := s.repo.Update(u); err != nil {
		return errs.ErrInternal
	}
	log.Printf("管理员重置用户密码: id=%d", targetID)
	return nil
}
