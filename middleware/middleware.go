package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Logger middleware
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		fmt.Printf("→ %s %s\n", c.Request.Method, c.Request.URL.Path)
		c.Next()
		fmt.Printf("✓ %s %s %d completed in %v\n",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			time.Since(start),
		)
	}
}

// JWT Auth middleware
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// step 1 — get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "No token provided",
			})
			c.Abort()
			return
		}

		// step 2 — check format "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token format",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// step 3 — validate token
		secret := os.Getenv("JWT_SECRET")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(secret), nil
		})

		// step 4 — check if valid
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// step 5 — extract claims from token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token claims",
			})
			c.Abort()
			return
		}

		// step 6 — put user_id and role in context bag
		c.Set("user_id", claims["user_id"])
		c.Set("role",    claims["role"])

		// step 7 — continue to handler
		c.Next()
	}
}

// Role check middleware
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// get role from context bag
		role := c.GetString("role")

		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Admin access required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}



// Request
//    │
//    ▼
// JWTAuth()
//    ├── no token      → 401 Unauthorized
//    ├── invalid token → 401 Unauthorized
//    └── valid token
//          │
//          ├── extract user_id and role
//          ├── c.Set("user_id", ...)  ← put in bag
//          ├── c.Set("role", ...)     ← put in bag
//          └── c.Next()               → continue
//                │
//                ▼
//          RequireAdmin()  ← only for admin routes
//                ├── role != admin → 403 Forbidden
//                └── role == admin → c.Next()
//                          │
//                          ▼
//                      Handler
//                          ├── c.GetString("user_id")  ← take from bag
//                          └── c.GetString("role")      ← take from bag