package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	
	_ "github.com/mattn/go-sqlite3" // SQLite驱动
)

// DB 是数据库连接
var DB *sql.DB

// InitDB 初始化数据库连接
func InitDB() {
	// 检查是否有环境变量指定数据库URL
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// 默认使用SQLite
		dbURL = "file:images.db?cache=shared&mode=rwc"
	}
	
	var err error
	DB, err = sql.Open("sqlite3", dbURL)
	if err != nil {
		log.Fatalf("无法连接到数据库: %v", err)
	}
	
	// 测试连接
	err = DB.Ping()
	if err != nil {
		log.Fatalf("数据库连接测试失败: %v", err)
	}
	
	fmt.Println("数据库连接成功")
	
	// 创建表
	createTables()
}

// createTables 创建必要的表
func createTables() {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS images (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		url TEXT NOT NULL,
		size INTEGER NOT NULL,
		compressed_size INTEGER,
		format TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`
	
	_, err := DB.Exec(createTableSQL)
	if err != nil {
		log.Fatalf("创建表失败: %v", err)
	}
	
	fmt.Println("数据库表创建成功")
}

// CloseDB 关闭数据库连接
func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}