package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ============================================
// データベースモデルの定義
// ============================================

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // ソフトデリート
	Name      string         `gorm:"size:100;not null" json:"name"`
	Email     string         `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Age       int            `gorm:"default:0" json:"age"`
}

// ============================================
// データベース接続
// ============================================

func connectDatabase() (*gorm.DB, error) {
	// 環境変数から接続情報を取得
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "gindb")

	// DSN (Data Source Name) の構築
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Tokyo",
		host, port, user, password, dbname,
	)

	// GORMの設定
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // SQLログを出力
		NowFunc: func() time.Time {
			return time.Now().Local() // タイムゾーンを設定
		},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// 接続プールの設定
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 最大アイドル接続数
	sqlDB.SetMaxIdleConns(10)
	// 最大オープン接続数
	sqlDB.SetMaxOpenConns(100)
	// 接続の最大ライフタイム
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Database connected successfully!")

	return db, nil
}

// 環境変数を取得するヘルパー関数
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// ============================================
// 自動マイグレーション
// ============================================

func migrateDatabase(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// テーブルの自動作成・更新
	err := db.AutoMigrate(
		&User{},
	)

	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("Migrations completed successfully!")
	return nil
}

// ============================================
// メイン関数
// ============================================

func main() {
	// データベース接続
	db, err := connectDatabase()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// マイグレーション実行
	if err := migrateDatabase(db); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// Ginルーターの初期化
	r := gin.Default()

	// ============================================
	// ヘルスチェックエンドポイント
	// ============================================

	r.GET("/health", func(c *gin.Context) {
		// データベース接続チェック
		sqlDB, _ := db.DB()
		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "disconnected",
				"error":    err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"database": "connected",
		})
	})

	// ============================================
	// データベース情報エンドポイント
	// ============================================

	r.GET("/db/info", func(c *gin.Context) {
		sqlDB, _ := db.DB()
		stats := sqlDB.Stats()

		c.JSON(http.StatusOK, gin.H{
			"max_open_connections": stats.MaxOpenConnections,
			"open_connections":     stats.OpenConnections,
			"in_use":               stats.InUse,
			"idle":                 stats.Idle,
		})
	})

	// ============================================
	// シンプルなユーザー一覧取得（動作確認用）
	// ============================================

	r.GET("/users", func(c *gin.Context) {
		var users []User

		result := db.Find(&users)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": result.Error.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"total": result.RowsAffected,
			"users": users,
		})
	})

	// ============================================
	// シンプルなユーザー作成（動作確認用）
	// ============================================

	r.POST("/users", func(c *gin.Context) {
		var user User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result := db.Create(&user)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": result.Error.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"user":    user,
		})
	})

	// サーバー起動
	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s...", port)
	r.Run(":" + port)
}
