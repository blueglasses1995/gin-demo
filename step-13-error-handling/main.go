package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// カスタムエラー型
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrBadRequest   = errors.New("bad request")
)

// エラーハンドリングミドルウェア
func errorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			var apiErr APIError
			switch {
			case errors.Is(err.Err, ErrNotFound):
				apiErr = APIError{Code: 404, Message: "Not Found"}
			case errors.Is(err.Err, ErrUnauthorized):
				apiErr = APIError{Code: 401, Message: "Unauthorized"}
			default:
				apiErr = APIError{Code: 500, Message: "Internal Server Error", Details: err.Error()}
			}

			c.JSON(apiErr.Code, apiErr)
		}
	}
}

func main() {
	r := gin.Default()
	r.Use(errorHandler())

	r.GET("/error", func(c *gin.Context) {
		c.Error(ErrNotFound)
	})

	r.GET("/panic", func(c *gin.Context) {
		panic("something went wrong")
	})

	r.Run(":8080")
}
