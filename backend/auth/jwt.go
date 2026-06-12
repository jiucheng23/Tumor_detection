package auth

import (
	"github.com/golang-jwt/jwt/v4"
	"os"
	"time"
)

// 读取环境变量中的密钥
var JwtSecret = []byte(os.Getenv("JWT_SECRET"))

// 定义 JWT 结构体，包含用户 `ID`
type Claims struct {
	ID       uint   `json:"id"`       // 用户 ID
	Username string `json:"username"` // 账号
	jwt.RegisteredClaims
}

// 生成 JWT Token（包含 `user.ID`）
func GenerateToken(id uint, account string) (string, error) {
	claims := Claims{
		ID:       id,
		Username: account,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)), // 过期时间 2 小时
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtSecret)
}
