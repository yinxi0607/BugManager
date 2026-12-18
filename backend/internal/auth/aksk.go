package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

// AK/SK 签名认证:客户端每次请求携带三个请求头
//
//	X-Access-Key: AK
//	X-Timestamp:  Unix 秒级时间戳(与服务端偏差不超过 5 分钟)
//	X-Sign:       签名(HMAC-SHA256 的小写十六进制)
//
// 签名算法:
//
//	canonical = AK + "\n" + timestamp + "\n" + METHOD(大写) + "\n" + 请求URI(含查询串) + "\n" + sha256hex(原始请求体)
//	X-Sign    = hex(HMAC-SHA256(SK, canonical))
//
// GET/DELETE 等无 body 请求,对空字符串取 sha256,即 e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855

// 请求头名称
const (
	HeaderAccessKey = "X-Access-Key"
	HeaderTimestamp = "X-Timestamp"
	HeaderSign      = "X-Sign"
)

// SignSkew 允许的请求时间偏差,防止重放
const SignSkew = 5 * time.Minute

// GenerateAccessKey 生成 Access Key,形如 AK + 16 位随机 hex
func GenerateAccessKey() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "AK" + hex.EncodeToString(b), nil
}

// GenerateSecretKey 生成 Secret Key,48 位随机 hex(192 bit)
func GenerateSecretKey() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CanonicalString 构造待签名字符串,客户端必须与服务端保持一致
func CanonicalString(ak, timestamp, method, uri string, body []byte) string {
	bodyHash := sha256.Sum256(body)
	return fmt.Sprintf("%s\n%s\n%s\n%s\n%s", ak, timestamp, method, uri, hex.EncodeToString(bodyHash[:]))
}

// Sign 使用 SK 计算签名
func Sign(secret, canonical string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifySign 校验签名(恒定时间比较,兼容大小写)
func VerifySign(secret, canonical, got string) bool {
	expected := Sign(secret, canonical)
	return hmac.Equal([]byte(expected), []byte(toLowerHex(got)))
}

// CheckTimestamp 校验时间戳格式与偏差
func CheckTimestamp(ts string) error {
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || sec <= 0 {
		return fmt.Errorf("时间戳格式错误")
	}
	delta := time.Since(time.Unix(sec, 0))
	if delta > SignSkew || delta < -SignSkew {
		return fmt.Errorf("请求时间戳超出允许偏差")
	}
	return nil
}

func toLowerHex(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'F' {
			b[i] = c + 32
		}
	}
	return string(b)
}
