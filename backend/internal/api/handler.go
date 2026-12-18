package api

import (
	"strconv"

	"bugmanager/internal/middleware"
	"bugmanager/internal/service"

	"github.com/gin-gonic/gin"
)

// Handler 汇总所有 handler
type Handler struct {
	User    *UserHandler
	Project *ProjectHandler
	Bug     *BugHandler
	Collab  *CollabHandler
	ApiKey  *ApiKeyHandler
}

func NewHandler(
	userSvc *service.UserService,
	projectSvc *service.ProjectService,
	bugSvc *service.BugService,
	collabSvc *service.CollabService,
	apiKeySvc *service.ApiKeyService,
) *Handler {
	return &Handler{
		User:    &UserHandler{svc: userSvc},
		Project: &ProjectHandler{svc: projectSvc},
		Bug:     &BugHandler{svc: bugSvc},
		Collab:  &CollabHandler{svc: collabSvc},
		ApiKey:  &ApiKeyHandler{svc: apiKeySvc},
	}
}

// operator 从请求上下文取当前操作人
func operator(c *gin.Context) *service.OperatorInfo {
	u := middleware.GetUser(c)
	if u == nil {
		return &service.OperatorInfo{}
	}
	return &service.OperatorInfo{UserID: u.ID, Username: u.Username, Role: u.Role}
}

func paramInt64(c *gin.Context, name string) int64 {
	v, _ := strconv.ParseInt(c.Param(name), 10, 64)
	return v
}

func queryInt64(c *gin.Context, name string) int64 {
	v, _ := strconv.ParseInt(c.Query(name), 10, 64)
	return v
}

func queryInt(c *gin.Context, name string, def int) int {
	v, err := strconv.Atoi(c.Query(name))
	if err != nil || v < 1 {
		return def
	}
	return v
}
