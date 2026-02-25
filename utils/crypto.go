package utils

import (
	"crypto/md5"
	"fmt"
	"math/rand"
	"time"
)

// 生成MD5哈希
func MD5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return fmt.Sprintf("%x", hash)
}

// 生成订单号
func GenerateOrderNo() string {
	now := time.Now()
	rand.Seed(now.UnixNano())
	randomNum := rand.Intn(10000)
	return fmt.Sprintf("ORD%d%04d", now.Unix(), randomNum)
}

// 生成JWT token (简化版本)
// 在简化版本中，直接返回用户ID的字符串形式
func GenerateToken(userID uint) string {
	return fmt.Sprintf("%d", userID)
}

// 验证密码
func CheckPassword(password, hashedPassword string) bool {
	return MD5Hash(password) == hashedPassword
}

// 加密密码
func HashPassword(password string) string {
	return MD5Hash(password)
}
