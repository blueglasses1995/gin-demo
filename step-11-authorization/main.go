package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ロールベースアクセス制御ミドルウェア
func requireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.GetString("user_role")

		for _, role := range allowedRoles {
			if userRole == role {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		c.Abort()
	}
}

func main() {
	r := gin.Default()

	// 模擬認証ミドルウェア
	r.Use(func(c *gin.Context) {
		// 実際にはJWTトークンから取得
		c.Set("user_role", "admin") // user, admin, superadmin
		c.Next()
	})

	// 全ユーザーアクセス可能
	r.GET("/public", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Public endpoint"})
	})

	// ユーザーのみ
	r.GET("/user", requireRole("user", "admin", "superadmin"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "User endpoint"})
	})

	// 管理者のみ
	r.GET("/admin", requireRole("admin", "superadmin"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Admin endpoint"})
	})

	// スーパー管理者のみ
	r.GET("/superadmin", requireRole("superadmin"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Superadmin endpoint"})
	})

	r.Run(":8080")
}
