package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================
// ジョブとワーカープール
// ============================================

type Job struct {
	ID      int
	Payload string
}

type Result struct {
	JobID  int
	Output string
}

// ワーカー関数
func worker(id int, jobs <-chan Job, results chan<- Result) {
	for job := range jobs {
		log.Printf("Worker %d started job %d", id, job.ID)

		// 重い処理をシミュレート
		time.Sleep(2 * time.Second)

		result := Result{
			JobID:  job.ID,
			Output: fmt.Sprintf("Processed: %s", job.Payload),
		}

		results <- result
		log.Printf("Worker %d finished job %d", id, job.ID)
	}
}

// グローバルなジョブキュー
var (
	jobs    = make(chan Job, 100)
	results = make(chan Result, 100)
)

func main() {
	// ワーカープールの起動（5つのワーカー）
	numWorkers := 5
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// 結果を処理するgoroutine
	go func() {
		for result := range results {
			log.Printf("Result received: Job %d - %s", result.JobID, result.Output)
		}
	}()

	r := gin.Default()

	// ============================================
	// 1. 即座にレスポンスを返す非同期処理
	// ============================================

	r.POST("/async/email", func(c *gin.Context) {
		var input struct {
			To      string `json:"to" binding:"required,email"`
			Subject string `json:"subject" binding:"required"`
			Body    string `json:"body" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 即座にレスポンスを返す
		c.JSON(http.StatusAccepted, gin.H{
			"message": "Email queued for sending",
		})

		// 非同期でメール送信
		go func() {
			log.Printf("Sending email to %s...", input.To)
			time.Sleep(3 * time.Second) // メール送信をシミュレート
			log.Printf("Email sent to %s", input.To)
		}()
	})

	// ============================================
	// 2. ジョブをキューに追加
	// ============================================

	jobCounter := 0

	r.POST("/jobs", func(c *gin.Context) {
		var input struct {
			Payload string `json:"payload" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		jobCounter++
		job := Job{
			ID:      jobCounter,
			Payload: input.Payload,
		}

		jobs <- job

		c.JSON(http.StatusAccepted, gin.H{
			"message": "Job queued",
			"job_id":  job.ID,
		})
	})

	// ============================================
	// 3. 並行処理：複数のAPIを同時に呼び出す
	// ============================================

	r.GET("/parallel/fetch", func(c *gin.Context) {
		type APIResult struct {
			Name string
			Data string
			Err  error
		}

		resultChan := make(chan APIResult, 3)

		// API1を呼び出す
		go func() {
			time.Sleep(1 * time.Second)
			resultChan <- APIResult{Name: "API1", Data: "Data from API1"}
		}()

		// API2を呼び出す
		go func() {
			time.Sleep(2 * time.Second)
			resultChan <- APIResult{Name: "API2", Data: "Data from API2"}
		}()

		// API3を呼び出す
		go func() {
			time.Sleep(500 * time.Millisecond)
			resultChan <- APIResult{Name: "API3", Data: "Data from API3"}
		}()

		// 全ての結果を収集
		results := make([]APIResult, 0, 3)
		for i := 0; i < 3; i++ {
			results = append(results, <-resultChan)
		}

		c.JSON(http.StatusOK, gin.H{
			"results": results,
		})
	})

	// ============================================
	// 4. タイムアウト付き非同期処理
	// ============================================

	r.GET("/async/timeout", func(c *gin.Context) {
		resultChan := make(chan string, 1)

		go func() {
			// 重い処理をシミュレート
			time.Sleep(5 * time.Second)
			resultChan <- "Processing complete"
		}()

		select {
		case result := <-resultChan:
			c.JSON(http.StatusOK, gin.H{"result": result})
		case <-time.After(2 * time.Second):
			c.JSON(http.StatusRequestTimeout, gin.H{
				"error": "Request timeout",
			})
		}
	})

	// ============================================
	// 5. バッチ処理
	// ============================================

	r.POST("/batch/process", func(c *gin.Context) {
		var input struct {
			Items []string `json:"items" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 即座にレスポンスを返す
		c.JSON(http.StatusAccepted, gin.H{
			"message": "Batch processing started",
			"count":   len(input.Items),
		})

		// 非同期でバッチ処理
		go func() {
			for i, item := range input.Items {
				log.Printf("Processing item %d/%d: %s", i+1, len(input.Items), item)
				time.Sleep(500 * time.Millisecond)
			}
			log.Println("Batch processing completed")
		}()
	})

	// ============================================
	// 6. 定期実行タスク
	// ============================================

	// アプリケーション起動時に定期タスクを開始
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				log.Println("Running periodic task...")
				// データベースのクリーンアップなど
			}
		}
	}()

	r.Run(":8080")
}
