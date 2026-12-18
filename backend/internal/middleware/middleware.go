package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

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
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Access-Key, X-Timestamp, X-Sign")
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

// Auth 统一认证中间件,支持两种方式:
//  1. JWT Bearer Token(网页端)
//  2. AK/SK 签名(开放 API):请求头 X-Access-Key / X-Timestamp / X-Sign
//     密钥调用以其属主用户身份执行,权限与网页登录完全一致
//
// db 传入时校验用户/密钥是否被禁用(禁用后立即失效,不等 token 过期)
func Auth(jwtSecret string, dbs ...*gorm.DB) gin.HandlerFunc {
	var db *gorm.DB
	if len(dbs) > 0 {
		db = dbs[0]
	}
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		// 无 Bearer Token 且携带 AK 时走签名认证
		if (header == "" || !strings.HasPrefix(header, "Bearer ")) && c.GetHeader(auth.HeaderAccessKey) != "" {
			if db == nil || !authByApiKey(c, db) {
				return // authByApiKey 内部已输出响应
			}
			c.Next()
			return
		}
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

// authByApiKey AK/SK 签名校验,失败时直接输出 401/403 响应并返回 false
func authByApiKey(c *gin.Context, db *gorm.DB) bool {
	ak := c.GetHeader(auth.HeaderAccessKey)
	ts := c.GetHeader(auth.HeaderTimestamp)
	sign := c.GetHeader(auth.HeaderSign)
	if ak == "" || ts == "" || sign == "" {
		inlineResp(c, http.StatusUnauthorized, 1001, "AK/SK 认证缺少必要请求头")
		return false
	}
	if err := auth.CheckTimestamp(ts); err != nil {
		inlineResp(c, http.StatusUnauthorized, 1001, "请求时间戳无效或已过期")
		return false
	}
	var key model.ApiKey
	if err := db.Where("access_key = ?", ak).First(&key).Error; err != nil {
		inlineResp(c, http.StatusUnauthorized, 1001, "无效的 Access Key")
		return false
	}
	if key.Status != "active" {
		inlineResp(c, http.StatusUnauthorized, 1003, "API 密钥已被禁用")
		return false
	}
	// 读取原始 body 用于签名,再放回供后续 handler 正常解析
	var body []byte
	if c.Request.Body != nil {
		b, err := io.ReadAll(c.Request.Body)
		if err != nil {
			inlineResp(c, http.StatusBadRequest, 1005, "请求体读取失败")
			return false
		}
		body = b
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
	}
	canonical := auth.CanonicalString(ak, ts, c.Request.Method, c.Request.URL.RequestURI(), body)
	if !auth.VerifySign(key.SecretKey, canonical, sign) {
		inlineResp(c, http.StatusUnauthorized, 1001, "签名校验失败")
		return false
	}
	// 密钥属主作为当前用户,状态以数据库为准(禁用立即失效)
	var u model.User
	if err := db.First(&u, key.UserID).Error; err != nil || u.Status != "active" {
		inlineResp(c, http.StatusUnauthorized, 1003, "账户不可用或已被禁用")
		return false
	}
	c.Set(currentUserKey, &CurrentUser{ID: u.ID, Username: u.Username, Role: u.Role})
	c.Set(authMethodKey, authMethodAKSK)
	// 节流记录最后使用时间:每分钟最多写一次
	if key.LastUsedAt == nil || time.Since(*key.LastUsedAt) >= time.Minute {
		_ = db.Model(&model.ApiKey{}).Where("id = ?", key.ID).Update("last_used_at", time.Now()).Error
	}
	return true
}

// 认证方式标记:用于限制 AK/SK 调用敏感接口
const (
	authMethodKey  = "auth_method"
	authMethodJWT  = "jwt"
	authMethodAKSK = "aksk"
)

// JWTOnly 仅允许网页登录(JWT)访问,AK/SK 签名调用被拒绝
// 用于密钥管理接口:防止泄露的密钥再创建新密钥维持访问
func JWTOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(authMethodKey) == authMethodAKSK {
			inlineResp(c, http.StatusForbidden, 1002, "API 密钥不能管理密钥,请登录网页后操作")
			return
		}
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
