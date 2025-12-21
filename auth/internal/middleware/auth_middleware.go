package middleware

import (
	"MyMessenger/auth/config"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(cfg.JWT_KEY), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			c.Abort()
			return
		}

		userID, ok := claims["user_id"].(float64)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
			c.Abort()
			return
		}

		c.Set("user_id", int(userID))
		c.Next()
	}
}

func GetUserID(c *gin.Context) (int, error) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		return 0, jwt.ErrSignatureInvalid
	}

	userID, ok := userIDInterface.(int)
	if !ok {
		// Try float64 (JSON number)
		if userIDFloat, ok := userIDInterface.(float64); ok {
			return int(userIDFloat), nil
		}
		return 0, jwt.ErrSignatureInvalid
	}

	return userID, nil
}

func GetUserIDFromToken(tokenString string, jwtKey string) (int, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtKey), nil
	})

	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, jwt.ErrSignatureInvalid
	}

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		// Try int
		userIDInt, ok := claims["user_id"].(int)
		if !ok {
			return 0, jwt.ErrSignatureInvalid
		}
		return userIDInt, nil
	}

	return int(userIDFloat), nil
}

func GetUserIDFromString(userIDStr string) (int, error) {
	return strconv.Atoi(userIDStr)
}

