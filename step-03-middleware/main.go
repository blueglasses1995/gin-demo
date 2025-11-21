package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================
// カスタムミドルウェアの定義
// ============================================

// 1. リクエスト処理時間を計測するミドルウェア
func TimingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// リクエスト処理前の処理
		log.Printf("[TIMING] Start: %s %s", c.Request.Method, c.Request.URL.Path)

		// 次のミドルウェア/ハンドラーを実行
		c.Next()

		// リクエスト処理後の処理
		duration := time.Since(start)
		log.Printf("[TIMING] End: %s %s - Duration: %v", c.Request.Method, c.Request.URL.Path, duration)

		// レスポンスヘッダーに処理時間を追加
		c.Writer.Header().Set("X-Response-Time", duration.String())
	}
}

// 2. 認証ミドルウェア
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authorization ヘッダーからトークンを取得
		token := c.GetHeader("Authorization")

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			c.Abort() // 以降のハンドラーを実行しない
			return
		}

		// トークンの検証（簡易版）
		if token != "Bearer secret-token" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token",
			})
			c.Abort()
			return
		}

		// 認証成功：ユーザー情報をContextに保存
		c.Set("user_id", 123)
		c.Set("user_name", "John Doe")

		c.Next()
	}
}

// 3. ロギングミドルウェア
func CustomLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// リクエスト情報
		method := c.Request.Method
		path := c.Request.URL.Path
		clientIP := c.ClientIP()

		start := time.Now()

		// 処理実行
		c.Next()

		// レスポンス情報
		statusCode := c.Writer.Status()
		latency := time.Since(start)

		log.Printf(
			"[CUSTOM] %s | %3d | %13v | %15s | %s",
			method,
			statusCode,
			latency,
			clientIP,
			path,
		)
	}
}

// 4. CORS ミドルウェア
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		// OPTIONSリクエスト（プリフライト）の処理
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// 5. レート制限ミドルウェア（簡易版）
func RateLimitMiddleware() gin.HandlerFunc {
	// IPアドレスごとのリクエストカウント
	requestCounts := make(map[string]int)
	lastReset := time.Now()

	return func(c *gin.Context) {
		// 1分ごとにカウンターをリセット
		if time.Since(lastReset) > time.Minute {
			requestCounts = make(map[string]int)
			lastReset = time.Now()
		}

		clientIP := c.ClientIP()
		requestCounts[clientIP]++

		// 1分あたり5リクエストまで
		if requestCounts[clientIP] > 5 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"retry_after": "60 seconds",
			})
			c.Abort()
			return
		}

		// レスポンスヘッダーにレート制限情報を追加
		c.Writer.Header().Set("X-Rate-Limit", "5")
		c.Writer.Header().Set("X-Rate-Remaining", fmt.Sprintf("%d", 5-requestCounts[clientIP]))

		c.Next()
	}
}

// 6. リクエストIDミドルウェア
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// リクエストIDを生成（本番ではUUID等を使用）
		requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())

		// Contextに保存
		c.Set("request_id", requestID)

		// レスポンスヘッダーに追加
		c.Writer.Header().Set("X-Request-ID", requestID)

		log.Printf("[REQUEST-ID] %s - Start processing", requestID)

		c.Next()

		log.Printf("[REQUEST-ID] %s - Finished processing", requestID)
	}
}

// 7. エラーハンドリングミドルウェア
func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// ハンドラー実行後にエラーをチェック
		if len(c.Errors) > 0 {
			// エラーをログに記録
			for _, e := range c.Errors {
				log.Printf("[ERROR] %v", e.Err)
			}

			// 最後のエラーをクライアントに返す
			lastError := c.Errors.Last()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": lastError.Error(),
			})
		}
	}
}

func main() {
	// ============================================
	// エンジンの作成（ミドルウェアなし）
	// ============================================
	r := gin.New()

	// ============================================
	// グローバルミドルウェアの登録
	// ============================================

	// Recovery: パニックからの回復
	r.Use(gin.Recovery())

	// カスタムロガー
	r.Use(CustomLogger())

	// タイミング計測
	r.Use(TimingMiddleware())

	// リクエストID
	r.Use(RequestIDMiddleware())

	// CORS
	r.Use(CORSMiddleware())

	// ============================================
	// ミドルウェアなしのルート
	// ============================================

	r.GET("/", func(c *gin.Context) {
		requestID, _ := c.Get("request_id")
		c.JSON(http.StatusOK, gin.H{
			"message":    "Hello from Gin!",
			"request_id": requestID,
		})
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// ============================================
	// 認証が必要なルートグループ
	// ============================================

	// 管理画面グループ（認証ミドルウェア適用）
	admin := r.Group("/admin")
	admin.Use(AuthMiddleware()) // グループにミドルウェアを適用
	{
		admin.GET("/dashboard", func(c *gin.Context) {
			// ミドルウェアで設定されたユーザー情報を取得
			userID, _ := c.Get("user_id")
			userName, _ := c.Get("user_name")

			c.JSON(http.StatusOK, gin.H{
				"message":   "Welcome to admin dashboard",
				"user_id":   userID,
				"user_name": userName,
			})
		})

		admin.GET("/users", func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			c.JSON(http.StatusOK, gin.H{
				"users": []gin.H{
					{"id": 1, "name": "Alice"},
					{"id": 2, "name": "Bob"},
				},
				"requested_by": userID,
			})
		})

		admin.POST("/settings", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Settings updated",
			})
		})
	}

	// ============================================
	// APIルートグループ（レート制限適用）
	// ============================================

	api := r.Group("/api")
	{
		// レート制限なしのエンドポイント
		api.GET("/public", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Public API endpoint",
				"data":    "No rate limit",
			})
		})

		// レート制限ありのエンドポイント
		api.GET("/limited", RateLimitMiddleware(), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Rate limited endpoint",
				"data":    "Success",
			})
		})
	}

	// ============================================
	// 個別ルートにミドルウェアを適用
	// ============================================

	// 特定のルートにのみミドルウェアを適用
	r.GET("/protected", AuthMiddleware(), func(c *gin.Context) {
		userName, _ := c.Get("user_name")
		c.JSON(http.StatusOK, gin.H{
			"message": "This is a protected route",
			"user":    userName,
		})
	})

	// 複数のミドルウェアを適用
	r.GET("/special", AuthMiddleware(), RateLimitMiddleware(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "This route has multiple middleware",
		})
	})

	// ============================================
	// エラーハンドリングのデモ
	// ============================================

	errorGroup := r.Group("/errors")
	errorGroup.Use(ErrorHandlingMiddleware())
	{
		errorGroup.GET("/test", func(c *gin.Context) {
			// エラーを記録
			c.Error(fmt.Errorf("something went wrong"))

			// エラーハンドリングミドルウェアが処理する
		})
	}

	// ============================================
	// ミドルウェアチェーンのデモ
	// ============================================

	r.GET("/chain-demo", func(c *gin.Context) {
		log.Println("[HANDLER] Main handler executing")
		c.JSON(http.StatusOK, gin.H{
			"message": "Check the logs to see middleware chain execution",
		})
	})

	// サーバー起動
	log.Println("Server starting on :8080...")
	r.Run(":8080")
}
