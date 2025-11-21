package main

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// ============================================
// データ構造体とバリデーション
// ============================================

type User struct {
	Name     string `json:"name" binding:"required,min=2,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Age      int    `json:"age" binding:"required,gte=18,lte=120"`
	Password string `json:"password" binding:"required,min=8,containsany=!@#$%^&*"`
	Phone    string `json:"phone" binding:"required,phone_number"` // カスタムバリデーター
}

type Product struct {
	Name     string  `json:"name" binding:"required,min=3"`
	Price    float64 `json:"price" binding:"required,gt=0"`
	Category string  `json:"category" binding:"required,oneof=electronics clothing food"`
	Stock    int     `json:"stock" binding:"gte=0"`
}

type Post struct {
	Title   string   `json:"title" binding:"required,min=5,max=200"`
	Content string   `json:"content" binding:"required,min=10"`
	Tags    []string `json:"tags" binding:"required,min=1,max=5,dive,min=2,max=20"`
	Status  string   `json:"status" binding:"required,oneof=draft published archived"`
}

// ============================================
// カスタムバリデーターの登録
// ============================================

// 電話番号バリデーター
func phoneNumberValidator(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// 簡易的な電話番号チェック（日本の形式）
	matched, _ := regexp.MatchString(`^0\d{9,10}$`, phone)
	return matched
}

func main() {
	r := gin.Default()

	// カスタムバリデーターを登録
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("phone_number", phoneNumberValidator)
	}

	// ============================================
	// 1. 基本的なバリデーション
	// ============================================

	r.POST("/users", func(c *gin.Context) {
		var user User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Validation failed",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"user":    user,
		})
	})

	// ============================================
	// 2. カスタムエラーメッセージ
	// ============================================

	r.POST("/products", func(c *gin.Context) {
		var product Product

		if err := c.ShouldBindJSON(&product); err != nil {
			// バリデーションエラーを詳細に解析
			if validationErrors, ok := err.(validator.ValidationErrors); ok {
				errorMessages := make(map[string]string)
				for _, e := range validationErrors {
					field := e.Field()
					switch e.Tag() {
					case "required":
						errorMessages[field] = field + " is required"
					case "min":
						errorMessages[field] = field + " must be at least " + e.Param() + " characters"
					case "gt":
						errorMessages[field] = field + " must be greater than " + e.Param()
					case "oneof":
						errorMessages[field] = field + " must be one of: " + e.Param()
					default:
						errorMessages[field] = field + " is invalid"
					}
				}

				c.JSON(http.StatusBadRequest, gin.H{
					"error":  "Validation failed",
					"fields": errorMessages,
				})
				return
			}

			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Product created successfully",
			"product": product,
		})
	})

	// ============================================
	// 3. ネストされた配列のバリデーション
	// ============================================

	r.POST("/posts", func(c *gin.Context) {
		var post Post

		if err := c.ShouldBindJSON(&post); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Validation failed",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Post created successfully",
			"post":    post,
		})
	})

	// ============================================
	// 4. 複数フィールドの相関バリデーション
	// ============================================

	type DateRange struct {
		StartDate string `json:"start_date" binding:"required"`
		EndDate   string `json:"end_date" binding:"required,gtfield=StartDate"`
	}

	r.POST("/date-range", func(c *gin.Context) {
		var dateRange DateRange

		if err := c.ShouldBindJSON(&dateRange); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "EndDate must be after StartDate",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Valid date range",
			"data":    dateRange,
		})
	})

	// ============================================
	// 5. オプショナルフィールドのバリデーション
	// ============================================

	type UpdateUser struct {
		Name  *string `json:"name" binding:"omitempty,min=2,max=50"`
		Email *string `json:"email" binding:"omitempty,email"`
		Age   *int    `json:"age" binding:"omitempty,gte=18,lte=120"`
	}

	r.PATCH("/users/:id", func(c *gin.Context) {
		var update UpdateUser

		if err := c.ShouldBindJSON(&update); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "User updated successfully",
			"updates": update,
		})
	})

	// サーバー起動
	r.Run(":8080")
}
