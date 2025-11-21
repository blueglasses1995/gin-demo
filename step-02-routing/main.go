package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// ============================================
	// 1. パスパラメータの基本
	// ============================================

	// 単一のパスパラメータ
	r.GET("/user/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{
			"id":          id,
			"name":        "User " + id,
			"profile_url": "/user/" + id + "/profile",
		})
	})

	// 複数のパスパラメータ
	r.GET("/user/:id/post/:postId", func(c *gin.Context) {
		userId := c.Param("id")
		postId := c.Param("postId")
		c.JSON(http.StatusOK, gin.H{
			"user_id": userId,
			"post_id": postId,
			"title":   "Post " + postId + " by User " + userId,
		})
	})

	// ============================================
	// 2. クエリパラメータ
	// ============================================

	// クエリパラメータの取得
	// 例: /search?q=golang&page=2
	r.GET("/search", func(c *gin.Context) {
		query := c.Query("q")                      // 基本的な取得
		page := c.DefaultQuery("page", "1")        // デフォルト値付き
		limit := c.DefaultQuery("limit", "10")     // デフォルト値付き

		c.JSON(http.StatusOK, gin.H{
			"query":   query,
			"page":    page,
			"limit":   limit,
			"results": "Search results for: " + query,
		})
	})

	// クエリパラメータの存在チェック
	r.GET("/filter", func(c *gin.Context) {
		name, exists := c.GetQuery("name")
		if !exists {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "name parameter is required",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"name":   name,
			"filter": "applied",
		})
	})

	// ============================================
	// 3. HTTPメソッドの使い分け
	// ============================================

	// GET: リソースの取得（冪等・安全）
	r.GET("/posts", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "GET: Retrieve all posts",
			"posts": []gin.H{
				{"id": 1, "title": "First Post"},
				{"id": 2, "title": "Second Post"},
			},
		})
	})

	// POST: 新しいリソースの作成（非冪等）
	r.POST("/posts", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{
			"message": "POST: Create a new post",
			"id":      123,
			"status":  "created",
		})
	})

	// PUT: リソースの完全更新（冪等）
	r.PUT("/posts/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{
			"message": "PUT: Update entire post",
			"id":      id,
			"status":  "updated",
		})
	})

	// PATCH: リソースの部分更新（非冪等）
	r.PATCH("/posts/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{
			"message": "PATCH: Partially update post",
			"id":      id,
			"status":  "patched",
		})
	})

	// DELETE: リソースの削除（冪等）
	r.DELETE("/posts/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{
			"message": "DELETE: Remove post",
			"id":      id,
			"status":  "deleted",
		})
	})

	// ============================================
	// 4. ルートグループ - APIバージョニング
	// ============================================

	// API v1
	v1 := r.Group("/api/v1")
	{
		// ユーザーエンドポイント
		users := v1.Group("/users")
		{
			users.GET("", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"version": "v1",
					"data": []gin.H{
						{"id": 1, "name": "Alice", "email": "alice@example.com"},
						{"id": 2, "name": "Bob", "email": "bob@example.com"},
					},
					"total": 2,
				})
			})

			users.GET("/:id", func(c *gin.Context) {
				id := c.Param("id")
				c.JSON(http.StatusOK, gin.H{
					"version": "v1",
					"id":      id,
					"name":    "User " + id,
					"email":   "user" + id + "@example.com",
				})
			})

			users.POST("", func(c *gin.Context) {
				c.JSON(http.StatusCreated, gin.H{
					"version": "v1",
					"message": "User created",
					"id":      100,
				})
			})

			users.PUT("/:id", func(c *gin.Context) {
				id := c.Param("id")
				c.JSON(http.StatusOK, gin.H{
					"version": "v1",
					"message": "User updated",
					"id":      id,
				})
			})

			users.DELETE("/:id", func(c *gin.Context) {
				id := c.Param("id")
				c.JSON(http.StatusOK, gin.H{
					"version": "v1",
					"message": "User deleted",
					"id":      id,
				})
			})
		}

		// 投稿エンドポイント
		posts := v1.Group("/posts")
		{
			posts.GET("", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"version": "v1",
					"posts": []gin.H{
						{"id": 1, "title": "Hello Gin"},
						{"id": 2, "title": "Routing Guide"},
					},
				})
			})

			posts.GET("/:id", func(c *gin.Context) {
				id := c.Param("id")
				c.JSON(http.StatusOK, gin.H{
					"version": "v1",
					"id":      id,
					"title":   "Post " + id,
					"content": "Content of post " + id,
				})
			})
		}
	}

	// API v2 (異なる実装)
	v2 := r.Group("/api/v2")
	{
		v2.GET("/users", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"version": "v2",
				"message": "V2 API with enhanced features",
				"data": []gin.H{
					{
						"id":       1,
						"name":     "Alice",
						"email":    "alice@example.com",
						"role":     "admin",
						"verified": true,
					},
				},
			})
		})
	}

	// ============================================
	// 5. 管理画面ルートグループ
	// ============================================

	admin := r.Group("/admin")
	{
		admin.GET("/dashboard", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"page":    "dashboard",
				"stats": gin.H{
					"users":     1234,
					"posts":     5678,
					"comments":  9012,
				},
			})
		})

		admin.GET("/users", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"page": "user_management",
				"users": []gin.H{
					{"id": 1, "name": "Alice", "status": "active"},
					{"id": 2, "name": "Bob", "status": "inactive"},
				},
			})
		})

		admin.GET("/settings", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"page": "settings",
				"config": gin.H{
					"site_name":     "My App",
					"maintenance":   false,
					"signup_enabled": true,
				},
			})
		})
	}

	// ============================================
	// 6. ワイルドカード
	// ============================================

	// ワイルドカードで残りのパス全体をキャプチャ
	r.GET("/files/*filepath", func(c *gin.Context) {
		filepath := c.Param("filepath")
		c.JSON(http.StatusOK, gin.H{
			"filepath": filepath,
			"message":  "File path: " + filepath,
			"type":     "download",
		})
	})

	// ============================================
	// 7. 複雑なRESTful構造
	// ============================================

	// ネストされたリソース: ブログ投稿のコメント
	r.GET("/posts/:postId/comments", func(c *gin.Context) {
		postId := c.Param("postId")
		c.JSON(http.StatusOK, gin.H{
			"post_id": postId,
			"comments": []gin.H{
				{"id": 1, "text": "Great post!", "author": "User1"},
				{"id": 2, "text": "Thanks for sharing", "author": "User2"},
			},
		})
	})

	r.GET("/posts/:postId/comments/:commentId", func(c *gin.Context) {
		postId := c.Param("postId")
		commentId := c.Param("commentId")
		c.JSON(http.StatusOK, gin.H{
			"post_id":    postId,
			"comment_id": commentId,
			"text":       "Comment " + commentId + " on post " + postId,
			"author":     "User1",
		})
	})

	// ============================================
	// 8. 登録済みルートの一覧表示（デバッグ用）
	// ============================================

	r.GET("/routes", func(c *gin.Context) {
		routes := r.Routes()
		c.JSON(http.StatusOK, gin.H{
			"total":  len(routes),
			"routes": routes,
		})
	})

	// サーバー起動
	r.Run(":8080")
}
