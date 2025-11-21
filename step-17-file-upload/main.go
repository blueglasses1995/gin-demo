package main

import (
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.MaxMultipartMemory = 8 << 20 // 8 MiB

	// 単一ファイルアップロード
	r.POST("/upload", func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// ファイル名を取得
		filename := filepath.Base(file.Filename)
		dst := "./uploads/" + filename

		// ファイルを保存
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":  "File uploaded successfully",
			"filename": filename,
			"size":     file.Size,
		})
	})

	// 複数ファイルアップロード
	r.POST("/upload-multiple", func(c *gin.Context) {
		form, _ := c.MultipartForm()
		files := form.File["files"]

		for _, file := range files {
			filename := filepath.Base(file.Filename)
			dst := fmt.Sprintf("./uploads/%s", filename)
			c.SaveUploadedFile(file, dst)
		}

		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("%d files uploaded", len(files)),
		})
	})

	// アップロードされたファイルの配信
	r.Static("/uploads", "./uploads")

	r.Run(":8080")
}
