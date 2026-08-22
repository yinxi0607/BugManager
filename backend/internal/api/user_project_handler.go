package api

import (
	"bugmanager/internal/service"

	"github.com/gin-gonic/gin"
)

// ---------- 认证 / 用户 ----------

type UserHandler struct {
	svc *service.UserService
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	result, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, result)
}

func (h *UserHandler) GetMe(c *gin.Context) {
	u := operator(c)
	me, err := h.svc.GetMe(u.UserID)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, me)
}

type changePwdReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req changePwdReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	u := operator(c)
	if err := h.svc.ChangePassword(u.UserID, req.OldPassword, req.NewPassword); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}

// ListUserOptions 用户下拉选项(登录即可)
func (h *UserHandler) ListUserOptions(c *gin.Context) {
	opts, err := h.svc.ListOptions()
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, opts)
}

// ---------- 管理员:用户管理 ----------

func (h *UserHandler) AdminListUsers(c *gin.Context) {
	page := queryInt(c, "page", 1)
	pageSize := queryInt(c, "page_size", 20)
	users, total, err := h.svc.AdminListUsers(page, pageSize, c.Query("keyword"))
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, users, total, page, pageSize)
}

func (h *UserHandler) AdminCreateUser(c *gin.Context) {
	var req service.CreateUserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	u, err := h.svc.AdminCreateUser(req)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, u)
}

type adminUpdateUserReq struct {
	Nickname    *string `json:"nickname"`
	Email       *string `json:"email"`
	Role        *string `json:"role"`
	Status      *string `json:"status"`
	NewPassword *string `json:"new_password"`
}

func (h *UserHandler) AdminUpdateUser(c *gin.Context) {
	var req adminUpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	op := operator(c)
	u, err := h.svc.AdminUpdateUser(op.UserID, paramInt64(c, "id"), req.Nickname, req.Email, req.Role, req.Status, req.NewPassword)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, u)
}

// ---------- 项目 ----------

type ProjectHandler struct {
	svc *service.ProjectService
}

func (h *ProjectHandler) List(c *gin.Context) {
	includeArchived := c.Query("include_archived") == "true"
	projects, err := h.svc.List(operator(c), includeArchived)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, projects)
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req service.CreateProjectInput
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	p, err := h.svc.Create(operator(c), req)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, p)
}

func (h *ProjectHandler) Get(c *gin.Context) {
	p, members, err := h.svc.Get(operator(c), paramInt64(c, "id"))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"project": p, "members": members})
}

func (h *ProjectHandler) Update(c *gin.Context) {
	var req service.UpdateProjectInput
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	p, err := h.svc.Update(operator(c), paramInt64(c, "id"), req)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, p)
}

func (h *ProjectHandler) ListMembers(c *gin.Context) {
	members, err := h.svc.ListMembers(operator(c), paramInt64(c, "id"))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, members)
}

type memberReq struct {
	UserID int64 `json:"user_id" binding:"required"`
}

func (h *ProjectHandler) AddMember(c *gin.Context) {
	var req memberReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	if err := h.svc.AddMember(operator(c), paramInt64(c, "id"), req.UserID); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}

func (h *ProjectHandler) RemoveMember(c *gin.Context) {
	userID := queryInt64(c, "user_id")
	if userID <= 0 {
		Fail(c, ErrBadRequest)
		return
	}
	if err := h.svc.RemoveMember(operator(c), paramInt64(c, "id"), userID); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}
