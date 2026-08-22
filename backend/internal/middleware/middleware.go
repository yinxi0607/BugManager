package middleware

import (
	"net/http"
	"strings"

	"bugmanager/internal/auth"
	"bugmanager/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CurrentUser 保存在 context 中的当前用户
type CurrentUser struct {
	ID       int64
	Username string
	Role     string
}

const currentUserKey = "current_user"

// CORS 跨域中间件(开发环境前端 Vite 代理)
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Max-Age", "86400")
		}
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// inlineResp 中间件内直接输出统一响应(避免依赖 api 包造成循环引用)
func inlineResp(c *gin.Context, status, code int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"code": code, "message": msg, "data": nil})
}

// Auth JWT 认证中间件
// db 传入时校验用户是否被禁用(禁用后立即失效,不等 token 过期)
func Auth(jwtSecret string, dbs ...*gorm.DB) gin.HandlerFunc {
	var db *gorm.DB
	if len(dbs) > 0 {
		db = dbs[0]
	}
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			inlineResp(c, http.StatusUnauthorized, 1001, "未登录或登录已过期")
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := auth.ParseToken(jwtSecret, token)
		if err != nil {
			inlineResp(c, http.StatusUnauthorized, 1001, "未登录或登录已过期")
			return
		}
		u := &CurrentUser{
			ID:       claims.UserID,
			Username: claims.Username,
			Role:     claims.Role,
		}
		// 校验用户当前状态:被禁用/删除的账户立即失效
		if db != nil {
			var status string
			if err := db.Model(&model.User{}).Select("status").Where("id = ?", claims.UserID).Scan(&status).Error; err != nil || status != "active" {
				inlineResp(c, http.StatusUnauthorized, 1003, "账户不可用或已被禁用")
				return
			}
			// 角色以数据库为准(降权后立即生效)
			var role string
			_ = db.Model(&model.User{}).Select("role").Where("id = ?", claims.UserID).Scan(&role).Error
			if role != "" {
				u.Role = role
			}
		}
		c.Set(currentUserKey, u)
		c.Next()
	}
}

// GetUser 从 context 取当前用户
func GetUser(c *gin.Context) *CurrentUser {
	v, ok := c.Get(currentUserKey)
	if !ok {
		return nil
	}
	u, ok := v.(*CurrentUser)
	if !ok {
		return nil
	}
	return u
}

// AdminOnly 管理员权限
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := GetUser(c)
		if u == nil || u.Role != "admin" {
			inlineResp(c, http.StatusForbidden, 1002, "需要管理员权限")
			return
		}
		c.Next()
	}
}
