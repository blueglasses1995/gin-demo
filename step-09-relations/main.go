package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ============================================
// モデル定義（リレーション付き）
// ============================================

// User: ユーザー
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Name      string    `gorm:"size:100" json:"name"`
	Email     string    `gorm:"uniqueIndex" json:"email"`

	// Has One: 1対1
	Profile Profile `gorm:"constraint:OnDelete:CASCADE;" json:"profile,omitempty"`

	// Has Many: 1対多
	Posts []Post `gorm:"constraint:OnDelete:CASCADE;" json:"posts,omitempty"`

	// Many to Many: 多対多
	Roles []Role `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// Profile: ユーザープロフィール（1対1）
type Profile struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `json:"user_id"`
	Bio    string `gorm:"type:text" json:"bio"`
	Avatar string `json:"avatar"`
}

// Post: 投稿（1対多）
type Post struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UserID    uint      `json:"user_id"`
	Title     string    `gorm:"size:200" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`

	// Belongs To
	User User `gorm:"constraint:OnDelete:CASCADE;" json:"user,omitempty"`

	// Has Many
	Comments []Comment `gorm:"constraint:OnDelete:CASCADE;" json:"comments,omitempty"`
}

// Comment: コメント
type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	PostID    uint      `json:"post_id"`
	UserID    uint      `json:"user_id"`
	Content   string    `gorm:"type:text" json:"content"`
}

// Role: ロール（多対多）
type Role struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"uniqueIndex" json:"name"`
	Users []User `gorm:"many2many:user_roles;" json:"-"`
}

func main() {
	// DB接続
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=gindb sslmode=disable"
	db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	// マイグレーション
	db.AutoMigrate(&User{}, &Profile{}, &Post{}, &Comment{}, &Role{})

	r := gin.Default()

	// ユーザーと関連データを作成
	r.POST("/users-with-relations", func(c *gin.Context) {
		user := User{
			Name:  "John Doe",
			Email: "john@example.com",
			Profile: Profile{
				Bio:    "Software Engineer",
				Avatar: "avatar.jpg",
			},
			Posts: []Post{
				{Title: "First Post", Content: "Hello World"},
				{Title: "Second Post", Content: "Learning Gin"},
			},
		}

		db.Create(&user)
		c.JSON(http.StatusCreated, user)
	})

	// Preload: 関連データを一緒に取得
	r.GET("/users/:id/full", func(c *gin.Context) {
		var user User
		db.Preload("Profile").Preload("Posts").Preload("Roles").First(&user, c.Param("id"))
		c.JSON(http.StatusOK, user)
	})

	// Association: 関連データの追加
	r.POST("/users/:id/roles/:roleId", func(c *gin.Context) {
		var user User
		var role Role
		db.First(&user, c.Param("id"))
		db.First(&role, c.Param("roleId"))

		db.Model(&user).Association("Roles").Append(&role)
		c.JSON(http.StatusOK, gin.H{"message": "Role assigned"})
	})

	r.Run(":8080")
}
