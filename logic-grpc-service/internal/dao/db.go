package dao

import (
	"fmt"
	"log"

	"logic-grpc-service/internal/config"
	"logic-grpc-service/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(cfg *config.MySQLConfig) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}

	// 自动建表
	DB.AutoMigrate(
		&model.User{},
		&model.CandidateProfile{},
		&model.Position{},
		&model.Resume{},
		&model.Application{},
		&model.ChatHistory{},
	)

	fmt.Println("MySQL 连接成功，表结构已同步")
}
