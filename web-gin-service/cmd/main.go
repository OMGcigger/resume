package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"web-gin-service/internal/grpcclient"
	"web-gin-service/internal/handler"
	"web-gin-service/internal/middleware"
)

func main() {
	grpcAddr := os.Getenv("GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = "localhost:50051"
	}
	grpcclient.Init(grpcAddr)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "resume-jwt-secret-key"
	}
	middleware.JWTSecret = jwtSecret

	r := gin.Default()

	// 跨域
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:5174"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")

	// ---- 无需登录 ----
	api.POST("/register", handler.Register)
	api.POST("/login", handler.Login)
	api.GET("/positions", handler.ListPositions)
	api.GET("/positions/:id", handler.GetPosition)

	// ---- 需要登录 ----
	auth := api.Group("")
	auth.Use(middleware.AuthRequired())

	// 岗位
	auth.POST("/positions", handler.CreatePosition)
	auth.PUT("/positions/:id", handler.UpdatePosition)
	auth.DELETE("/positions/:id", handler.DeletePosition)
	auth.GET("/my/positions", handler.ListMyPositions)

	// 简历
	auth.POST("/resumes", handler.UploadResume)
	auth.GET("/resumes/:id/download", handler.DownloadResume)
		auth.GET("/resumes/:id/text", handler.GetResumeText)
		auth.DELETE("/resumes/:id", handler.DeleteResume)
	auth.GET("/my/resumes", handler.GetMyResumes)

	// 投递
	auth.POST("/applications", handler.Apply)
		auth.PUT("/applications/:id/status", handler.UpdateAppStatus)
		auth.DELETE("/applications/:id", handler.WithdrawApplication)
	auth.GET("/positions/:id/applications", handler.ListAppByPosition)
	auth.GET("/my/applications", handler.ListMyApplications)

	// 档案
	auth.POST("/profile", handler.SaveProfile)
	auth.GET("/profile", handler.GetProfile)

	// AI
	auth.POST("/ai/chat", handler.ChatStream)
		auth.POST("/ai/chat/sync", handler.Chat)
	auth.GET("/ai/history", handler.LoadHistory)

	fmt.Println("Web Gin 网关启动在 :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
