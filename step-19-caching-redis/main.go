package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var ctx = context.Background()

type User struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// Redis クライアントの初期化
func newRedisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // パスワードなし
		DB:       0,  // デフォルトDB
	})
}

func main() {
	// データベース接続
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=gindb sslmode=disable"
	db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	db.AutoMigrate(&User{})

	// Redis接続
	rdb := newRedisClient()

	// 接続確認
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic("Failed to connect to Redis: " + err.Error())
	}
	fmt.Println("Connected to Redis successfully!")

	r := gin.Default()

	// ============================================
	// キャッシュ付きユーザー取得
	// ============================================

	r.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		cacheKey := fmt.Sprintf("user:%s", id)

		// 1. Redisキャッシュから取得を試みる
		cachedData, err := rdb.Get(ctx, cacheKey).Result()
		if err == nil {
			// キャッシュヒット
			var user User
			json.Unmarshal([]byte(cachedData), &user)

			c.JSON(http.StatusOK, gin.H{
				"data":   user,
				"cached": true,
			})
			return
		}

		// 2. キャッシュミス：DBから取得
		var user User
		if result := db.First(&user, id); result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		// 3. Redisにキャッシュ（TTL: 5分）
		userData, _ := json.Marshal(user)
		rdb.Set(ctx, cacheKey, userData, 5*time.Minute)

		c.JSON(http.StatusOK, gin.H{
			"data":   user,
			"cached": false,
		})
	})

	// ============================================
	// キャッシュクリア
	// ============================================

	r.DELETE("/cache/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		cacheKey := fmt.Sprintf("user:%s", id)

		rdb.Del(ctx, cacheKey)

		c.JSON(http.StatusOK, gin.H{
			"message": "Cache cleared",
		})
	})

	// ============================================
	// 全キャッシュクリア
	// ============================================

	r.DELETE("/cache/all", func(c *gin.Context) {
		rdb.FlushDB(ctx)

		c.JSON(http.StatusOK, gin.H{
			"message": "All cache cleared",
		})
	})

	// ============================================
	// キャッシュ統計
	// ============================================

	r.GET("/cache/stats", func(c *gin.Context) {
		info := rdb.Info(ctx, "stats").Val()

		c.JSON(http.StatusOK, gin.H{
			"info": info,
		})
	})

	// ============================================
	// レート制限（Redisを使用）
	// ============================================

	r.GET("/rate-limited", func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)

		// カウントを取得
		val, err := rdb.Get(ctx, key).Int()
		if err == redis.Nil {
			// 初回アクセス
			rdb.Set(ctx, key, 1, time.Minute)
			val = 1
		} else if err == nil {
			// カウントを増やす
			val = int(rdb.Incr(ctx, key).Val())
		}

		// レート制限チェック（1分間に10リクエストまで）
		if val > 10 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":   "Success",
			"remaining": 10 - val,
		})
	})

	// ============================================
	// セッション管理（Redisを使用）
	// ============================================

	r.POST("/session", func(c *gin.Context) {
		var input struct {
			UserID uint `json:"user_id"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// セッションID生成（簡易版）
		sessionID := fmt.Sprintf("session:%d:%d", input.UserID, time.Now().Unix())

		// セッションデータをRedisに保存（TTL: 24時間）
		sessionData := map[string]interface{}{
			"user_id":    input.UserID,
			"created_at": time.Now(),
		}
		data, _ := json.Marshal(sessionData)
		rdb.Set(ctx, sessionID, data, 24*time.Hour)

		c.JSON(http.StatusOK, gin.H{
			"session_id": sessionID,
		})
	})

	r.GET("/session/:id", func(c *gin.Context) {
		sessionID := c.Param("id")

		data, err := rdb.Get(ctx, sessionID).Result()
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
			return
		}

		var sessionData map[string]interface{}
		json.Unmarshal([]byte(data), &sessionData)

		c.JSON(http.StatusOK, sessionData)
	})

	r.Run(":8080")
}
