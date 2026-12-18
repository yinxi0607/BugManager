package api

import (
	"bugmanager/internal/service"

	"github.com/gin-gonic/gin"
)

// ApiKeyHandler AK/SK 密钥管理(登录后自助管理自己的密钥)
type ApiKeyHandler struct {
	svc *service.ApiKeyService
}

func (h *ApiKeyHandler) List(c *gin.Context) {
	list, err := h.svc.List(operator(c).UserID)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

type createApiKeyReq struct {
	Name string `json:"name"`
}

func (h *ApiKeyHandler) Create(c *gin.Context) {
	var req createApiKeyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	k, err := h.svc.Create(*operator(c), req.Name)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, k)
}

type apiKeyStatusReq struct {
	Status string `json:"status" binding:"required"`
}

func (h *ApiKeyHandler) SetStatus(c *gin.Context) {
	var req apiKeyStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	k, err := h.svc.SetStatus(*operator(c), paramInt64(c, "id"), req.Status)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, k)
}

func (h *ApiKeyHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(*operator(c), paramInt64(c, "id")); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}
