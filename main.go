package main

import (
	"fmt"
	"log"
	"net/http"
	
	"github.com/yourusername/image-api-server/api"
	"github.com/yourusername/image-api-server/config"
	"github.com/yourusername/image-api-server/db"
	"github.com/yourusername/image-api-server/models"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()
	
	// 初始化数据库
	db.InitDB()
	defer db.CloseDB()
	
	// 创建服务和处理器
	imageService := models.NewImageService()
	imageHandler := api.NewImageHandler(imageService)
	
	// 设置路由
	http.HandleFunc("/api/images", imageHandler.HandleImages)
	http.HandleFunc("/api/images/", imageHandler.HandleImageByID)
	
	// 添加健康检查端点
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	})
	
	// 启动服务器
	fmt.Printf("Server starting on port %s...\n", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))
}