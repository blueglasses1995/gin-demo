package main

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// シークレットキー（本番環境では環境変数から取得）
var jwtSecret = []byte("your-secret-key-change-this-in-production")

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"` // JSONに含めない
	Name      string    `json:"name"`
}

type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// パスワードをハッシュ化
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// パスワードを検証
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// JWTトークンを生成
func generateToken(user User) (string, error) {
	claims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// 認証ミドルウェア
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// "Bearer <token>" 形式
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header"})
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// ユーザー情報をContextに保存
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Next()
	}
}

func main() {
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=gindb sslmode=disable"
	db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	db.AutoMigrate(&User{})

	r := gin.Default()

	// ============================================
	// 公開エンドポイント（認証不要）
	// ============================================

	// ユーザー登録
	r.POST("/register", func(c *gin.Context) {
		var input struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=8"`
			Name     string `json:"name" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// パスワードをハッシュ化
		hashedPassword, _ := hashPassword(input.Password)

		user := User{
			Email:    input.Email,
			Password: hashedPassword,
			Name:     input.Name,
		}

		if result := db.Create(&user); result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		// トークン生成
		token, _ := generateToken(user)

		c.JSON(http.StatusCreated, gin.H{
			"message": "User registered successfully",
			"token":   token,
			"user": gin.H{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
			},
		})
	})

	// ログイン
	r.POST("/login", func(c *gin.Context) {
		var input struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var user User
		if result := db.Where("email = ?", input.Email).First(&user); result.Error != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		// パスワード検証
		if !checkPassword(input.Password, user.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		// トークン生成
		token, _ := generateToken(user)

		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"token":   token,
			"user": gin.H{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
			},
		})
	})

	// ============================================
	// 保護されたエンドポイント（認証必要）
	// ============================================

	protected := r.Group("/api")
	protected.Use(authMiddleware())
	{
		// 現在のユーザー情報取得
		protected.GET("/me", func(c *gin.Context) {
			userID := c.GetUint("user_id")
			var user User
			db.First(&user, userID)

			c.JSON(http.StatusOK, gin.H{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
			})
		})

		// プロフィール更新
		protected.PUT("/profile", func(c *gin.Context) {
			userID := c.GetUint("user_id")

			var input struct {
				Name string `json:"name" binding:"required"`
			}

			if err := c.ShouldBindJSON(&input); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			db.Model(&User{}).Where("id = ?", userID).Update("name", input.Name)

			c.JSON(http.StatusOK, gin.H{"message": "Profile updated"})
		})

		// パスワード変更
		protected.PUT("/password", func(c *gin.Context) {
			userID := c.GetUint("user_id")

			var input struct {
				OldPassword string `json:"old_password" binding:"required"`
				NewPassword string `json:"new_password" binding:"required,min=8"`
			}

			if err := c.ShouldBindJSON(&input); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			var user User
			db.First(&user, userID)

			if !checkPassword(input.OldPassword, user.Password) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid old password"})
				return
			}

			hashedPassword, _ := hashPassword(input.NewPassword)
			db.Model(&user).Update("password", hashedPassword)

			c.JSON(http.StatusOK, gin.H{"message": "Password updated"})
		})
	}

	r.Run(":8080")
}
