package auth

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"net/http"
	"strings"
	"tumor/config"
)

// JWT 解析中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供 Token"})
			c.Abort()
			return
		}

		// 处理 "Bearer token" 格式
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		// **检查 Redis 黑名单**
		ctx := context.Background()
		isBlacklisted, _ := config.RDB.Get(ctx, "blacklist:"+tokenString).Result()
		if isBlacklisted == "true" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token 已失效，请重新登录"})
			c.Abort()
			return
		}

		// 解析 Token 并存储到上下文中
		claims, err := ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效 Token"})
			c.Abort()
			return
		}

		c.Set("userID", claims.ID)
		c.Set("userClaims", claims)

		c.Next()
	}
}

// 解析 JWT Token
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return JwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
