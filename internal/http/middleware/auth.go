package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware validates JWT tokens and injects user claims.
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "token is missing",
			})
			return
		}

		claims, err := validateToken(token, jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "invalid or expired token",
			})
			return
		}

		// Inject common claims into the context for handlers to consume.
		if sub, ok := claims["sub"].(string); ok {
			c.Set("userId", sub)
		}
		if accountType, ok := claims["accountType"].(string); ok {
			c.Set("accountType", accountType)
		}

		c.Next()
	}
}

// validateToken parses and validates a JWT token using the provided secret.
// It expects an HMAC-signed token (e.g. HS256) and enforces expiry.
func validateToken(tokenString, secret string) (jwt.MapClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		jwt.MapClaims{},
		func(t *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithLeeway(1*time.Minute),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("token is not valid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("unexpected claims type")
	}

	return claims, nil
}

func extractToken(c *gin.Context) string {
	if token := c.PostForm("token"); token != "" {
		return token
	}
	if token := c.Query("token"); token != "" {
		return token
	}
	if cookie, err := c.Cookie("token"); err == nil {
		return cookie
	}

	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	const bearerPrefix = "bearer "
	if strings.HasPrefix(strings.ToLower(authHeader), bearerPrefix) {
		// slice from original header to preserve token as-is
		return strings.TrimSpace(authHeader[len(bearerPrefix):])
	}

	return ""
}
