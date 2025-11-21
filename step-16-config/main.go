package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port string
		Mode string
	}
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
		Name     string
	}
}

func loadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// 環境変数の読み込み
	viper.AutomaticEnv()

	// デフォルト値
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("config file error: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func main() {
	config, err := loadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	gin.SetMode(config.Server.Mode)
	r := gin.Default()

	r.GET("/config", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"server_port": config.Server.Port,
			"server_mode": config.Server.Mode,
			"db_host":     config.Database.Host,
		})
	})

	r.Run(":" + config.Server.Port)
}
