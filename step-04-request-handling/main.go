package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ============================================
// データ構造体の定義
// ============================================

// ユーザー登録リクエスト
type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Age      int    `json:"age" binding:"required,gte=18,lte=120"`
}

// ログインリクエスト
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// クエリパラメータ用
type SearchQuery struct {
	Q     string `form:"q" binding:"required"`
	Page  int    `form:"page" binding:"gte=1"`
	Limit int    `form:"limit" binding:"gte=1,lte=100"`
}

// フォームデータ用
type ContactForm struct {
	Name    string `form:"name" binding:"required"`
	Email   string `form:"email" binding:"required,email"`
	Message string `form:"message" binding:"required,min=10"`
}

// ヘッダーバインディング用
type RequestHeaders struct {
	UserAgent   string `header:"User-Agent"`
	ContentType string `header:"Content-Type"`
	Accept      string `header:"Accept"`
}

// URIパラメータ用
type URIParam struct {
	ID int `uri:"id" binding:"required,gte=1"`
}

// ネストされた構造体
type Address struct {
	Street  string `json:"street" binding:"required"`
	City    string `json:"city" binding:"required"`
	ZipCode string `json:"zip_code" binding:"required"`
}

type UserProfile struct {
	Name    string  `json:"name" binding:"required"`
	Email   string  `json:"email" binding:"required,email"`
	Address Address `json:"address" binding:"required"`
}

func main() {
	r := gin.Default()

	// ============================================
	// 1. JSON リクエストの処理
	// ============================================

	// ShouldBindJSON: エラーを返すが、自動でステータスコードを設定しない
	r.POST("/register", func(c *gin.Context) {
		var req RegisterRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request body",
				"details": err.Error(),
			})
			return
		}

		// バリデーション成功
		c.JSON(http.StatusCreated, gin.H{
			"message": "User registered successfully",
			"user": gin.H{
				"name":  req.Name,
				"email": req.Email,
				"age":   req.Age,
			},
		})
	})

	// BindJSON: エラー時に自動で400を返す
	r.POST("/login", func(c *gin.Context) {
		var req LoginRequest

		if err := c.BindJSON(&req); err != nil {
			// BindJSONはエラー時に自動で400を返すが、
			// カスタムエラーメッセージも返せる
			return
		}

		// 認証ロジック（簡易版）
		if req.Email == "user@example.com" && req.Password == "password123" {
			c.JSON(http.StatusOK, gin.H{
				"message": "Login successful",
				"token":   "dummy-jwt-token",
			})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid credentials",
			})
		}
	})

	// ============================================
	// 2. クエリパラメータの処理
	// ============================================

	// クエリパラメータをバインド
	r.GET("/search", func(c *gin.Context) {
		var query SearchQuery

		// デフォルト値を設定
		query.Page = 1
		query.Limit = 10

		if err := c.ShouldBindQuery(&query); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid query parameters",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"query":  query.Q,
			"page":   query.Page,
			"limit":  query.Limit,
			"results": []string{"result1", "result2", "result3"},
		})
	})

	// ============================================
	// 3. フォームデータの処理
	// ============================================

	// application/x-www-form-urlencoded
	r.POST("/contact", func(c *gin.Context) {
		var form ContactForm

		if err := c.ShouldBind(&form); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid form data",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Contact form submitted",
			"data":    form,
		})
	})

	// ============================================
	// 4. ヘッダーのバインディング
	// ============================================

	r.GET("/headers", func(c *gin.Context) {
		var headers RequestHeaders

		if err := c.ShouldBindHeader(&headers); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"user_agent":   headers.UserAgent,
			"content_type": headers.ContentType,
			"accept":       headers.Accept,
		})
	})

	// ============================================
	// 5. URIパラメータのバインディング
	// ============================================

	r.GET("/user/:id", func(c *gin.Context) {
		var uri URIParam

		if err := c.ShouldBindUri(&uri); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid user ID",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"user_id": uri.ID,
			"name":    "User " + string(rune(uri.ID)),
		})
	})

	// ============================================
	// 6. 複数ソースからのバインディング
	// ============================================

	r.POST("/user/:id/update", func(c *gin.Context) {
		// URIパラメータ
		var uri URIParam
		if err := c.ShouldBindUri(&uri); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URI"})
			return
		}

		// JSONボディ
		var body struct {
			Name  string `json:"name" binding:"required"`
			Email string `json:"email" binding:"required,email"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON body"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "User updated",
			"id":      uri.ID,
			"name":    body.Name,
			"email":   body.Email,
		})
	})

	// ============================================
	// 7. ネストされた構造体
	// ============================================

	r.POST("/profile", func(c *gin.Context) {
		var profile UserProfile

		if err := c.ShouldBindJSON(&profile); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid profile data",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Profile created",
			"profile": profile,
		})
	})

	// ============================================
	// 8. 生のリクエストボディ
	// ============================================

	r.POST("/raw", func(c *gin.Context) {
		// 生のバイトデータを取得
		body, err := c.GetRawData()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":     "Raw data received",
			"body_length": len(body),
			"body":        string(body),
		})
	})

	// ============================================
	// 9. マルチパートフォーム（ファイルなし）
	// ============================================

	r.POST("/form-multipart", func(c *gin.Context) {
		name := c.PostForm("name")
		email := c.PostForm("email")
		message := c.DefaultPostForm("message", "No message")

		c.JSON(http.StatusOK, gin.H{
			"name":    name,
			"email":   email,
			"message": message,
		})
	})

	// ============================================
	// 10. 配列の処理
	// ============================================

	r.POST("/tags", func(c *gin.Context) {
		var req struct {
			Tags []string `json:"tags" binding:"required,min=1,max=10"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Tags received",
			"count":   len(req.Tags),
			"tags":    req.Tags,
		})
	})

	// ============================================
	// 11. オプショナルフィールド
	// ============================================

	r.POST("/update-partial", func(c *gin.Context) {
		var req struct {
			Name  *string `json:"name"`  // ポインタ = オプショナル
			Email *string `json:"email"`
			Age   *int    `json:"age"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		updates := gin.H{}
		if req.Name != nil {
			updates["name"] = *req.Name
		}
		if req.Email != nil {
			updates["email"] = *req.Email
		}
		if req.Age != nil {
			updates["age"] = *req.Age
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Partial update",
			"updates": updates,
		})
	})

	// ============================================
	// 12. Content-Type の自動判定
	// ============================================

	r.POST("/auto-bind", func(c *gin.Context) {
		var req struct {
			Name  string `json:"name" form:"name" binding:"required"`
			Email string `json:"email" form:"email" binding:"required,email"`
		}

		// ShouldBind は Content-Type を自動判定
		// application/json -> BindJSON
		// application/x-www-form-urlencoded -> BindForm
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Data bound automatically",
			"data":    req,
		})
	})

	// サーバー起動
	r.Run(":8080")
}
